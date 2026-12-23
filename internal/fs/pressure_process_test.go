package fs

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/hanwen/go-fuse/v2/fuse"
	"github.com/stretchr/testify/require"
)

func cgroupNumber(t *testing.T, name string) uint64 {
	t.Helper()
	v, err := os.ReadFile("/sys/fs/cgroup/" + name)
	require.NoError(t, err)
	var n uint64
	_, err = fmt.Sscan(string(v), &n)
	require.NoError(t, err)
	return n
}

// Use a real mount and a separate writer so kernel close, page cache
// and process death are exercised. No signal is sent outside this test.
func TestIT_FS_PressureProcess(t *testing.T) {
	scenario := os.Getenv("ONEMOUNT_PRESSURE_CASE")
	switch scenario {
	case "editor-swap", "editor-noswap", "daemon-swap", "daemon-noswap", "control":
	default:
		t.Skip("requires isolated victim profile")
	}
	root := os.Getenv("OM_PRESSURE_ROOT")
	if root == "" {
		root = t.TempDir()
	}
	path := func(name string) string { return filepath.Join(root, name) }
	mark := func(name string) { require.NoError(t, os.WriteFile(path(name), nil, 0600)) }
	await := func(name string) {
		require.Eventually(t, func() bool { _, err := os.Stat(path(name)); return err == nil }, 10*time.Second, 10*time.Millisecond)
	}
	switch os.Getenv("OM_PRESSURE_ROLE") {
	case "daemon":
		f := openSaveTest(t, path("cache"))
		f.SetOfflineMode(OfflineModeReadWrite)
		n := saveFile(t, f, "document", "notes", "before")
		require.Equal(t, fuse.OK, syncEdit(f, n))
		server, err := fuse.NewServer(f, path("mount"), &fuse.MountOptions{Name: "onemount-pressure"})
		require.NoError(t, err)
		go server.Serve()
		require.NoError(t, server.WaitMount())
		mark("mounted")
		await("stop")
		require.NoError(t, server.Unmount())
		return
	case "editor":
		file, err := os.OpenFile(path("mount/notes"), os.O_RDWR, 0)
		require.NoError(t, err)
		_, err = file.WriteAt([]byte("edited"), 0)
		require.NoError(t, err)
		require.NoError(t, file.Sync())
		// For daemon death leave an unflushed write in the mount. For
		// editor death keep the unsubmitted change in the editor process.
		draft := []byte("draft!")
		if strings.HasPrefix(scenario, "daemon-") {
			_, err = file.WriteAt(draft, 0)
			require.NoError(t, err)
		}
		mark("ack")
		await("close")
		if !strings.HasPrefix(scenario, "daemon-") {
			require.NoError(t, file.Close())
		}
		return
	}
	limit := cgroupNumber(t, "memory.max")
	require.EqualValues(t, 768<<20, limit)
	swap := cgroupNumber(t, "memory.swap.max")
	if strings.HasSuffix(scenario, "-swap") {
		require.Positive(t, swap)
	} else {
		require.Zero(t, swap)
	}
	require.NoError(t, os.Mkdir(path("mount"), 0700))
	start := func(role string) *exec.Cmd {
		cmd := exec.Command(os.Args[0], "-test.run=^TestIT_FS_PressureProcess$")
		cmd.Env = append(os.Environ(), "OM_PRESSURE_ROOT="+root, "OM_PRESSURE_ROLE="+role)
		cmd.Stderr = os.Stderr
		require.NoError(t, cmd.Start())
		t.Cleanup(func() {
			if cmd.ProcessState == nil {
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
			}
		})
		return cmd
	}
	daemon := start("daemon")
	await("mounted")
	var pressure []byte
	if scenario != "control" {
		// Only touch memory after checking the disposable container's ceiling.
		// Keep a margin for the writer, daemon and race runtime.
		var err error
		pressure, err = syscall.Mmap(-1, 0, 480<<20, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
		require.NoError(t, err)
		defer syscall.Munmap(pressure)
		for i := 0; i < len(pressure); i += os.Getpagesize() {
			pressure[i] = 1
		}
	}
	editor := start("editor")
	await("ack")
	if swap > 0 {
		// Linux MADV_PAGEOUT asks for reclaim of this private test mapping only.
		const madvPageout = 21
		if err := syscall.Madvise(pressure[:64<<20], madvPageout); err != nil {
			t.Logf("pageout unavailable: %v", err)
		}
	}
	memory := cgroupNumber(t, "memory.current")
	usedSwap := cgroupNumber(t, "memory.swap.current")
	kill := func(cmd *exec.Cmd) {
		require.NoError(t, cmd.Process.Kill())
		require.Error(t, cmd.Wait())
		require.Equal(t, syscall.SIGKILL, cmd.ProcessState.Sys().(syscall.WaitStatus).Signal())
	}
	switch {
	case strings.HasPrefix(scenario, "editor-"):
		kill(editor)
		mark("stop")
		require.NoError(t, daemon.Wait())
	case strings.HasPrefix(scenario, "daemon-"):
		kill(daemon)
		mark("close")
		require.NoError(t, editor.Wait())
		// The mount is private to this namespace and owned by the dead child.
		_ = exec.Command("fusermount3", "-uz", path("mount")).Run()
		if _, err := os.Stat(path("mount")); err != nil {
			require.NoError(t, exec.Command("fusermount", "-uz", path("mount")).Run())
		}
	default:
		mark("close")
		require.NoError(t, editor.Wait())
		mark("stop")
		require.NoError(t, daemon.Wait())
	}
	events, err := os.ReadFile("/sys/fs/cgroup/memory.events")
	require.NoError(t, err)
	t.Logf("victim=%s daemon=%s editor=%s memory=%d swapLimit=%d swapUsed=%d events=%s", scenario, daemon.ProcessState, editor.ProcessState, memory, swap, usedSwap, strings.Join(strings.Fields(string(events)), " "))
	require.Contains(t, string(events), "oom_kill 0\n")
	f := openSaveTest(t, path("cache"))
	require.Equal(t, "edited", string(f.content.Get("document")))
	require.NotNil(t, f.pendingSave("document"))
}
