package fs

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/auriora/onemount/internal/graph"
	"github.com/auriora/onemount/internal/testutil/helpers"
	"github.com/godbus/dbus/v5"
	"github.com/hanwen/go-fuse/v2/fuse"
	"github.com/stretchr/testify/require"
)

const volumeInfo = "[Volume Info]\nName=Probe\n"

func mountNemoFixture(t *testing.T, fs *Filesystem, env *helpers.FSTestFixture, status FileStatus) (string, *Inode) {
	t.Helper()
	node := saveFile(t, fs, "ready", "Readiness.txt", "hello")
	node.mu.RLock()
	item := node.DriveItem
	node.mu.RUnlock()
	env.MockClient.AddMockItems("/me/drive/items/"+fs.root+"/children", []*graph.DriveItem{&item})
	env.MockClient.AddMockItem("/me/drive/items/ready", &item)
	fs.SetOfflineMode(OfflineModeReadWrite)
	v := NewInode(".xdg-volume-info", fuse.S_IFREG|0644, fs.GetID(fs.root))
	v.SetVirtualContent([]byte(volumeInfo))
	fs.RegisterVirtualFile(v)
	fs.SetFileStatus(node.ID(), FileStatusInfo{Status: status, Timestamp: time.Now()})
	fs.updateFileStatus(node)
	mount := t.TempDir()
	server, err := fuse.NewServer(fs, mount, NewMountOptions("onemount"))
	require.NoError(t, err)
	go server.Serve()
	t.Cleanup(func() { require.NoError(t, server.Unmount()) })
	require.NoError(t, server.WaitMount())
	return mount, node
}

