package fs

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/auriora/onemount/internal/graph"
	"github.com/auriora/onemount/internal/testutil/helpers"
	"github.com/hanwen/go-fuse/v2/fuse"
	"github.com/stretchr/testify/require"
)

func containsOfficeEdit(t *testing.T, data []byte, ext, marker string) bool {
	t.Helper()
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	require.NoError(t, err)
	for _, part := range archive.File {
		if (ext == "docx" && part.Name == "word/document.xml") || (ext == "xlsx" && (part.Name == "xl/sharedStrings.xml" || strings.HasPrefix(part.Name, "xl/worksheets/"))) {
			reader, err := part.Open()
			require.NoError(t, err)
			body, err := io.ReadAll(reader)
			require.NoError(t, reader.Close())
			require.NoError(t, err)
			if bytes.Contains(body, []byte(marker)) {
				return true
			}
		}
	}
	return false
}

func TestIT_FS_OnlyOffice(t *testing.T) {
	runOffice(t, false)
}
func TestIT_FS_OnlyOfficeFullDisk(t *testing.T) {
	runOffice(t, true)
}

func runOffice(t *testing.T, full bool) {
	driver := os.Getenv("ONEMOUNT_ONLYOFFICE")
	if driver == "" {
		t.Skip("requires the isolated OnlyOffice GUI driver")
	}
	for _, ext := range []string{"docx", "xlsx"} {
		t.Run(ext, func(t *testing.T) {
			withSaveFS(t, func(fs *Filesystem, env *helpers.FSTestFixture) {
				editor := os.Getenv("ONEMOUNT_EDITOR_DIR")
				require.NotEmpty(t, editor)
				original, err := os.ReadFile(filepath.Join(editor, "converter/empty/en-US/new."+ext))
				require.NoError(t, err)
				marker := fmt.Sprintf("OneMount%d", time.Now().UnixNano())
				require.False(t, containsOfficeEdit(t, original, ext, marker))
				name := "probe." + ext
				node := saveFile(t, fs, "document", name, string(original))
				node.SetHasChanges(false)
				node.mu.Lock()
				node.DriveItem.File.Hashes.QuickXorHash = graph.QuickXORHash(&original)
				item := node.DriveItem
				node.mu.Unlock()
				env.MockClient.AddMockItems("/me/drive/items/"+fs.root+"/children", []*graph.DriveItem{&item})
				env.MockClient.AddMockItem("/me/drive/items/document", &item)
				fs.SetOfflineMode(OfflineModeReadWrite)
				var failures atomic.Int32
				if full {
					node.SetHasChanges(true)
					require.Equal(t, fuse.OK, syncEdit(fs, node))
					fs.SetTestHooks(&FilesystemTestHooks{WriteHook: func(_ *Filesystem, in *fuse.WriteIn, _ []byte) (uint32, fuse.Status, bool) {
						if in.NodeId != node.NodeID() {
							return 0, 0, false
						}
						failures.Add(1)
						return 0, fuse.Status(syscall.ENOSPC), true
					}})
					defer fs.ClearTestHooks()
				}
				mount := t.TempDir()
				server, err := fuse.NewServer(fs, mount, &fuse.MountOptions{Name: "onemount-editor", Debug: false})
				require.NoError(t, err)
				go server.Serve()
				defer func() { require.NoError(t, server.Unmount()) }()
				require.NoError(t, server.WaitMount())
				path := filepath.Join(mount, name)
				cmd := exec.Command(driver, path, marker)
				cmd.Dir = editor
				if full {
					cmd.Env = append(os.Environ(), "ONEMOUNT_INJECT_FULL=1")
				}
				out, err := cmd.CombinedOutput()
				require.NoError(t, err, string(out))
				if full {
					require.Positive(t, failures.Load())
					head := fs.pendingSave(node.ID())
					require.NotNil(t, head)
					prior, err := os.ReadFile(filepath.Join(fs.saveDir(), head.Snapshot))
					require.NoError(t, err)
					require.True(t, bytes.Equal(original, prior))
					require.True(t, bytes.Equal(original, fs.content.Get(node.ID())))
					return
				}
				require.NoFileExists(t, filepath.Join(mount, ".~lock."+name+"#"))
				require.Same(t, node, fs.GetID("document"))
				reopened, err := os.ReadFile(path)
				require.NoError(t, err)
				require.True(t, containsOfficeEdit(t, reopened, ext, marker), "missing saved edit")
				copyPath := filepath.Join(t.TempDir(), name)
				require.NoError(t, exec.Command("cp", path, copyPath).Run())
				copied, err := os.ReadFile(copyPath)
				require.NoError(t, err)
				require.True(t, bytes.Equal(reopened, copied))
				if dir := os.Getenv("ONEMOUNT_OFFICE_OUTPUT"); dir != "" {
					require.NoError(t, os.WriteFile(filepath.Join(dir, name), copied, 0600))
				}
				remote := &revisionServer{tag: "base", data: original}
				graph.SetHTTPClient(&http.Client{Transport: remote})
				defer graph.SetHTTPClient(&http.Client{Transport: env.MockClient})
				fs.Lock()
				fs.offline = false
				fs.Unlock()
				fs.uploads.startSaves()
				require.Eventually(t, func() bool { return bytes.Equal(reopened, remote.download(t)) }, 4*time.Second, 100*time.Millisecond)
			})
		})
	}
}

