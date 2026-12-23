package fs

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/auriora/onemount/internal/graph"
	"github.com/auriora/onemount/internal/testutil/helpers"
	"github.com/hanwen/go-fuse/v2/fuse"
	"github.com/stretchr/testify/require"
)

func renameEdit(fs *Filesystem, from, to string) fuse.Status {
	return fs.Rename(nil, &fuse.RenameIn{InHeader: fuse.InHeader{NodeId: 1}, Newdir: 1}, from, to)
}

func TestIT_FS_SaveRenameCrash(t *testing.T) {
	if dir := os.Getenv("OM_MOVE_CHILD"); dir != "" {
		fs := openSaveTest(t, dir)
		fs.SetOfflineMode(OfflineModeReadWrite)
		original := saveFile(t, fs, "document", "notes", "original")
		require.Equal(t, fuse.OK, syncEdit(fs, original))
		temp := saveFile(t, fs, "local-temp", "draft", "updated!")
		require.Equal(t, fuse.OK, syncEdit(fs, temp))
		point := os.Getenv("OM_MOVE_POINT")
		fs.SetTestHooks(&FilesystemTestHooks{SaveBoundary: func(p string) error {
			if p == point {
				os.Exit(73)
			}
			return nil
		}})
		require.Equal(t, fuse.OK, renameEdit(fs, "draft", "notes"))
		if point == "ack" {
			os.Exit(73)
		}
		t.Fatal("missing boundary")
	}
	for _, point := range []string{"rename-prepared", "transaction", "commit", "rename-committed", "rename-installed", "ack"} {
		t.Run(point, func(t *testing.T) {
			dir := t.TempDir()
			cmd := exec.Command(os.Args[0], "-test.run=^TestIT_FS_SaveRenameCrash$")
			cmd.Env = append(os.Environ(), "OM_MOVE_CHILD="+dir, "OM_MOVE_POINT="+point)
			out, err := cmd.CombinedOutput()
			require.Error(t, err)
			require.Equal(t, 73, cmd.ProcessState.ExitCode(), string(out))
			fs := openSaveTest(t, dir)
			node, err := fs.GetChild(fs.root, "notes", fs.auth)
			require.NoError(t, err)
			if point == "rename-prepared" || point == "transaction" {
				require.Equal(t, "original", string(fs.content.Get(node.ID())))
				return
			}
			require.Equal(t, "updated!", string(fs.content.Get(node.ID())))
			head := fs.pendingSave(node.ID())
			require.NotNil(t, head)
			require.NotNil(t, head.Move)
			backup, err := os.ReadFile(filepath.Join(fs.saveDir(), head.Move.Backup))
			require.NoError(t, err)
			require.Equal(t, "original", string(backup))
			_, err = fs.GetChild(fs.root, "draft", fs.auth)
			require.Error(t, err)
		})
	}
}

type moveServer struct{ applied bool }

func (s moveServer) RoundTrip(req *http.Request) (*http.Response, error) {
	code := 412
	data := []byte(`{"error":{"code":"preconditionFailed"}}`)
	if req.Method == "GET" && !s.applied {
		// The follow-up lookup cannot yet confirm the new name.
		code = 200
		data = []byte(`{"id":"document","name":"before","parentReference":{"id":"mock-root-id"},"eTag":"base"}`)
	}
	if req.Method == "GET" && s.applied {
		code = 200
		data = []byte(`{"id":"document","name":"after","parentReference":{"id":"mock-root-id"},"eTag":"next"}`)
	}
	return &http.Response{StatusCode: code, Header: make(http.Header), Request: req, Body: io.NopCloser(bytes.NewReader(data))}, nil
}

func TestIT_FS_SaveAmbiguousRename(t *testing.T) {
	withSaveFS(t, func(fs *Filesystem, env *helpers.FSTestFixture) {
		node := saveFile(t, fs, "document", "before", "edited")
		node.SetHasChanges(false)
		fs.SetTestHooks(&FilesystemTestHooks{SaveBoundary: func(point string) error {
			if point == "transaction" {
				return syscall.ENOSPC
			}
			return nil
		}})
		require.Equal(t, fuse.Status(syscall.ENOSPC), renameEdit(fs, "before", "after"))
		require.Equal(t, "before", node.Name())
		fs.ClearTestHooks()
		require.Equal(t, fuse.OK, renameEdit(fs, "before", "after"))
		defer graph.SetHTTPClient(&http.Client{Transport: env.MockClient})
		graph.SetHTTPClient(&http.Client{Transport: moveServer{}})
		fs.uploads.startSaves()
		require.Eventually(t, func() bool { return fs.GetFileStatus("document").Status == StatusError }, time.Second, 10*time.Millisecond)
		require.NotNil(t, fs.pendingSave("document"))
		require.Equal(t, "edited", string(fs.content.Get("document")))
		graph.SetHTTPClient(&http.Client{Transport: moveServer{true}})
		fs.uploads.startSaves()
		require.Eventually(t, func() bool { return fs.pendingSave("document") == nil }, 4*time.Second, 10*time.Millisecond)
		require.Equal(t, "after", node.Name())
	})
}

func TestIT_FS_SaveAcrossDirectories(t *testing.T) {
	withSaveFS(t, func(fs *Filesystem, env *helpers.FSTestFixture) {
		dir := NewInodeDriveItem(&graph.DriveItem{ID: "directory", Name: "folder", Folder: &graph.Folder{}, Parent: &graph.DriveItemParent{ID: fs.root}})
		fs.InsertChild(fs.root, dir)
		original := NewInodeDriveItem(&graph.DriveItem{ID: "document", Name: "notes", ETag: "base", File: &graph.File{}, Parent: &graph.DriveItemParent{ID: dir.ID()}})
		fs.InsertChild(dir.ID(), original)
		writeEdit(t, fs, original, "original")
		original.SetHasChanges(false)
		temp := saveFile(t, fs, "local-temp", "draft", "updated!")
		require.Equal(t, fuse.OK, syncEdit(fs, temp))
		require.Equal(t, fuse.OK, fs.Rename(nil, &fuse.RenameIn{InHeader: fuse.InHeader{NodeId: 1}, Newdir: dir.NodeID()}, "draft", "notes"))
		remote := &revisionServer{tag: "base", data: []byte("original")}
		graph.SetHTTPClient(&http.Client{Transport: remote})
		defer graph.SetHTTPClient(&http.Client{Transport: env.MockClient})
		fs.uploads.startSaves()
		require.Eventually(t, func() bool { return fs.pendingSave("local-temp") == nil }, 2*time.Second, 10*time.Millisecond)
		require.Equal(t, "updated!", string(remote.download(t)))
		require.Equal(t, "updated!", string(fs.content.Get("document")))
		require.Equal(t, dir.ID(), temp.ParentID())
		require.Equal(t, "document", temp.ID())
	})
}
