package fs

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	bolt "go.etcd.io/bbolt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/auriora/onemount/internal/graph"
	"github.com/hanwen/go-fuse/v2/fuse"
	"github.com/stretchr/testify/require"
)

func TestIT_FS_RecoveryExhaustion(t *testing.T) {
	dir := t.TempDir()
	t.Run("fail", func(t *testing.T) {
		f := openSaveTest(t, dir)
		f.SetOfflineMode(OfflineModeReadWrite)
		n := saveFile(t, f, "document", "notes", "unsynced")
		require.Equal(t, fuse.OK, syncEdit(f, n))
		for i := 0; i < 3; i++ {
			r := f.pendingSave("document")
			s := f.sessionFor(r)
			f.activeSaves = map[string]*UploadSession{"document": s}
			f.completeSave(r, s, errors.New("transport"))
		}
	})
	f := openSaveTest(t, dir)
	require.Equal(t, StatusError, f.GetFileStatus("document").Status)
	require.Equal(t, "unsynced", string(f.content.Get("document")))
}

type recoveryTransport struct {
	server *revisionServer
	status int
	block  bool
}

func (m recoveryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	reply := func(code int, body []byte) (*http.Response, error) {
		return &http.Response{StatusCode: code, Header: http.Header{"Retry-After": []string{"20"}}, Request: req, Body: io.NopCloser(bytes.NewReader(body))}, nil
	}
	if m.block {
		<-req.Context().Done()
		return nil, req.Context().Err()
	}
	if req.Method == "GET" && strings.HasSuffix(req.URL.Path, "/document") {
		m.server.mu.Lock()
		defer m.server.mu.Unlock()
		data, err := json.Marshal(graph.DriveItem{ID: "document", ETag: m.server.tag, Name: "notes", Parent: &graph.DriveItemParent{ID: "mock-root-id"}, Size: uint64(len(m.server.data)), File: &graph.File{Hashes: graph.Hashes{QuickXorHash: graph.QuickXORHash(&m.server.data)}}})
		if err != nil {
			return nil, err
		}
		return reply(200, data)
	}
	if req.Method == "GET" && req.URL.Path == "/chunk" {
		return reply(200, []byte(fmt.Sprintf(`{"nextExpectedRanges":["%d-"]}`, len(m.server.parts))))
	}
	if req.Method == "POST" {
		return reply(200, []byte(fmt.Sprintf(`{"uploadUrl":"https://fixture.invalid/chunk","expirationDateTime":%q}`, time.Now().Add(time.Hour).Format(time.RFC3339))))
	}
	if m.status != 0 && req.Method == "PUT" && (req.URL.Path != "/chunk" || len(m.server.parts) > 0) {
		return reply(m.status, nil)
	}
	return m.server.RoundTrip(req)
}

func attemptSave(t *testing.T, f *Filesystem, remote recoveryTransport) {
	t.Helper()
	client := graph.GetHTTPClient().(*http.Client)
	graph.SetHTTPClient(&http.Client{Transport: remote})
	defer graph.SetHTTPClient(client)
	r := f.pendingSave("document")
	require.NotNil(t, r)
	s := f.sessionFor(r)
	f.activeSaves = map[string]*UploadSession{"document": s}
	err := f.uploads.runSave(f, r, s)
	f.completeSave(r, s, err)
	f.completeSave(r, s, err)
}

func recoveryCLI(t *testing.T, dir string, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	require.NoError(t, RecoveryCommand(append([]string{dir, "mock@example.com"}, args...), &out))
	return out.String()
}

func TestIT_FS_RecoveryRetry(t *testing.T) {
	for _, size := range []int{5, int(uploadChunkSize) + 3} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			dir := t.TempDir()
			remote := &revisionServer{tag: "base"}
			data := strings.Repeat("x", size)
			var gen string
			t.Run("exhaust", func(t *testing.T) {
				f := openSaveTest(t, dir)
				f.SetOfflineMode(OfflineModeReadWrite)
				require.Equal(t, fuse.OK, syncEdit(f, saveFile(t, f, "document", "notes", data)))
				gen = fmt.Sprint(f.pendingSave("document").Generation)
				for i := 0; i < 3; i++ {
					attemptSave(t, f, recoveryTransport{server: remote, status: 503})
				}
				h := f.pendingSave("document")
				require.True(t, h.Recovery.Failed)
				require.Equal(t, "service", h.Recovery.Reason)
				if size > int(uploadChunkSize) {
					require.EqualValues(t, uploadChunkSize, h.Recovery.Offset)
				}
			})
			for i := 0; i < 2; i++ {
				t.Run("restart", func(t *testing.T) {
					f := openSaveTest(t, dir)
					f.uploads.startSaves()
					require.Equal(t, StatusError, f.GetFileStatus("document").Status)
					require.Equal(t, 0, remote.writes)
				})
			}
			out := recoveryCLI(t, dir, "list")
			require.Contains(t, out, "failed")
			require.NotContains(t, out, "fixture.invalid")
			dst := filepath.Join(t.TempDir(), "copy")
			recoveryCLI(t, dir, "export", gen, dst)
			content, err := os.ReadFile(dst)
			require.NoError(t, err)
			require.True(t, string(content) == data)
			require.Error(t, RecoveryCommand([]string{dir, "other@example.invalid", "retry", gen}, io.Discard))
			require.Error(t, RecoveryCommand([]string{dir, "mock@example.com", "export", gen, dst}, io.Discard))
			recoveryCLI(t, dir, "retry", gen)
			t.Run("retry", func(t *testing.T) {
				f := openSaveTest(t, dir)
				f.SetOfflineMode(OfflineModeReadWrite)
				attemptSave(t, f, recoveryTransport{server: remote})
				require.Nil(t, f.pendingSave("document"))
				require.Equal(t, 1, remote.writes)
				require.True(t, string(remote.download(t)) == data)
			})
			require.Contains(t, recoveryCLI(t, dir, "list"), "confirmed")
		})
	}
}

