package fs

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/auriora/onemount/internal/graph"
	"github.com/auriora/onemount/internal/testutil/helpers"
	"github.com/hanwen/go-fuse/v2/fuse"
	"github.com/stretchr/testify/require"
)

// The runner attaches to a mount owned by this fixture. The editor never
// receives a login. The fixture takes the expected bytes from the committed
// journal before permitting publication to the simulated service.
func TestIT_FS_QualificationEditor(t *testing.T) {
	driver, editor := os.Getenv("ONEMOUNT_ONLYOFFICE"), os.Getenv("ONEMOUNT_EDITOR_DIR")
	if driver == "" || editor == "" {
		t.Skip("requires isolated editor image")
	}
	for _, ext := range []string{"docx", "xlsx"} {
		t.Run(ext, func(t *testing.T) {
			withSaveFS(t, func(f *Filesystem, env *helpers.FSTestFixture) {
				f.SetOfflineMode(OfflineModeReadWrite)
				initial, err := os.ReadFile(filepath.Join(editor, "converter/empty/en-US/new."+ext))
				require.NoError(t, err)
				folder := NewInodeDriveItem(&graph.DriveItem{ID: "directory", Name: "om-test-office", Folder: &graph.Folder{}, Parent: &graph.DriveItemParent{ID: f.root}})
				f.InsertChild(f.root, folder)
				for _, file := range []struct {
					id, name string
					data     []byte
				}{{"identity", "identity.txt", []byte("synthetic")}, {"document", "probe." + ext, initial}} {
					node := NewInodeDriveItem(&graph.DriveItem{ID: file.id, Name: file.name, ETag: "base", Size: uint64(len(file.data)), File: &graph.File{Hashes: graph.Hashes{QuickXorHash: graph.QuickXORHash(&file.data)}}, Parent: &graph.DriveItemParent{ID: folder.ID()}})
					f.InsertChild(folder.ID(), node)
					require.NoError(t, f.content.Insert(file.id, file.data))
				}
				mount := t.TempDir()
				server, err := fuse.NewServer(f, mount, NewMountOptions("onemount-qualification"))
				require.NoError(t, err)
				go server.Serve()
				defer func() { require.NoError(t, server.Unmount()) }()
				require.NoError(t, server.WaitMount())
				profile := startHostProfile(t, f, env, mount)
				private := t.TempDir()
				adapter := filepath.Join(private, "fixture")
				require.NoError(t, os.WriteFile(adapter, []byte(`#!/bin/bash
set -eu
base=$(dirname "$0")
case "$1" in
identity) printf synthetic ;;
capture)
  touch "$base/request"
  for i in {1..100}; do
    if test -f "$base/expected"; then cat "$base/expected"; exit 0; fi
    sleep .05
  done
  exit 1 ;;
read) if test -f "$base/download"; then cat "$base/download"; fi ;;
*) exit 1 ;;
esac
`), 0700))
				h := sha256.New()
				binary, err := os.Open("/proc/self/exe")
				require.NoError(t, err)
				_, err = io.Copy(h, binary)
				require.NoError(t, err)
				require.NoError(t, binary.Close())
				config := map[string]any{
					"mount": mount, "workspace": folder.Name(), "pid": os.Getpid(),
					"build":           fmt.Sprintf("%x", h.Sum(nil)),
					"identity_sha256": fmt.Sprintf("%x", sha256.Sum256([]byte("synthetic"))),
					"mode":            "fixture-" + ext, "run": "fixture", "account_class": "synthetic",
					"adapter": adapter, "editor": driver, "editor_dir": editor,
					"probe_seconds": 35, "publication_seconds": 5, "operation_seconds": 43,
					"beat": 1, "sample_seconds": 0.2, "scale": 0,
				}
				raw, err := json.Marshal(config)
				require.NoError(t, err)
				command := exec.Command("python3", "-c", "import json,sys,runner; sys.exit(runner.run(json.loads(sys.argv[1]),sys.argv[2]))", string(raw), filepath.Join(private, "run"))
				command.Dir = "../../scripts/qualification"
				var output bytes.Buffer
				command.Stderr = &output
				if profile != nil {
					profile.begin(t)
				}
				require.NoError(t, command.Start())
				done := make(chan error, 1)
				go func() { done <- command.Wait() }()
				timeout := time.After(43 * time.Second)
				ticker := time.NewTicker(50 * time.Millisecond)
				defer ticker.Stop()
				remote := &revisionServer{tag: "base", data: initial}
				defer graph.SetHTTPClient(&http.Client{Transport: env.MockClient})
				published := false
				for {
					select {
					case err := <-done:
						events, _ := os.ReadFile(filepath.Join(private, "run", "events.jsonl"))
						require.NoError(t, err, "%s %s", output.String(), events)
						require.True(t, published)
						if profile != nil {
							profile.finish(t)
						}
						require.Contains(t, string(events), `"event":"complete"`)
						require.Contains(t, string(events), `"event":"heartbeat"`)
						require.Contains(t, string(events), `"event":"ack"`)
						return
					case <-timeout:
						_ = command.Process.Kill()
						t.Fatal("editor rehearsal timed out")
					case <-ticker.C:
						if published {
							continue
						}
						if _, err := os.Stat(filepath.Join(private, "request")); err != nil {
							continue
						}
						head := f.pendingSave("document")
						require.NotNil(t, head)
						data, err := os.ReadFile(filepath.Join(f.saveDir(), head.Snapshot))
						require.NoError(t, err)
						require.True(t, containsOfficeEdit(t, data, ext, "OMfixture"))
						if profile != nil {
							profile.drain(t)
						}
						graph.SetHTTPClient(&http.Client{Transport: remote})
						f.Lock()
						f.offline = false
						f.Unlock()
						f.uploads.startSaves()
						require.Eventually(t, func() bool { return f.pendingSave("document") == nil }, 4*time.Second, 20*time.Millisecond)
						require.NoError(t, os.WriteFile(filepath.Join(private, "download"), remote.download(t), 0600))
						require.NoError(t, os.WriteFile(filepath.Join(private, "expected.tmp"), data, 0600))
						require.NoError(t, os.Rename(filepath.Join(private, "expected.tmp"), filepath.Join(private, "expected")))
						published = true
					}
				}
			})
		})
	}
}

