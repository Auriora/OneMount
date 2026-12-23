package fs

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/auriora/onemount/internal/graph"
	"github.com/auriora/onemount/internal/testutil/helpers"
	"github.com/hanwen/go-fuse/v2/fuse"
	"github.com/stretchr/testify/require"
)

// Exercise the actual FUSE callbacks with a private cache and no live account.
func TestUT_FS_FlushPreservesErrors(t *testing.T) {
	fixture := helpers.SetupMockFSTestFixture(t, "FlushErrors", func(auth *graph.Auth, mount string, ttl int) (interface{}, error) {
		return NewFilesystem(auth, mount, ttl)
	})
	fixture.Use(t, func(t *testing.T, data interface{}) {
		env := getFSTestFixture(t, data)
		fs := env.FS.(*Filesystem)
		waitForPrefetchIdle(t, fs)
		for _, tc := range []struct {
			name  string
			dirty bool
			want  fuse.Status
		}{
			{"clean", false, fuse.OK},
			{"close", false, fuse.EIO},
			{"sync", true, fuse.EIO},
			{"queue", true, fuse.EREMOTEIO},
		} {
			t.Run(tc.name, func(t *testing.T) {
				id := "flush-" + tc.name
				item := helpers.CreateMockFile(env.MockClient, env.RootID, id+".txt", id, "original")
				require.NotNil(t, item)
				if tc.name == "queue" {
					// Force path-based submission without allocating a large buffer.
					item.Size = 100 * 1024 * 1024
				}
				inode := NewInodeDriveItem(item)
				node := fs.InsertChild(env.RootID, inode)
				inode.SetHasChanges(tc.dirty)
				fd, err := fs.content.Open(id)
				require.NoError(t, err)
				_, err = fd.WriteAt([]byte("edited"), 0)
				require.NoError(t, err)
				path := fd.Name()
				switch tc.name {
				case "sync", "close":
					// Leave a closed descriptor in the cache to force a sync error.
					require.NoError(t, fd.Close())
				case "queue":
					fs.SetFileStatus(id, FileStatusInfo{Status: StatusLocalModified})
					// The descriptor still syncs and closes successfully, but the
					// upload session cannot stat the expected cache path.
					require.NoError(t, os.Rename(path, path+".saved"))
					path += ".saved"
				}
				status := fs.Flush(nil, &fuse.FlushIn{InHeader: fuse.InHeader{NodeId: node}})
				require.Equal(t, tc.want, status)
				require.False(t, fs.content.IsOpen(id))
				require.Equal(t, tc.dirty, inode.HasChanges())
				saved, err := os.ReadFile(path)
				require.NoError(t, err)
				require.Equal(t, "edited", string(saved))
			})
		}
	})
}

// TestIT_FS_FlushReturnsCacheFailure checks what a Linux application sees
// when the local cache descriptor fails after a successful write.
func TestIT_FS_FlushReturnsCacheFailure(t *testing.T) {
	fixture := helpers.SetupMockFSTestFixture(t, "MountedFlushErrors", func(auth *graph.Auth, mount string, ttl int) (interface{}, error) {
		return NewFilesystem(auth, mount, ttl)
	})
	fixture.Use(t, func(t *testing.T, data interface{}) {
		env := getFSTestFixture(t, data)
		fs := env.FS.(*Filesystem)
		waitForPrefetchIdle(t, fs)
		mount := t.TempDir()
		server, err := fuse.NewServer(fs, mount, &fuse.MountOptions{Name: "onemount-flush-test"})
		require.NoError(t, err)
		go server.Serve()
		defer func() { require.NoError(t, server.Unmount()) }()
		require.NoError(t, server.WaitMount())

		file, err := os.Create(filepath.Join(mount, "editor.txt"))
		require.NoError(t, err)
		defer func() {
			if file != nil {
				_ = file.Close()
			}
		}()
		_, err = file.WriteString("edited")
		require.NoError(t, err)
		inode, err := fs.GetChild(env.RootID, "editor.txt", env.Auth)
		require.NoError(t, err)
		require.NotNil(t, inode)
		fd, err := fs.content.Open(inode.ID())
		require.NoError(t, err)
		require.NoError(t, fd.Close())

		require.ErrorIs(t, file.Sync(), syscall.EIO)
		closeErr := file.Close()
		file = nil
		require.ErrorIs(t, closeErr, syscall.EIO)
		require.True(t, inode.HasChanges())
		saved, err := os.ReadFile(fd.Name())
		require.NoError(t, err)
		require.Equal(t, "edited", string(saved))
	})
}

