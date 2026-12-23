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