func TestIT_FS_RecoveryConflict(t *testing.T) {
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "")
	for _, action := range []string{"local", "remote", "merge"} {
		t.Run(action, func(t *testing.T) {
			dir := t.TempDir()
			remote := &revisionServer{tag: "other", data: []byte("theirs")}
			var gen string
			t.Run("detect", func(t *testing.T) {
				f := openSaveTest(t, dir)
				f.SetOfflineMode(OfflineModeReadWrite)
				require.Equal(t, fuse.OK, syncEdit(f, saveFile(t, f, "document", "notes", "mine")))
				attemptSave(t, f, recoveryTransport{server: remote})
				require.Equal(t, StatusConflict, f.GetFileStatus("document").Status)
				n := f.GetID("document")
				require.NotNil(t, n)
				n.mu.RLock()
				visible := string(n.xattrs["user.onemount.status"])
				n.mu.RUnlock()
				require.Equal(t, "Conflict", visible)
				attemptSave(t, f, recoveryTransport{server: remote})
				h := f.pendingSave("document")
				require.NotNil(t, h.RemoteCopy)
				gen = fmt.Sprint(h.Generation)
				require.Equal(t, "mine", string(f.content.Get("document")))
			})
			t.Run("restart", func(t *testing.T) {
				f := openSaveTest(t, dir)
				require.Equal(t, StatusConflict, f.GetFileStatus("document").Status)
				require.Equal(t, "mine", string(f.content.Get("document")))
			})
			require.Contains(t, recoveryCLI(t, dir, "list"), "Conflict Copy")
			copy := filepath.Join(t.TempDir(), "copy")
			recoveryCLI(t, dir, "export-remote", gen, copy)
			body, err := os.ReadFile(copy)
			require.NoError(t, err)
			require.Equal(t, "theirs", string(body))
			args := []string{action, gen}
			if action == "merge" {
				require.NoError(t, os.WriteFile(copy, []byte("merged"), 0600))
				args = append(args, copy)
			}
			recoveryCLI(t, dir, args...)
			f := openSaveTest(t, dir)
			f.SetOfflineMode(OfflineModeReadWrite)
			require.NotEqual(t, gen, fmt.Sprint(f.pendingSave("document").Generation))
			attemptSave(t, f, recoveryTransport{server: remote})
			require.Nil(t, f.pendingSave("document"))
			require.Equal(t, map[string]string{"merge": "merged", "local": "mine", "remote": "theirs"}[action], string(remote.download(t)))
		})
	}
}

func TestIT_FS_RecoveryHistory(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ONEMOUNT_HISTORY_BYTES", "6")
	remote := &revisionServer{tag: "base"}
	var gen []string
	t.Run("rotate", func(t *testing.T) {
		f := openSaveTest(t, dir)
		f.SetOfflineMode(OfflineModeReadWrite)
		node := saveFile(t, f, "document", "notes", "one")
		for _, v := range []string{"one", "two", "end"} {
			writeEdit(t, f, node, v)
			require.Equal(t, fuse.OK, syncEdit(f, node))
			gen = append(gen, fmt.Sprint(f.pendingSave("document").Generation))
			attemptSave(t, f, recoveryTransport{server: remote})
			require.Nil(t, f.pendingSave("document"))
		}
	})
	require.Equal(t, 2, strings.Count(recoveryCLI(t, dir, "list"), "history"))
	require.Error(t, RecoveryCommand([]string{dir, "mock@example.com", "restore", gen[0]}, io.Discard))
	recoveryCLI(t, dir, "restore", gen[1])
	t.Setenv("ONEMOUNT_HISTORY_BYTES", "0")
	require.Error(t, RecoveryCommand([]string{dir, "mock@example.com", "restore", gen[2]}, io.Discard))
	f := openSaveTest(t, dir)
	require.Equal(t, "two", string(f.content.Get("document")))
	require.Greater(t, f.pendingSave("document").Generation, uint64(3))
}