func withSaveFS(t *testing.T, run func(*Filesystem, *helpers.FSTestFixture)) {
	t.Helper()
	fixture := helpers.SetupMockFSTestFixture(t, "SaveIntegrity", func(auth *graph.Auth, mount string, ttl int) (interface{}, error) {
		return NewFilesystem(auth, mount, ttl)
	})
	fixture.Use(t, func(t *testing.T, data interface{}) {
		env := getFSTestFixture(t, data)
		fs := env.FS.(*Filesystem)
		waitForPrefetchIdle(t, fs)
		run(fs, env)
	})
}

func TestUT_SaveWriteErrors(t *testing.T) {
	withSaveFS(t, func(fs *Filesystem, env *helpers.FSTestFixture) {
		for _, tc := range []struct {
			id           string
			n            uint32
			status, want fuse.Status
		}{
			{"short", 2, fuse.OK, fuse.EIO}, {"full", 0, fuse.Status(syscall.ENOSPC), fuse.Status(syscall.ENOSPC)},
		} {
			inode := NewInodeDriveItem(helpers.CreateMockFile(env.MockClient, env.RootID, tc.id, tc.id, "old"))
			header := fuse.InHeader{NodeId: fs.InsertChild(env.RootID, inode)}
			fd, err := fs.content.Open(tc.id)
			require.NoError(t, err)
			_, err = fd.WriteAt([]byte("old"), 0)
			require.NoError(t, err)
			fs.SetTestHooks(&FilesystemTestHooks{WriteHook: func(_ *Filesystem, _ *fuse.WriteIn, data []byte) (uint32, fuse.Status, bool) {
				_, e := fd.WriteAt(data[:tc.n], 0)
				require.NoError(t, e)
				return tc.n, tc.status, true
			}})
			n, status := fs.Write(nil, &fuse.WriteIn{InHeader: header, Fh: 1}, []byte("new"))
			fs.ClearTestHooks()
			require.Equal(t, tc.n, n)
			require.Equal(t, tc.want, status)
			// OnlyOffice resizes the document even when the write failed.
			resize := &fuse.SetAttrIn{}
			resize.InHeader = header
			resize.Valid = fuse.FATTR_SIZE
			resize.Size = 1024
			require.Equal(t, tc.want, fs.SetAttr(nil, resize, &fuse.AttrOut{}))
			require.Equal(t, tc.want, fs.Fsync(nil, &fuse.FsyncIn{InHeader: header, Fh: 1}))
			require.NoError(t, fd.Close())
			for _, fh := range []uint64{2, 1} {
				require.Equal(t, tc.want, fs.Flush(nil, &fuse.FlushIn{InHeader: header, Fh: fh}))
			}
			require.Equal(t, "new"[:tc.n]+"old"[tc.n:], string(fs.content.Get(tc.id)))
		}
	})
}

func TestIT_FS_SaveFailedWrites(t *testing.T) {
	withSaveFS(t, func(fs *Filesystem, env *helpers.FSTestFixture) {
		mount := t.TempDir()
		fs.SetTestHooks(&FilesystemTestHooks{WriteHook: func(_ *Filesystem, _ *fuse.WriteIn, b []byte) (uint32, fuse.Status, bool) {
			if string(b) == "short" {
				return 1, fuse.OK, true
			}
			return 0, fuse.Status(syscall.ENOSPC), true
		}})
		defer fs.ClearTestHooks()
		server, err := fuse.NewServer(fs, mount, &fuse.MountOptions{Name: "onemount-write-test"})
		require.NoError(t, err)
		go server.Serve()
		defer func() { require.NoError(t, server.Unmount()) }()
		require.NoError(t, server.WaitMount())
		for _, tc := range []struct {
			name  string
			errno syscall.Errno
		}{{"short", syscall.EIO}, {"full", syscall.ENOSPC}} {
			file, err := os.Create(filepath.Join(mount, tc.name))
			require.NoError(t, err)
			_, err = file.WriteString(tc.name)
			require.ErrorIs(t, err, tc.errno)
			require.ErrorIs(t, file.Sync(), tc.errno)
			require.ErrorIs(t, file.Close(), tc.errno)
		}
	})
}
