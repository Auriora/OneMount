package fs

import (
	"net/http"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/auriora/onemount/internal/graph"
	"github.com/auriora/onemount/internal/testutil/helpers"
	"github.com/hanwen/go-fuse/v2/fuse"
	"github.com/stretchr/testify/require"
)

func TestIT_FS_SaveProtection(t *testing.T) {
	for _, scenario := range []string{"stale", "edit", "delete", "before-sync"} {
		t.Run(scenario, func(t *testing.T) {
			withSaveFS(t, func(fs *Filesystem, env *helpers.FSTestFixture) {
				fs.SetOfflineMode(OfflineModeReadWrite)
				node := saveFile(t, fs, "document", "notes", "latest local")
				id := node.ID()
				if scenario != "before-sync" {
					require.Equal(t, fuse.OK, syncEdit(fs, node))
				}
				d := &graph.DriveItem{ID: id, ETag: "other", Name: "notes", File: &graph.File{}}
				if scenario == "stale" {
					d.ETag = "base"
				}
				if scenario == "delete" {
					d.Deleted = &graph.Deleted{}
				}
				require.NoError(t, fs.applyDelta(d))
				require.Equal(t, fuse.OK, syncEdit(fs, node))
				_, err := fs.downloads.QueueDownload(id)
				require.Error(t, err)
				require.NoError(t, fs.content.Close(id))
				path := fs.content.contentPath(id)
				old := time.Now().Add(-72 * time.Hour)
				require.NoError(t, os.Chtimes(path, old, old))
				fs.content.updateCacheEntry(id, 12)
				fs.content.SetMaxCacheSize(1)
				_, err = fs.content.CleanupCache(1)
				require.NoError(t, err)
				require.FileExists(t, path)
				if scenario != "stale" {
					require.NotEmpty(t, fs.pendingSave(id).Conflict)
					require.NoError(t, fs.recoverSaves())
					require.Equal(t, StatusConflict, fs.GetFileStatus(id).Status)
				} else {
					require.Empty(t, fs.pendingSave(id).Conflict)
				}
				mount := t.TempDir()
				server, err := fuse.NewServer(fs, mount, &fuse.MountOptions{Name: "onemount-save-test"})
				require.NoError(t, err)
				go server.Serve()
				defer func() { require.NoError(t, server.Unmount()) }()
				require.NoError(t, server.WaitMount())
				data, err := os.ReadFile(filepath.Join(mount, "notes"))
				require.NoError(t, err)
				copyPath := filepath.Join(t.TempDir(), "copy")
				require.NoError(t, os.WriteFile(copyPath, data, 0600))
				copied, err := os.ReadFile(copyPath)
				require.NoError(t, err)
				require.Equal(t, "latest local", string(copied))
			})
		})
	}
}

func TestIT_FS_SaveConditionalConflict(t *testing.T) {
	withSaveFS(t, func(fs *Filesystem, env *helpers.FSTestFixture) {
		remote := &revisionServer{tag: "changed", data: []byte("remote version")}
		graph.SetHTTPClient(&http.Client{Transport: remote})
		defer graph.SetHTTPClient(&http.Client{Transport: env.MockClient})
		node := saveFile(t, fs, "document", "notes", "local version")
		require.Equal(t, fuse.OK, syncEdit(fs, node))
		fs.uploads.startSaves()
		require.Eventually(t, func() bool { r := fs.pendingSave("document"); return r != nil && r.Conflict != "" }, 4*time.Second, 10*time.Millisecond)
		require.NoError(t, fs.recoverSaves())
		fs.uploads.startSaves()
		require.Equal(t, StatusConflict, fs.GetFileStatus("document").Status)
		require.Equal(t, "remote version", string(remote.download(t)))
		require.Equal(t, "local version", string(fs.content.Get("document")))
	})
}