type exitAfterUpload struct{ dir string }

func (x exitAfterUpload) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Method != "PUT" {
		return nil, errors.New("unexpected request")
	}
	data, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	if err = os.WriteFile(filepath.Join(x.dir, "remote"), data, 0600); err != nil {
		return nil, err
	}
	os.Exit(73)
	return nil, nil
}

func TestIT_FS_RecoveryInterrupted(t *testing.T) {
	if dir := os.Getenv("OM_RECOVERY_CHILD"); dir != "" {
		f := openSaveTest(t, dir)
		require.Equal(t, fuse.OK, syncEdit(f, saveFile(t, f, "document", "notes", "latest")))
		graph.SetHTTPClient(&http.Client{Transport: exitAfterUpload{dir}})
		f.uploads.startSaves()
		time.Sleep(3 * time.Second)
		t.Fatal("missing process exit")
	}
	dir := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^TestIT_FS_RecoveryInterrupted$")
	cmd.Env = append(os.Environ(), "OM_RECOVERY_CHILD="+dir)
	out, err := cmd.CombinedOutput()
	require.Error(t, err)
	require.NotNil(t, cmd.ProcessState)
	require.Equal(t, 73, cmd.ProcessState.ExitCode(), string(out))
	data, err := os.ReadFile(filepath.Join(dir, "remote"))
	require.NoError(t, err)
	require.Equal(t, "latest", string(data))
	require.Contains(t, recoveryCLI(t, dir, "list"), "interrupted")
	remote := &revisionServer{tag: "applied", data: data}
	for i := 0; i < 2; i++ {
		t.Run("restart", func(t *testing.T) {
			f := openSaveTest(t, dir)
			f.SetOfflineMode(OfflineModeReadWrite)
			if i == 0 {
				attemptSave(t, f, recoveryTransport{server: remote})
			}
			require.Nil(t, f.pendingSave("document"))
			require.Zero(t, remote.writes)
		})
	}
	require.Contains(t, recoveryCLI(t, dir, "list"), "confirmed")
}

func TestIT_FS_RecoveryLegacy(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "onemount.db")
	db, err := bolt.Open(path, 0600, nil)
	require.NoError(t, err)
	original := []byte(`{"id":"document","data":"b2xk"}`)
	require.NoError(t, db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucket(bucketUploads)
		if err != nil {
			return err
		}
		if err = b.Put([]byte("invalid"), []byte("{")); err != nil {
			return err
		}
		return b.Put([]byte("document"), original)
	}))
	require.NoError(t, db.Close())
	db, err = bolt.Open(path, 0600, &bolt.Options{ReadOnly: true})
	require.NoError(t, err)
	require.Error(t, (&Filesystem{db: db}).quarantineLegacy())
	require.NoError(t, db.Close())
	for i := 0; i < 2; i++ {
		t.Run("restart", func(t *testing.T) {
			f := openSaveTest(t, dir)
			require.NoError(t, f.db.View(func(tx *bolt.Tx) error {
				b := tx.Bucket(quarantineBucket)
				require.NotNil(t, b)
				require.Equal(t, 2, b.Stats().KeyN)
				var v legacyRecord
				require.NoError(t, json.Unmarshal(b.Get(generationKey(1)), &v))
				require.Equal(t, original, v.Original)
				return nil
			}))
			_, exists := f.uploads.GetSession("document")
			require.False(t, exists)
		})
	}
	require.Contains(t, recoveryCLI(t, dir, "list"), "legacy records requiring review: 2")
}

