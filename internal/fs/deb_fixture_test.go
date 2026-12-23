package fs

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestIT_FS_DebSeed exports only a synthetic root for the offline package probe.
// Refuse to reuse a directory that could contain an existing cache.
func TestIT_FS_DebSeed(t *testing.T) {
	dir := os.Getenv("ONEMOUNT_DEB_SEED")
	if dir == "" {
		t.Skip("requires a fresh output directory for the package probe")
	}
	require.NoError(t, os.Mkdir(dir, 0700))
	fs := openSaveTest(t, dir)
	fs.SetOfflineMode(OfflineModeReadWrite)
	fs.SerializeAll()
}
