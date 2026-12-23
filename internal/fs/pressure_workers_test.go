package fs

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/auriora/onemount/internal/graph"
	"github.com/hanwen/go-fuse/v2/fuse"
	"github.com/stretchr/testify/require"
)

func TestIT_FS_PressureWorkers(t *testing.T) {
	t.Setenv("ONEMOUNT_MUTATION_WORKERS", "2")
	t.Setenv("ONEMOUNT_WORKER_SHUTDOWN", "2s")
	t.Run("queued download", func(t *testing.T) {
		f := openSaveTest(t, t.TempDir())
		dm := NewDownloadManager(f, f.auth, 0, 1, f.db)
		defer dm.Stop()
		for _, id := range []string{"queued", "overflow"} {
			f.InsertChild(f.root, NewInodeDriveItem(&graph.DriveItem{ID: id, Name: id, Parent: &graph.DriveItemParent{ID: f.root}, File: &graph.File{}, Size: 10}))
		}
		session, err := dm.QueueDownload("queued")
		require.NoError(t, err)
		same, err := dm.QueueDownload("queued")
		require.NoError(t, err)
		require.Same(t, session, same)
		_, err = dm.QueueDownload("overflow")
		require.Error(t, err)
		require.Len(t, dm.sessions, 1)
		result := make(chan error, 1)
		go func() { result <- dm.WaitForDownload("queued") }()
		dm.Stop()
		select {
		case err := <-result:
			require.ErrorIs(t, err, context.Canceled)
		case <-time.After(time.Second):
			t.Fatal("queued waiter survived shutdown")
		}
	})
	dir := t.TempDir()
	t.Run("saturation", func(t *testing.T) {
		f := openSaveTest(t, dir)
		f.SetOfflineMode(OfflineModeReadWrite)
		require.Equal(t, fuse.OK, syncEdit(f, saveFile(t, f, "document", "notes", "latest")))
		var active, peak atomic.Int32
		block := func(ctx context.Context) error {
			n := active.Add(1)
			defer active.Add(-1)
			for high := peak.Load(); n > high && !peak.CompareAndSwap(high, n); high = peak.Load() {
			}
			<-ctx.Done()
			return ctx.Err()
		}
		for i := 0; i < 2; i++ {
			require.True(t, f.queueMutation("hold", "busy", block))
		}
		require.Eventually(t, func() bool { return active.Load() == 2 }, time.Second, time.Millisecond)
		for i := 0; i < cap(f.mutationQueue); i++ {
			require.True(t, f.queueMutation("hold", "busy", block))
		}
		start := time.Now()
		require.False(t, f.queueMutation("overflow", "rejected", block))
		admission := time.Since(start)
		require.Less(t, admission, time.Second)
		require.Equal(t, StatusError, f.GetFileStatus("rejected").Status)
		old := graph.GetHTTPClient().(*http.Client)
		graph.SetHTTPClient(&http.Client{Transport: recoveryTransport{block: true}})
		defer graph.SetHTTPClient(old)
		f.Lock()
		f.offline = false
		f.Unlock()
		f.uploads.startSaves()
		inode := NewInodeDriveItem(&graph.DriveItem{ID: "cloud", Name: "cloud", Parent: &graph.DriveItemParent{ID: f.root}, File: &graph.File{}, Size: 10})
		f.InsertChild(f.root, inode)
		_, err := f.downloads.QueueDownload("cloud")
		require.NoError(t, err)
		require.Eventually(t, func() bool {
			f.pressure.pool.Lock()
			defer f.pressure.pool.Unlock()
			return f.pressure.used >= uploadWeight(6)+(256<<10)
		}, time.Second*3, time.Millisecond*10)
		start = time.Now()
		f.saveMu.Lock()
		f.saveMu.Unlock()
		lock := time.Since(start)
		require.Less(t, lock, time.Second)
		start = time.Now()
		f.Stop()
		drain := time.Since(start)
		t.Logf("worker peak=%d queue=%d admission=%v lock=%v drain=%v", peak.Load(), cap(f.mutationQueue), admission, lock, drain)
		require.Less(t, drain, 2*time.Second)
		require.EqualValues(t, 2, peak.Load())
		require.Zero(t, active.Load())
		require.Zero(t, f.pressure.used)
		require.False(t, f.queueMutation("late", "late", block))
	})
	f := openSaveTest(t, dir)
	require.NotNil(t, f.pendingSave("document"))
	require.Equal(t, "latest", string(f.content.Get("document")))
}
