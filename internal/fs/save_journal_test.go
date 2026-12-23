package fs

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/auriora/onemount/internal/graph"
	"github.com/auriora/onemount/internal/testutil/helpers"
	"github.com/hanwen/go-fuse/v2/fuse"
	"github.com/stretchr/testify/require"
)

func saveFile(t *testing.T, fs *Filesystem, id, name, data string) *Inode {
	t.Helper()
	inode := NewInodeDriveItem(&graph.DriveItem{ID: id, Name: name, Parent: &graph.DriveItemParent{ID: fs.root}, File: &graph.File{}, ETag: "base"})
	fs.InsertChild(fs.root, inode)
	writeEdit(t, fs, inode, data)
	return inode
}

func writeEdit(t *testing.T, fs *Filesystem, inode *Inode, data string) {
	t.Helper()
	header := fuse.InHeader{NodeId: inode.NodeID()}
	n, status := fs.Write(nil, &fuse.WriteIn{InHeader: header, Size: uint32(len(data))}, []byte(data))
	require.Equal(t, fuse.OK, status)
	require.Equal(t, len(data), int(n))
}

func syncEdit(fs *Filesystem, inode *Inode) fuse.Status {
	return fs.Fsync(nil, &fuse.FsyncIn{InHeader: fuse.InHeader{NodeId: inode.NodeID()}})
}

func TestUT_SaveRollback(t *testing.T) {
	withSaveFS(t, func(fs *Filesystem, _ *helpers.FSTestFixture) {
		fs.SetOfflineMode(OfflineModeReadWrite)
		node := saveFile(t, fs, "journal", "notes", "")
		require.Equal(t, fuse.OK, syncEdit(fs, node))
		first := fs.pendingSave(node.ID())
		require.NotNil(t, first)
		require.Zero(t, first.Entry.Size)
		require.Equal(t, fuse.OK, syncEdit(fs, node))
		require.Same(t, first, fs.pendingSave(node.ID()))
		writeEdit(t, fs, node, "new")
		for _, point := range []string{"copy", "file-sync", "publish", "directory-sync", "serialize", "transaction"} {
			fs.SetTestHooks(&FilesystemTestHooks{SaveBoundary: func(p string) error {
				if point == p {
					return syscall.ENOSPC
				}
				return nil
			}})
			require.Equal(t, fuse.Status(syscall.ENOSPC), syncEdit(fs, node), point)
			require.Same(t, first, fs.pendingSave(node.ID()))
		}
		fs.ClearTestHooks()
		require.NoError(t, fs.recoverSaves())
		require.Empty(t, fs.content.Get(node.ID()))
	})
}

func openSaveTest(t *testing.T, dir string) *Filesystem {
	t.Helper()
	mock := graph.NewMockGraphClient()
	root := &graph.DriveItem{ID: "mock-root-id", Name: "root", Folder: &graph.Folder{}}
	mock.AddMockItem("/me/drive/root", root)
	mock.AddMockItems("/me/drive/items/"+root.ID+"/children", nil)
	fs, err := NewFilesystem(&mock.Auth, dir, 0)
	require.NoError(t, err)
	waitForPrefetchIdle(t, fs)
	t.Cleanup(func() { fs.Stop(); mock.Cleanup() })
	return fs
}

// Each writer exits without Stop, descriptor close or deferred cleanup.
// A fresh mount must see the previous head until the transaction commits.
func TestIT_FS_SaveCrashMatrix(t *testing.T) {
	if dir := os.Getenv("OM_SAVE_CHILD"); dir != "" {
		fs := openSaveTest(t, dir)
		if os.Getenv("OM_SAVE_MODE") == "offline" {
			fs.SetOfflineMode(OfflineModeReadWrite)
		}
		node := saveFile(t, fs, "document", "notes", "old")
		require.Equal(t, fuse.OK, syncEdit(fs, node))
		writeEdit(t, fs, node, "new")
		point := os.Getenv("OM_SAVE_POINT")
		fs.SetTestHooks(&FilesystemTestHooks{SaveBoundary: func(p string) error {
			if p == point {
				os.Exit(73)
			}
			return nil
		}})
		require.Equal(t, fuse.OK, syncEdit(fs, node))
		if point == "ack" {
			os.Exit(73)
		}
		t.Fatal("missing boundary")
	}
	for _, mode := range []string{"online", "offline"} {
		for _, point := range []string{"copy", "file-sync", "publish", "directory-sync", "serialize", "transaction", "commit", "ack"} {
			t.Run(mode+"-"+point, func(t *testing.T) {
				dir := t.TempDir()
				cmd := exec.Command(os.Args[0], "-test.run=^TestIT_FS_SaveCrashMatrix$")
				cmd.Env = append(os.Environ(), "OM_SAVE_CHILD="+dir, "OM_SAVE_MODE="+mode, "OM_SAVE_POINT="+point)
				out, err := cmd.CombinedOutput()
				require.Error(t, err)
				require.Equal(t, 73, cmd.ProcessState.ExitCode(), string(out))
				fs := openSaveTest(t, dir)
				head := fs.pendingSave("document")
				require.NotNil(t, head)
				want := "old"
				if point == "commit" || point == "ack" {
					want = "new"
				}
				require.Equal(t, want, string(fs.content.Get("document")))
				saved, err := os.ReadFile(filepath.Join(fs.saveDir(), head.Snapshot))
				require.NoError(t, err)
				require.Equal(t, want, string(saved))
				inode, err := fs.GetChild(fs.root, "notes", fs.auth)
				require.NoError(t, err)
				require.Equal(t, "document", inode.ID())
			})
		}
	}
}
