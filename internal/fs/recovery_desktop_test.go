package fs

import (
	"bufio"
	"net/http"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/auriora/onemount/internal/graph"
	dbus "github.com/godbus/dbus/v5"
	"github.com/hanwen/go-fuse/v2/fuse"
	"github.com/stretchr/testify/require"
)

type recoveryNotifications struct{ messages chan string }

func (n *recoveryNotifications) Notify(app string, id uint32, icon, summary, body string, actions []string, hints map[string]dbus.Variant, timeout int32) (uint32, *dbus.Error) {
	n.messages <- body
	return 1, nil
}

func TestIT_FS_RecoveryDesktop(t *testing.T) {
	daemon := exec.Command("dbus-daemon", "--session", "--nofork", "--print-address=1")
	stdout, err := daemon.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, daemon.Start())
	defer func() { _ = daemon.Process.Kill(); _ = daemon.Wait() }()
	address, err := bufio.NewReader(stdout).ReadString('\n')
	require.NoError(t, err)
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", strings.TrimSpace(address))
	conn, err := dbus.ConnectSessionBus()
	require.NoError(t, err)
	defer conn.Close()
	sink := &recoveryNotifications{messages: make(chan string, 4)}
	const name = "org.freedesktop.Notifications"
	require.NoError(t, conn.Export(sink, "/org/freedesktop/Notifications", name))
	_, err = conn.RequestName(name, dbus.NameFlagDoNotQueue)
	require.NoError(t, err)
	f := openSaveTest(t, t.TempDir())
	f.SetOfflineMode(OfflineModeReadWrite)
	n := saveFile(t, f, "document", "private-name", "private-content")
	require.Equal(t, fuse.OK, syncEdit(f, n))
	require.Equal(t, "offline", f.GetFileStatus(n.ID()).ErrorCode)
	attemptSave(t, f, recoveryTransport{status: 403, server: &revisionServer{tag: "base"}})
	f.restoreStatus(f.pendingSave(n.ID()))
	select {
	case msg := <-sink.messages:
		require.Contains(t, msg, "onemount recover")
		require.NotContains(t, msg, "private")
	case <-time.After(3 * time.Second):
		t.Fatal("notification missing")
	}
	n.mu.RLock()
	status := string(n.xattrs["user.onemount.status"])
	n.mu.RUnlock()
	require.Equal(t, "Error", status)
	select {
	case <-sink.messages:
		t.Fatal("duplicate alert")
	case <-time.After(100 * time.Millisecond):
	}
}

func TestIT_FS_RecoveryAccountIsolation(t *testing.T) {
	first := openSaveTest(t, t.TempDir())
	first.SetOfflineMode(OfflineModeReadWrite)
	require.Equal(t, fuse.OK, syncEdit(first, saveFile(t, first, "document", "notes", "account one")))
	attemptSave(t, first, recoveryTransport{status: 401, server: &revisionServer{tag: "base"}})
	require.True(t, first.recoveryAuthPaused)
	second := openSaveTest(t, t.TempDir())
	second.auth.Account = "second@example.invalid"
	require.Equal(t, fuse.OK, syncEdit(second, saveFile(t, second, "document", "notes", "account two")))
	remote := &revisionServer{tag: "base"}
	old := graph.GetHTTPClient().(*http.Client)
	graph.SetHTTPClient(&http.Client{Transport: remote})
	defer graph.SetHTTPClient(old)
	second.uploads.startSaves()
	require.Eventually(t, func() bool { return second.pendingSave("document") == nil }, 2*time.Second, 10*time.Millisecond)
	require.Equal(t, "account two", string(remote.download(t)))
	require.Equal(t, "account one", string(first.content.Get("document")))
	require.True(t, first.pendingSave("document").Recovery.Failed)
}

func TestIT_FS_RecoveryExpiredSession(t *testing.T) {
	f := openSaveTest(t, t.TempDir())
	f.SetOfflineMode(OfflineModeReadWrite)
	require.Equal(t, fuse.OK, syncEdit(f, saveFile(t, f, "document", "notes", "data")))
	r := *f.pendingSave("document")
	r.Recovery = recoveryState{URL: "https://fixture.invalid/expired", Expires: time.Now().Add(-time.Minute), Offset: uploadChunkSize}
	r.Entry.Size = uploadChunkSize + 3
	require.False(t, f.sessionFor(&r).canResumeUpload())
	r.Recovery.Expires = time.Now().Add(time.Hour)
	require.True(t, f.sessionFor(&r).canResumeUpload())
	r.Recovery.Offset++
	require.False(t, f.sessionFor(&r).canResumeUpload())
}
