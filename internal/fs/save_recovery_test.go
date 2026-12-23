package fs

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/auriora/onemount/internal/graph"
	"github.com/stretchr/testify/require"
)

// Rehearse rollback on cold copies. The only process that writes the
// source cache exits at the first opportunity after acknowledging "new".
func TestIT_FS_SaveRecoveryExercise(t *testing.T) {
	source := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^TestIT_FS_SaveCrashMatrix$")
	cmd.Env = append(os.Environ(), "OM_SAVE_CHILD="+source, "OM_SAVE_MODE=offline", "OM_SAVE_POINT=ack")
	out, err := cmd.CombinedOutput()
	require.Error(t, err)
	require.NotNil(t, cmd.ProcessState)
	require.Equal(t, 73, cmd.ProcessState.ExitCode(), string(out))
	copyCache := func(t *testing.T) string {
		t.Helper()
		dst := t.TempDir()
		require.NoError(t, exec.Command("cp", "-a", "--", source+"/.", dst).Run())
		return dst
	}
	read := func(t *testing.T, path string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		return string(data)
	}
	db := filepath.Join(source, "onemount.db")
	before := read(t, db)
	require.NotEmpty(t, before)
	// Discover the committed snapshot through the head, never by mtime.
	var snapshot string
	t.Run("export", func(t *testing.T) {
		fs := openSaveTest(t, copyCache(t))
		fs.SetOfflineMode(OfflineModeReadWrite)
		head := fs.pendingSave("document")
		require.NotNil(t, head)
		snapshot = head.Snapshot
		exported := filepath.Join(t.TempDir(), "notes")
		require.NoError(t, os.WriteFile(exported, fs.content.Get("document"), 0600))
		require.Equal(t, "new", read(t, exported))
	})
	require.NotEmpty(t, snapshot)
	original := filepath.Join(source, "saved-revisions", snapshot)
	for _, path := range []string{db, filepath.Dir(original), original} {
		info, err := os.Stat(path)
		require.NoError(t, err)
		require.Zero(t, info.Mode().Perm()&0077)
	}
	for _, fault := range []string{"corrupt", "foreign-account"} {
		t.Run(fault, func(t *testing.T) {
			dst := copyCache(t)
			live := filepath.Join(dst, "content", "document")
			require.NoError(t, os.WriteFile(live, []byte("later edit"), 0600))
			mock := graph.NewMockGraphClient()
			defer mock.Cleanup()
			mock.AddMockItem("/me/drive/root", &graph.DriveItem{ID: "mock-root-id", Name: "root", Folder: &graph.Folder{}})
			want := "damaged save snapshot"
			if fault == "corrupt" {
				require.NoError(t, os.WriteFile(filepath.Join(dst, "saved-revisions", snapshot), []byte("bad"), 0600))
			} else {
				mock.Auth.Account = "other@example.invalid"
				want = "invalid or foreign save record"
			}
			fs, err := NewFilesystem(&mock.Auth, dst, 0)
			if fs != nil {
				fs.Stop()
			}
			require.ErrorContains(t, err, want)
			require.Equal(t, "later edit", read(t, live))
		})
	}
	// Discard the failed rehearsal and restore a fresh copy. The working
	// file is deliberately absent so the read can only pass via replay.
	dst := copyCache(t)
	require.NoError(t, os.Remove(filepath.Join(dst, "content", "document")))
	fs := openSaveTest(t, dst)
	fs.SetOfflineMode(OfflineModeReadWrite)
	node, err := fs.GetChild(fs.root, "notes", fs.auth)
	require.NoError(t, err)
	require.Equal(t, "new", string(fs.content.Get(node.ID())))
	require.NotNil(t, fs.pendingSave(node.ID()))
	require.Equal(t, snapshot, fs.pendingSave(node.ID()).Snapshot)
	require.True(t, before == read(t, db))
	require.Equal(t, "new", read(t, original))
}