// TestIT_FS_QualificationLanes keeps the continuity daemon alive while a
// separate test process unmounts and recreates its own disposable filesystem.
func TestIT_FS_QualificationLanes(t *testing.T) {
	fault := os.Getenv("ONEMOUNT_FIXTURE_FAULT_MOUNT")
	withSaveFS(t, func(f *Filesystem, env *helpers.FSTestFixture) {
		f.SetOfflineMode(OfflineModeReadWrite)
		mount := fault
		if mount == "" {
			mount = t.TempDir()
		}
		for _, ext := range []string{"docx", "xlsx"} {
			name := "probe." + ext
			node := NewInodeDriveItem(&graph.DriveItem{ID: ext, Name: name, ETag: "base", File: &graph.File{}, Parent: &graph.DriveItemParent{ID: f.root}})
			f.InsertChild(f.root, node)
			require.NoError(t, f.content.Insert(ext, []byte{}))
		}
		identity := NewInode("instance", fuse.S_IFREG|0444, f.GetID(f.root))
		identity.SetVirtualContent([]byte(fmt.Sprint(os.Getpid())))
		f.RegisterVirtualFile(identity)
		server, err := fuse.NewServer(f, mount, NewMountOptions("onemount-lane"))
		require.NoError(t, err)
		go server.Serve()
		require.NoError(t, server.WaitMount())
		mounted := true
		defer func() {
			if mounted {
				require.NoError(t, server.Unmount())
			}
		}()
		if fault != "" {
			require.NoError(t, os.WriteFile(os.Getenv("ONEMOUNT_LANE_READY"), []byte("ready"), 0600))
			_, err := io.Copy(io.Discard, os.Stdin)
			require.NoError(t, err)
			return
		}
		private := t.TempDir()
		ready := filepath.Join(private, "ready")
		lane := t.TempDir()
		start := func() func() {
			child := exec.Command(os.Args[0], "-test.run=^TestIT_FS_QualificationLanes$", "-test.timeout=35s")
			child.Env = append(os.Environ(), "ONEMOUNT_FIXTURE_FAULT_MOUNT="+lane, "ONEMOUNT_LANE_READY="+ready)
			control, err := child.StdinPipe()
			require.NoError(t, err)
			require.NoError(t, child.Start())
			t.Cleanup(func() { _ = control.Close() })
			require.Eventually(t, func() bool { _, err := os.Stat(ready); return err == nil }, 5*time.Second, 10*time.Millisecond)
			require.NoError(t, os.Remove(ready))
			return func() { require.NoError(t, control.Close()); require.NoError(t, child.Wait()) }
		}
		stop := start()
		defer func() { stop() }()
		command := exec.Command("python3", "mounted_rehearsal.py", private, mount, lane)
		command.Dir = "../../scripts/qualification"
		var output bytes.Buffer
		command.Stdout = &output
		command.Stderr = &output
		require.NoError(t, command.Start())
		done := make(chan error, 1)
		go func() { done <- command.Wait() }()
		tick := time.NewTicker(20 * time.Millisecond)
		defer tick.Stop()
		timeout := time.After(32 * time.Second)
		restarted := false
		for {
			select {
			case err := <-done:
				require.NoError(t, err, "%s", output.String())
				require.True(t, restarted)
				require.False(t, mounted)
				for _, ext := range []string{"docx", "xlsx"} {
					_, err := os.Stat(filepath.Join(mount, "probe."+ext))
					require.True(t, os.IsNotExist(err), "write escaped to backing directory")
				}
				t.Log(output.String())
				return
			case <-timeout:
				_ = command.Process.Kill()
				t.Fatal("lane fixture timed out")
			case <-tick.C:
				if !restarted {
					if _, err := os.Stat(filepath.Join(private, "restart")); err == nil {
						stop()
						stop = start()
						restarted = true
						require.NoError(t, os.WriteFile(filepath.Join(private, "restarted"), nil, 0600))
					}
				}
				if mounted {
					if _, err := os.Stat(filepath.Join(private, "unmount")); err == nil {
						require.NoError(t, server.Unmount())
						mounted = false
					}
				}
			}
		}
	})
}
