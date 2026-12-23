package fs

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/auriora/onemount/internal/config"
	"github.com/auriora/onemount/internal/graph"
	"github.com/hanwen/go-fuse/v2/fuse"
	"github.com/stretchr/testify/require"
)

func TestIT_FS_PressureHash(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "sparse")
	require.NoError(t, err)
	defer file.Close()
	require.NoError(t, file.Truncate(100<<20))
	inode := NewInodeDriveItem(&graph.DriveItem{ID: "stream", Name: "stream", Parent: &graph.DriveItemParent{ID: "root"}, File: &graph.File{}})
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	session, err := NewUploadSessionWithPath(inode, file.Name())
	runtime.ReadMemStats(&after)
	require.NoError(t, err)
	require.Empty(t, session.Data)
	t.Logf("hash allocated=%d", after.TotalAlloc-before.TotalAlloc)
	require.Less(t, after.TotalAlloc-before.TotalAlloc, uint64(8<<20))
}

// The sink drains each request instead of accumulating an entire file in
// the fixture. Byte counts are the measurement here, not cloud integrity.
type streamSink struct {
	sessions map[string]*UploadSession
}

func (s streamSink) RoundTrip(req *http.Request) (*http.Response, error) {
	code := 200
	var body string
	if req.Method == "POST" {
		parts := strings.Split(req.URL.Path, "/")
		id := parts[len(parts)-2]
		body = fmt.Sprintf(`{"uploadUrl":"https://fixture.invalid/%s"}`, id)
	} else {
		session := s.sessions[req.URL.Path[1:]]
		if session == nil {
			return nil, fmt.Errorf("unknown stream")
		}
		n, err := io.Copy(io.Discard, req.Body)
		if err != nil || n != req.ContentLength {
			return nil, fmt.Errorf("short transfer")
		}
		var start, end, total uint64
		if _, err = fmt.Sscanf(req.Header.Get("Content-Range"), "bytes %d-%d/%d", &start, &end, &total); err != nil || end-start+1 != uint64(n) || start != session.BytesUploaded || total != session.Size {
			return nil, fmt.Errorf("invalid range")
		}
		if end+1 < total {
			code = 202
			body = "{}"
		} else {
			body = fmt.Sprintf(`{"id":%q,"size":%d,"eTag":"next","file":{"hashes":{"quickXorHash":%q}}}`, session.ID, total, session.QuickXORHash)
		}
	}
	return &http.Response{StatusCode: code, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
}

func pressureRSS() uint64 {
	data, _ := os.ReadFile("/proc/self/statm")
	var pages, resident uint64
	fmt.Sscan(string(data), &pages, &resident)
	return resident * uint64(os.Getpagesize())
}

func TestIT_FS_PressureMixed(t *testing.T) {
	if os.Getenv("ONEMOUNT_PRESSURE_CASE") != "mixed" {
		t.Skip("requires isolated mixed profile")
	}
	dir := t.TempDir()
	sessions := map[string]*UploadSession{}
	for i, size := range []int64{99 << 20, 100 << 20, 101 << 20, 2<<30 + 1} {
		id := fmt.Sprintf("stream%d", i)
		file, err := os.CreateTemp(dir, "sparse")
		require.NoError(t, err)
		require.NoError(t, file.Truncate(size))
		require.NoError(t, file.Close())
		node := NewInodeDriveItem(&graph.DriveItem{ID: id, Name: id, Parent: &graph.DriveItemParent{ID: "root"}, File: &graph.File{}})
		session, err := NewUploadSessionWithPath(node, file.Name())
		require.NoError(t, err)
		session.Generation = uint64(i + 1)
		session.BaseETag = "base"
		sessions[id] = session
		data, err := json.Marshal(session)
		require.NoError(t, err)
		require.Less(t, len(data), 2048)
		require.Empty(t, session.Data)
	}
	for _, mib := range []uint64{32, 64} {
		t.Run(fmt.Sprint(mib), func(t *testing.T) {
			t.Setenv("ONEMOUNT_TRANSFER_MIB", fmt.Sprint(mib))
			f := openSaveTest(t, t.TempDir())
			f.SetOfflineMode(OfflineModeReadWrite)
			old := graph.GetHTTPClient().(*http.Client)
			graph.SetHTTPClient(&http.Client{Transport: streamSink{sessions}})
			defer graph.SetHTTPClient(old)
			b := f.pressure
			idle := pressureRSS()
			samples := []uint64{idle}
			results := make(chan error, len(sessions))
			for _, session := range sessions {
				session.LastSuccessfulChunk = -1
				session.BytesUploaded = 0
				session.CanResume = false
				session.budget = b
				go func() { results <- session.UploadWithContext(f.ctx, f.auth, nil) }()
			}
			require.Equal(t, fuse.OK, syncEdit(f, saveFile(t, f, fmt.Sprint(mib), fmt.Sprint(mib), "editor")))
			ticker := time.NewTicker(100 * time.Millisecond)
			var failures []error
			for done := 0; done < len(sessions); {
				select {
				case <-ticker.C:
					samples = append(samples, pressureRSS())
				case err := <-results:
					done++
					if err != nil {
						failures = append(failures, err)
					}
				}
			}
			ticker.Stop()
			require.Empty(t, failures)
			require.Zero(t, b.used)
			require.LessOrEqual(t, b.peak, b.MountBytes)
			require.Greater(t, b.peak, uint64(0))
			for _, s := range sessions {
				require.Equal(t, s.Size, s.BytesUploaded)
			}
			t.Logf("mixed capMiB=%d peakCredits=%d rss100ms=%v drainedRSS=%d", mib, b.peak, samples, pressureRSS())
		})
	}
}

func TestIT_FS_PressureAdmission(t *testing.T) {
	pool := &transferPool{changed: make(chan struct{})}
	cfg := config.Pressure{MountBytes: 32 << 20, ProcessBytes: 40 << 20}
	a, err := pool.register(cfg)
	require.NoError(t, err)
	defer a.close()
	b, err := pool.register(cfg)
	require.NoError(t, err)
	defer b.close()
	first, err := a.acquire(context.Background(), 22<<20, false)
	require.NoError(t, err)
	second, err := b.acquire(context.Background(), 8<<20, false)
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err = b.acquire(ctx, 1, false)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	edit, err := a.acquire(context.Background(), 10<<20, true)
	require.NoError(t, err)
	require.EqualValues(t, 40<<20, pool.peak)
	edit()
	second()
	first()
	first()
	require.Zero(t, pool.used)
	for _, name := range []string{"ONEMOUNT_TRANSFER_MIB", "ONEMOUNT_PROCESS_TRANSFER_MIB", "ONEMOUNT_RESERVE_MIB", "ONEMOUNT_MUTATION_WORKERS", "ONEMOUNT_WORKER_SHUTDOWN"} {
		t.Run(name, func(t *testing.T) { t.Setenv(name, "0"); _, err := config.PressureFromEnv(); require.Error(t, err) })
	}
}
