package fs

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/hanwen/go-fuse/v2/fuse"
	"github.com/stretchr/testify/require"
)

func TestIT_FS_PressureDisk(t *testing.T) {
	if os.Getenv("ONEMOUNT_PRESSURE_CASE") != "disk" {
		t.Skip("requires isolated disk profile")
	}
	const volume = "/pressure"
	var st syscall.Statfs_t
	free := func() uint64 {
		require.NoError(t, syscall.Statfs(volume, &st))
		require.EqualValues(t, 0x01021994, st.Type)
		require.LessOrEqual(t, st.Blocks*uint64(st.Bsize), uint64(16<<20))
		return st.Bavail * uint64(st.Bsize)
	}
	initial := free()
	t.Setenv("ONEMOUNT_RESERVE_MIB", "4")
	dir, err := os.MkdirTemp(volume, "cache")
	require.NoError(t, err)
	defer os.RemoveAll(dir)
	var gen string
	t.Run("limit", func(t *testing.T) {
		f := openSaveTest(t, dir)
		f.SetOfflineMode(OfflineModeReadWrite)
		n := saveFile(t, f, "document", "notes", "saved")
		require.Equal(t, fuse.OK, syncEdit(f, n))
		gen = fmt.Sprint(f.pendingSave("document").Generation)
		// Keep both claims live until the second decision has been made.
		type claim struct {
			release func()
			err     error
		}
		claims := make(chan claim, 2)
		for i := 0; i < 2; i++ {
			go func() { r, err := f.reserveDisk(7 << 20); claims <- claim{r, err} }()
		}
		var admitted int
		for i := 0; i < 2; i++ {
			c := <-claims
			if c.err == nil {
				admitted++
				defer c.release()
			} else {
				require.ErrorIs(t, c.err, syscall.ENOSPC)
			}
		}
		require.Equal(t, 1, admitted)
		payload := make([]byte, 3<<20)
		write := func() (uint32, fuse.Status) {
			return f.Write(nil, &fuse.WriteIn{InHeader: fuse.InHeader{NodeId: n.NodeID()}, Size: uint32(len(payload))}, payload)
		}
		count, status := write()
		require.Zero(t, count)
		require.Equal(t, fuse.Status(syscall.ENOSPC), status)
		require.Equal(t, status, syncEdit(f, n))
		require.Equal(t, "saved", string(f.content.Get("document")))
		require.NoError(t, f.content.Close("document"))
		f.content.SetMaxCacheSize(1)
		_, _ = f.content.CleanupCache(1)
		require.FileExists(t, f.content.contentPath("document"))
		require.FileExists(t, filepath.Join(f.saveDir(), f.pendingSave("document").Snapshot))
		t.Logf("disk reserve=%d initial=%d available=%d held=%d denied=%d", f.pressure.ReserveBytes, initial, free(), 7<<20, len(payload)*2)
	})
	dst := filepath.Join(t.TempDir(), "export")
	recoveryCLI(t, dir, "export", gen, dst)
	data, err := os.ReadFile(dst)
	require.NoError(t, err)
	require.Equal(t, "saved", string(data))
	t.Run("retry", func(t *testing.T) {
		f := openSaveTest(t, dir)
		f.SetOfflineMode(OfflineModeReadWrite)
		n := f.GetID("document")
		require.Equal(t, "saved", string(f.content.Get(n.ID())))
		writeEdit(t, f, n, "later")
		f.SetTestHooks(&FilesystemTestHooks{SaveBoundary: func(point string) error {
			if point == "file-sync" {
				return syscall.EIO
			}
			return nil
		}})
		require.Equal(t, fuse.EIO, syncEdit(f, n))
		require.Equal(t, gen, fmt.Sprint(f.pendingSave(n.ID()).Generation))
		f.ClearTestHooks()
		require.Equal(t, fuse.OK, syncEdit(f, n))
	})
	// Provoke a real kernel partial write on this disposable tmpfs only.
	file, err := os.CreateTemp(volume, "short")
	require.NoError(t, err)
	count, err := file.Write(make([]byte, 17<<20))
	require.NoError(t, file.Close())
	require.NoError(t, os.Remove(file.Name()))
	require.ErrorIs(t, err, syscall.ENOSPC)
	require.Positive(t, count)
	require.Less(t, count, 17<<20)
	t.Logf("disk reserve kernel partial=%d requested=%d", count, 17<<20)
	f := openSaveTest(t, dir)
	require.Equal(t, "later", string(f.content.Get("document")))
}