func TestIT_FS_SaveEmpty(t *testing.T) {
	withSaveFS(t, func(fs *Filesystem, _ *helpers.FSTestFixture) {
		fs.SetOfflineMode(OfflineModeReadWrite)
		mount := t.TempDir()
		server, err := fuse.NewServer(fs, mount, &fuse.MountOptions{Name: "onemount-empty-test"})
		require.NoError(t, err)
		go server.Serve()
		defer func() { require.NoError(t, server.Unmount()) }()
		require.NoError(t, server.WaitMount())
		path := filepath.Join(mount, "notes")
		for _, data := range []string{"", "contents", ""} {
			require.NoError(t, os.WriteFile(path, []byte(data), 0600))
			node, err := fs.GetChild(fs.root, "notes", fs.auth)
			require.NoError(t, err)
			head := fs.pendingSave(node.ID())
			require.NotNil(t, head)
			snapshot, err := os.ReadFile(filepath.Join(fs.saveDir(), head.Snapshot))
			require.NoError(t, err)
			require.Equal(t, data, string(snapshot))
		}
	})
}

func TestUT_SaveMissingRevision(t *testing.T) {
	withSaveFS(t, func(fs *Filesystem, env *helpers.FSTestFixture) {
		node := saveFile(t, fs, "document", "notes", "local")
		node.mu.Lock()
		node.DriveItem.ETag = ""
		node.mu.Unlock()
		require.Equal(t, fuse.OK, syncEdit(fs, node))
		head := fs.pendingSave(node.ID())
		require.NotNil(t, head)
		require.ErrorIs(t, fs.uploads.sendSave(head, fs.sessionFor(head)), graph.ErrRevisionConflict)
		require.Equal(t, "local", string(fs.content.Get(node.ID())))
	})
}

func TestUT_SaveCacheMiss(t *testing.T) {
	withSaveFS(t, func(fs *Filesystem, env *helpers.FSTestFixture) {
		fs.SetOfflineMode(OfflineModeReadWrite)
		node := saveFile(t, fs, "document", "notes", "saved")
		require.Equal(t, fuse.OK, syncEdit(fs, node))
		open := func() fuse.Status {
			return fs.Open(nil, &fuse.OpenIn{InHeader: fuse.InHeader{NodeId: node.NodeID()}}, &fuse.OpenOut{})
		}
		require.NoError(t, fs.content.Delete(node.ID()))
		require.Equal(t, fuse.OK, open())
		require.Equal(t, "saved", string(fs.content.Get(node.ID())))
		writeEdit(t, fs, node, "later")
		require.NoError(t, fs.content.Delete(node.ID()))
		require.Equal(t, fuse.EIO, open())
		require.Equal(t, fuse.EIO, syncEdit(fs, node))
		require.NoFileExists(t, fs.content.contentPath(node.ID()))
	})
}

func TestUT_SaveEditorRefresh(t *testing.T) {
	withSaveFS(t, func(fs *Filesystem, env *helpers.FSTestFixture) {
		node := saveFile(t, fs, "document", "notes", "original")
		node.SetHasChanges(false)
		originalID := node.NodeID()
		next := graph.DriveItem{ID: "document", Name: "notes", ETag: "other", Parent: &graph.DriveItemParent{ID: fs.root}, File: &graph.File{}}
		require.Same(t, node, fs.refreshRemoteChild(&next))
		require.Same(t, node, fs.GetNodeID(originalID))
		writeEdit(t, fs, node, "modified")
		require.Equal(t, fuse.OK, syncEdit(fs, node))
		require.Equal(t, "base", fs.pendingSave(node.ID()).Entry.ETag)
	})
}

func TestUT_SaveUnlinkLocalLock(t *testing.T) {
	withSaveFS(t, func(fs *Filesystem, env *helpers.FSTestFixture) {
		fs.SetOfflineMode(OfflineModeReadWrite)
		node := saveFile(t, fs, "local-lock", ".~lock.notes.docx#", "lock")
		require.Equal(t, fuse.OK, syncEdit(fs, node))
		head := fs.pendingSave(node.ID())
		require.NotNil(t, head)
		require.Equal(t, fuse.OK, fs.Unlink(nil, &fuse.InHeader{NodeId: 1}, node.Name()))
		require.NoError(t, fs.recoverSaves())
		require.Nil(t, fs.pendingSave(node.ID()))
		require.NoFileExists(t, filepath.Join(fs.saveDir(), head.Snapshot))
		existing := saveFile(t, fs, "document", "notes", "saved")
		require.Equal(t, fuse.OK, syncEdit(fs, existing))
		require.Equal(t, fuse.Status(syscall.EBUSY), fs.Unlink(nil, &fuse.InHeader{NodeId: 1}, existing.Name()))
		require.NotNil(t, fs.pendingSave(existing.ID()))
	})
}