func observeNemo(t *testing.T, mount string, private bool) func(string) {
	t.Helper()
	log := filepath.Join(t.TempDir(), "events")
	cmd := exec.Command(os.Getenv("ONEMOUNT_NEMO_PROBE"), mount, log)
	if private {
		cmd = exec.Command("dbus-run-session", "--", os.Getenv("ONEMOUNT_NEMO_PROBE"), mount, log)
	}
	require.NoError(t, cmd.Start())
	t.Cleanup(func() { require.NoError(t, os.WriteFile(log+".done", nil, 0600)); require.NoError(t, cmd.Wait()) })
	start := time.Now()
	offset := 0
	return func(event string) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for {
			data, _ := os.ReadFile(log)
			marker := event + "\n"
			if i := strings.Index(string(data[offset:]), marker); i >= 0 {
				offset += i + len(marker)
				t.Logf("%v %s", time.Since(start), event)
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("missing %q in %s", event, data)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
}

// TestIT_FS_NemoReal runs only in an isolated Docker desktop with a private bus.
func TestIT_FS_NemoReal(t *testing.T) {
	if os.Getenv("ONEMOUNT_NEMO_PROBE") == "" {
		t.Skip("requires the isolated Nemo desktop driver")
	}
	withSaveFS(t, func(fs *Filesystem, env *helpers.FSTestFixture) {
		mount, node := mountNemoFixture(t, fs, env, StatusLocalModified)
		path := filepath.Join(mount, "Readiness.txt")
		check := func(status FileStatus) {
			data, err := os.ReadFile(filepath.Join(mount, ".xdg-volume-info"))
			require.NoError(t, err)
			require.Equal(t, volumeInfo, string(data))
			var buf [64]byte
			n, err := syscall.Getxattr(path, "user.onemount.status", buf[:])
			require.NoError(t, err)
			require.Equal(t, status.String(), string(buf[:n]))
		}
		publish := func(status FileStatus) {
			fs.SetFileStatus(node.ID(), FileStatusInfo{Status: status, Timestamp: time.Now()})
			fs.updateFileStatus(node)
			check(status)
		}
		check(StatusLocalModified)
		seen := observeNemo(t, mount, false)
		connected := "Connected to OneMount D-Bus service: " + fs.dbusServer.serviceName
		seen(connected)
		seen("accepted emblem-synchronizing-locally-modified " + path)
		publish(StatusSyncing)
		seen("signal Syncing")
		seen("accepted emblem-synchronizing " + path)
		fs.dbusServer.Stop()
		require.NoFileExists(t, DBusServiceNameFile)
		publish(StatusError)
		seen("accepted emblem-error " + path)
		require.NoError(t, fs.dbusServer.Start())
		seen(connected)
		seen("accepted emblem-error " + path)
		publish(StatusConflict)
		seen("signal Conflict")
		seen("accepted emblem-warning " + path)
	})
}

// TestIT_FS_NemoTwoMounts uses matching paths and IDs with different statuses.
// Both independent bus clients share a session, while a second Nemo process
// uses its own session to avoid Nemo forwarding the window to the first one.
func TestIT_FS_NemoTwoMounts(t *testing.T) {
	if os.Getenv("ONEMOUNT_NEMO_PROBE") == "" {
		t.Skip("requires the isolated Nemo desktop driver")
	}
	old := DBusServiceName
	defer func() { DBusServiceName = old }()
	fixture := func(label string, run func(*Filesystem, *helpers.FSTestFixture)) {
		SetDBusServiceNamePrefix(label)
		f := helpers.SetupMockFSTestFixture(t, label, func(auth *graph.Auth, dir string, ttl int) (interface{}, error) {
			auth.Account = label + "@example.invalid"
			return NewFilesystem(auth, dir, ttl)
		})
		f.Use(t, func(t *testing.T, data interface{}) {
			env := getFSTestFixture(t, data)
			fs := env.FS.(*Filesystem)
			waitForPrefetchIdle(t, fs)
			run(fs, env)
		})
	}
	fixture("fixtureA", func(a *Filesystem, envA *helpers.FSTestFixture) {
		ma, _ := mountNemoFixture(t, a, envA, StatusLocalModified)
		fixture("fixtureB", func(b *Filesystem, envB *helpers.FSTestFixture) {
			mb, _ := mountNemoFixture(t, b, envB, StatusError)
			seenA := observeNemo(t, ma, false)
			seenB := observeNemo(t, mb, true)
			seenA("accepted emblem-synchronizing-locally-modified " + ma + "/Readiness.txt")
			seenB("accepted emblem-error " + mb + "/Readiness.txt")
			clients := make([]dbus.BusObject, 2)
			mounts := []*Filesystem{a, b}
			statuses := []FileStatus{StatusLocalModified, StatusError}
			for i, fs := range mounts {
				conn, err := dbus.ConnectSessionBus()
				require.NoError(t, err)
				defer conn.Close()
				clients[i] = conn.Object(fs.dbusServer.serviceName, DBusObjectPath)
			}
			const samples = 100
			report := func(i int, mode string, d []time.Duration) {
				sort.Slice(d, func(i, j int) bool { return d[i] < d[j] })
				t.Logf("mount=%d mode=%s n=%d p50=%v p95=%v", i, mode, len(d), d[49], d[94])
			}
			measure := func(i int, mode string) {
				times := make([]time.Duration, samples)
				for k := range times {
					var got string
					start := time.Now()
					err := clients[i].Call(DBusInterface+".GetFileStatus", 0, "/Readiness.txt").Store(&got)
					times[k] = time.Since(start)
					if err != nil || got != statuses[i].String() {
						t.Errorf("mount %d: status %q, err %v", i, got, err)
						return
					}
				}
				report(i, mode, times)
			}
			measure(0, "single")
			measure(1, "single")
			done := make(chan struct{})
			go func() { defer close(done); measure(0, "concurrent") }()
			measure(1, "concurrent")
			<-done
			for i, fs := range mounts {
				ids := []string{"ready"}
				for j := 1; j < 32; j++ {
					id := fmt.Sprintf("row-%d", j)
					fs.SetFileStatus(id, FileStatusInfo{Status: statuses[i]})
					ids = append(ids, id)
				}
				single, batch := make([]time.Duration, samples), make([]time.Duration, samples)
				var values [32]FileStatusInfo
				for k := range batch {
					start := time.Now()
					for j, id := range ids {
						values[j] = fs.GetFileStatus(id)
					}
					single[k] = time.Since(start)
					start = time.Now()
					got := fs.GetFileStatusBatch(ids)
					batch[k] = time.Since(start)
					require.Len(t, got, len(ids))
					for j, id := range ids {
						require.Equal(t, statuses[i], values[j].Status)
						require.Equal(t, values[j], got[id])
					}
				}
				report(i, "local-32", single)
				report(i, "batch-32", batch)
			}
			b.dbusServer.Stop()
			measure(0, "survivor")
		})
	})
}
