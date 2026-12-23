package fs

import (
	"os"
	"os/exec"
	"testing"

	"github.com/auriora/onemount/internal/graph"
	"github.com/auriora/onemount/internal/testutil/helpers"
	"github.com/hanwen/go-fuse/v2/fuse"
	"github.com/stretchr/testify/require"
)

// TestIT_FS_NemoReal runs only in an isolated Docker desktop with a private bus.
func TestIT_FS_NemoReal(t *testing.T) {
	driver := os.Getenv("ONEMOUNT_NEMO_PROBE")
	if driver == "" {
		t.Skip("requires the isolated Nemo desktop driver")
	}
	withSaveFS(t, func(fs *Filesystem, env *helpers.FSTestFixture) {
		node := saveFile(t, fs, "ready", "Readiness.txt", "hello")
		node.mu.RLock()
		item := node.DriveItem
		node.mu.RUnlock()
		env.MockClient.AddMockItems("/me/drive/items/"+fs.root+"/children", []*graph.DriveItem{&item})
		env.MockClient.AddMockItem("/me/drive/items/ready", &item)
		fs.SetOfflineMode(OfflineModeReadWrite)
		mount := t.TempDir()
		server, err := fuse.NewServer(fs, mount, NewMountOptions("onemount"))
		require.NoError(t, err)
		go server.Serve()
		defer func() { require.NoError(t, server.Unmount()) }()
		require.NoError(t, server.WaitMount())
		out, err := exec.Command(driver, mount).CombinedOutput()
		require.NoError(t, err, string(out))
		require.Contains(t, string(out), "Nemo accepted the pending edit emblem")
	})
}