// Replay the editor's direct write and final size change, then exercise
// replacement with the same real OOXML bytes. Keep cloud credentials
// out of the editor container.
func TestIT_FS_OfficeReplay(t *testing.T) {
	dir := os.Getenv("ONEMOUNT_OFFICE_OUTPUT")
	if dir == "" {
		t.Skip("requires edited OnlyOffice fixtures")
	}
	for _, ext := range []string{"docx", "xlsx"} {
		t.Run(ext, func(t *testing.T) {
			edited, err := os.ReadFile(filepath.Join(dir, "probe."+ext))
			require.NoError(t, err)
			require.True(t, containsOfficeEdit(t, edited, ext, "OneMount"))
			withSaveFS(t, func(fs *Filesystem, env *helpers.FSTestFixture) {
				fs.SetOfflineMode(OfflineModeReadWrite)
				mount := t.TempDir()
				server, err := fuse.NewServer(fs, mount, &fuse.MountOptions{Name: "onemount-replay"})
				require.NoError(t, err)
				go server.Serve()
				defer func() { require.NoError(t, server.Unmount()) }()
				require.NoError(t, server.WaitMount())
				path := filepath.Join(mount, "notes."+ext)
				original, err := os.ReadFile(filepath.Join(os.Getenv("ONEMOUNT_EDITOR_DIR"), "converter/empty/en-US/new."+ext))
				require.NoError(t, err)
				for _, replace := range []bool{false, true} {
					require.NoError(t, os.WriteFile(path, original, 0600))
					target := path
					if replace {
						target = path + ".tmp"
					}
					file, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY, 0600)
					require.NoError(t, err)
					_, err = file.WriteAt(edited, 0)
					require.NoError(t, err)
					require.NoError(t, file.Truncate(int64(len(edited))))
					require.NoError(t, file.Close())
					if replace {
						require.NoError(t, os.Rename(target, path))
					}
					got, err := os.ReadFile(path)
					require.NoError(t, err)
					require.True(t, bytes.Equal(edited, got))
				}
			})
		})
	}
}

// TestIT_FS_OfficeCloud runs separately from the editor, with only the
// approved synthetic fixtures and a read-only test account reference.
// No existing remote path is updated or deleted.
func TestIT_FS_OfficeCloud(t *testing.T) {
	if os.Getenv("ONEMOUNT_OFFICE_LIVE") != "1" {
		t.Skip("requires explicit disposable account opt-in")
	}
	dir := os.Getenv("ONEMOUNT_OFFICE_OUTPUT")
	account := os.Getenv("ONEMOUNT_TEST_ACCOUNT")
	require.NotEmpty(t, dir)
	require.NotEmpty(t, account)
	path := os.Getenv("ONEMOUNT_AUTH_PATH")
	auth, err := graph.LoadAuthTokens(path)
	require.NoError(t, err)
	auth.Path = path
	require.True(t, strings.EqualFold(account, auth.Account), "wrong test identity")
	require.Greater(t, auth.ExpiresAt, time.Now().Unix()+60)
	graph.SetHTTPClient(nil)
	user, err := graph.GetUser(auth)
	if err != nil || !strings.EqualFold(account, user.UserPrincipalName) {
		t.Fatal("unable to confirm disposable account with Graph")
	}
	root, err := graph.GetItem("root", auth)
	require.NoError(t, err)
	require.NotEmpty(t, root.ID)
	for _, ext := range []string{"docx", "xlsx"} {
		t.Run(ext, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(dir, "probe."+ext))
			require.NoError(t, err)
			require.True(t, containsOfficeEdit(t, data, ext, "OneMount"))
			name := fmt.Sprintf("OneMount-T006-%d.%s", time.Now().UnixNano(), ext)
			session := &UploadSession{ID: "local-probe", Generation: 1, ParentID: root.ID, Name: name, Size: uint64(len(data)), Data: data, QuickXORHash: graph.QuickXORHash(&data), ModTime: time.Now()}
			if err := session.Upload(auth); err != nil {
				t.Fatal("conditional upload failed")
			}
			require.False(t, isLocalID(session.ID))
			// Read the content endpoint by the confirmed item ID, without the mount
			// or any of its metadata and content caches.
			downloaded, _, err := graph.GetItemContent(session.ID, auth)
			if err != nil {
				t.Fatal("independent download failed")
			}
			require.True(t, bytes.Equal(data, downloaded))
			require.True(t, containsOfficeEdit(t, downloaded, ext, "OneMount"))
			t.Logf("verified %s (%d bytes)", name, len(data))
		})
	}
}
