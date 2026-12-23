package fs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/auriora/onemount/internal/graph"
	"github.com/auriora/onemount/internal/testutil/helpers"
	"github.com/hanwen/go-fuse/v2/fuse"
	"github.com/stretchr/testify/require"
)

// A second client reads only the server-side bytes. No shared cache paths.
type revisionServer struct {
	mu               sync.Mutex
	data             []byte
	tag              string
	started, release chan struct{}
	writes           int
	parts            []byte
}

func (s *revisionServer) RoundTrip(req *http.Request) (*http.Response, error) {
	response := func(code int, data []byte) (*http.Response, error) {
		return &http.Response{StatusCode: code, Header: make(http.Header), Request: req, Body: io.NopCloser(bytes.NewReader(data))}, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if req.Method != "GET" && req.URL.Path != "/chunk" && req.Header.Get("If-Match") != s.tag {
		return response(412, []byte(`{"error":{"code":"preconditionFailed","message":"remote edit"}}`))
	}
	if req.Method == "POST" {
		return response(200, []byte(`{"uploadUrl":"https://fixture.invalid/chunk"}`))
	}
	if req.Method == "GET" {
		return response(200, bytes.Clone(s.data))
	}
	if req.Method != "PUT" {
		return response(400, nil)
	}
	if s.writes == 0 && s.started != nil {
		close(s.started)
		select {
		case <-s.release:
		case <-time.After(5 * time.Second):
			return nil, fmt.Errorf("release timeout")
		}
		s.started = nil
	}
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	if req.URL.Path == "/chunk" {
		var start, end, total int
		if _, err := fmt.Sscanf(req.Header.Get("Content-Range"), "bytes %d-%d/%d", &start, &end, &total); err != nil || start != len(s.parts) || end-start+1 != len(body) {
			return response(400, nil)
		}
		s.parts = append(s.parts, body...)
		if len(s.parts) < total {
			return response(202, []byte("{}"))
		}
		body = s.parts
		s.parts = nil
	}
	s.data = body
	s.writes++
	s.tag = fmt.Sprintf("etag-%d", s.writes)
	item := graph.DriveItem{ID: "document", ETag: s.tag, Size: uint64(len(body)), File: &graph.File{Hashes: graph.Hashes{QuickXorHash: graph.QuickXORHash(&body)}}}
	data, err := json.Marshal(item)
	if err != nil {
		return nil, err
	}
	return response(200, data)
}

func (s *revisionServer) download(t *testing.T) []byte {
	t.Helper()
	client := &http.Client{Transport: s}
	resp, err := client.Get("https://fixture.invalid/document")
	require.NoError(t, err)
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return data
}

func TestIT_FS_SaveGenerations(t *testing.T) {
	for _, size := range []int{1, int(uploadChunkSize) + 3} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			withSaveFS(t, func(fs *Filesystem, env *helpers.FSTestFixture) {
				started, release := make(chan struct{}), make(chan struct{})
				remote := &revisionServer{started: started, release: release, tag: "base"}
				graph.SetHTTPClient(&http.Client{Transport: remote})
				defer graph.SetHTTPClient(&http.Client{Transport: env.MockClient})
				inode := saveFile(t, fs, "document", "notes", strings.Repeat("A", size))
				require.Equal(t, fuse.OK, syncEdit(fs, inode))
				first := fs.pendingSave("document")
				fs.uploads.startSaves()
				select {
				case <-started:
				case <-time.After(3 * time.Second):
					t.Fatal("upload did not start")
				}
				fs.saveMu.Lock()
				active := fs.activeSaves["document"]
				fs.saveMu.Unlock()
				fs.SetOfflineMode(OfflineModeReadWrite)
				for _, v := range []string{"B", "C"} {
					writeEdit(t, fs, inode, strings.Repeat(v, size))
					require.Equal(t, fuse.OK, syncEdit(fs, inode))
				}
				last := fs.pendingSave("document")
				require.Greater(t, last.Generation, first.Generation)
				close(release)
				require.Eventually(t, func() bool { fs.saveMu.Lock(); defer fs.saveMu.Unlock(); return fs.activeSaves["document"] == nil }, 5*time.Second, 10*time.Millisecond)
				require.True(t, bytes.Equal(remote.download(t), bytes.Repeat([]byte("A"), size)))
				require.Equal(t, last.Generation, fs.pendingSave("document").Generation)
				require.Equal(t, StatusLocalModified, fs.GetFileStatus("document").Status)
				fs.Lock()
				fs.offline = false
				fs.Unlock()
				fs.uploads.startSaves()
				require.Eventually(t, func() bool { return fs.pendingSave("document") == nil }, 5*time.Second, 10*time.Millisecond)
				fs.completeSave(first, active, nil) // duplicate completion arrives last
				require.True(t, bytes.Equal(remote.download(t), bytes.Repeat([]byte("C"), size)))
				require.Equal(t, StatusLocal, fs.GetFileStatus("document").Status)
				require.False(t, inode.HasChanges())
			})
		})
	}
}