func TestIT_FS_RecoveryResponses(t *testing.T) {
	for _, test := range []struct {
		code   int
		reason string
	}{{401, "authentication"}, {429, "throttled"}, {503, "service"}, {403, "rejected"}, {0, "authentication"}} {
		t.Run(fmt.Sprint(test.code), func(t *testing.T) {
			dir := t.TempDir()
			remote := &revisionServer{tag: "base"}
			var gen string
			t.Run("pause", func(t *testing.T) {
				f := openSaveTest(t, dir)
				f.SetOfflineMode(OfflineModeReadWrite)
				require.Equal(t, fuse.OK, syncEdit(f, saveFile(t, f, "document", "notes", "ours")))
				if test.code == 0 {
					f.auth.AccessToken = ""
				}
				attemptSave(t, f, recoveryTransport{server: remote, status: test.code})
				r := f.pendingSave("document")
				require.NotNil(t, r)
				require.Equal(t, test.reason, r.Recovery.Reason)
				gen = fmt.Sprint(r.Generation)
				if test.code == 429 {
					require.True(t, time.Until(r.Recovery.After) > 15*time.Second)
				}
				f.Lock()
				f.offline = false
				f.Unlock()
				f.uploads.startSaves()
				require.False(t, f.IsOffline())
				require.Equal(t, StatusError, f.GetFileStatus("document").Status)
			})
			if test.code == 429 {
				require.Error(t, RecoveryCommand([]string{dir, "mock@example.com", "retry", gen}, io.Discard))
				return
			}
			recoveryCLI(t, dir, "retry", gen)
			f := openSaveTest(t, dir)
			f.SetOfflineMode(OfflineModeReadWrite)
			if test.code == 503 {
				remote.tag = "changed"
				remote.data = []byte("other")
			}
			attemptSave(t, f, recoveryTransport{server: remote})
			if test.code == 503 {
				require.Equal(t, "other", string(remote.download(t)))
				require.Equal(t, StatusConflict, f.GetFileStatus("document").Status)
			} else {
				require.Equal(t, "ours", string(remote.download(t)))
			}
		})
	}
}

func TestIT_FS_RecoveryStall(t *testing.T) {
	t.Setenv("ONEMOUNT_STALL_TIMEOUT", "150ms")
	dir := t.TempDir()
	t.Run("blocked", func(t *testing.T) {
		f := openSaveTest(t, dir)
		f.SetOfflineMode(OfflineModeReadWrite)
		require.Equal(t, fuse.OK, syncEdit(f, saveFile(t, f, "document", "notes", "pending")))
		time.Sleep(200 * time.Millisecond)
		require.NoFileExists(t, filepath.Join(dir, "last-stall.txt"))
		start := time.Now()
		attemptSave(t, f, recoveryTransport{block: true})
		require.Less(t, time.Since(start), 500*time.Millisecond)
		require.FileExists(t, filepath.Join(dir, "last-stall.txt"))
		require.Equal(t, "stalled", f.pendingSave("document").Recovery.Reason)
	})
	f := openSaveTest(t, dir)
	require.Equal(t, "pending", string(f.content.Get("document")))
	require.Equal(t, StatusError, f.GetFileStatus("document").Status)
}

func TestIT_FS_RecoveryMutationDeadline(t *testing.T) {
	t.Setenv("ONEMOUNT_STALL_TIMEOUT", "100ms")
	f := openSaveTest(t, t.TempDir())
	done := make(chan struct{})
	f.queueMutation("probe", "blocked", func(ctx context.Context) error {
		<-ctx.Done()
		close(done)
		return ctx.Err()
	})
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("mutation did not cancel")
	}
	require.Eventually(t, func() bool { return f.GetFileStatus("blocked").Status == StatusError }, time.Second, 10*time.Millisecond)
}

func TestIT_FS_RecoveryOfflineListing(t *testing.T) {
	dir := t.TempDir()
	t.Run("offline", func(t *testing.T) {
		f := openSaveTest(t, dir)
		f.SetOfflineMode(OfflineModeReadWrite)
		require.Equal(t, fuse.OK, syncEdit(f, saveFile(t, f, "document", "notes", "unsynced")))
		require.Error(t, RecoveryCommand([]string{dir, "mock@example.com", "list"}, io.Discard))
	})
	require.Contains(t, recoveryCLI(t, dir, "list"), "offline")
	t.Run("new", func(t *testing.T) {
		f := openSaveTest(t, dir)
		require.Equal(t, fuse.OK, syncEdit(f, saveFile(t, f, "different", "another", "new")))
	})
	out := recoveryCLI(t, dir, "list")
	require.Contains(t, out, "pending")
	require.Contains(t, out, "offline")
}

func TestIT_FS_RecoveryUnknownVersion(t *testing.T) {
	dir := t.TempDir()
	db, err := bolt.Open(filepath.Join(dir, "onemount.db"), 0600, nil)
	require.NoError(t, err)
	require.NoError(t, db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucket([]byte("save-heads-v2"))
		if err != nil {
			return err
		}
		return b.Put([]byte("unknown"), []byte("untouched"))
	}))
	require.NoError(t, db.Close())
	mock := graph.NewMockGraphClient()
	defer mock.Cleanup()
	_, err = NewFilesystem(&mock.Auth, dir, 0)
	require.ErrorContains(t, err, "unsupported recovery journal")
	db, err = bolt.Open(filepath.Join(dir, "onemount.db"), 0600, &bolt.Options{ReadOnly: true})
	require.NoError(t, err)
	defer db.Close()
	require.NoError(t, db.View(func(tx *bolt.Tx) error {
		require.Equal(t, "untouched", string(tx.Bucket([]byte("save-heads-v2")).Get([]byte("unknown"))))
		return nil
	}))
}
