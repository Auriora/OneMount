package system

import (
	"bytes"
	"github.com/hanwen/go-fuse/v2/fuse"
	"github.com/stretchr/testify/require"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/auriora/onemount/internal/fs"
	"github.com/auriora/onemount/internal/graph"
	"github.com/auriora/onemount/internal/testutil"
)

// liveMount keeps the cache outside the mount. Never recurse through a
// mount during cleanup, even when the kernel refuses an unmount.
func liveMount(t *testing.T) (string, *graph.Auth) {
	t.Helper()
	account := os.Getenv("ONEMOUNT_TEST_ACCOUNT")
	if IsMockAuthEnabled() || os.Getenv("ONEMOUNT_LIVE_MOUNT") != "1" || account == "" {
		t.Skip("requires explicit live mount opt-in and a disposable account")
	}
	path, err := testutil.GetAuthTokenPath()
	require.NoError(t, err)
	auth, err := graph.LoadAuthTokens(path)
	require.NoError(t, err)
	if !strings.EqualFold(account, auth.Account) || auth.ExpiresAt <= time.Now().Unix()+60 {
		t.Fatal("unexpected or expiring test login")
	}
	user, err := graph.GetUser(auth)
	if err != nil || !strings.EqualFold(account, user.UserPrincipalName) {
		t.Fatal("could not confirm disposable account")
	}
	return mountProbe(t, auth), auth
}

func mountProbe(t *testing.T, auth *graph.Auth) string {
	t.Helper()
	filesystem, err := fs.NewFilesystem(auth, t.TempDir(), 300)
	require.NoError(t, err)
	t.Cleanup(filesystem.Stop)
	root, err := filesystem.GetPath("/", nil)
	require.NoError(t, err)
	volume := fs.NewInode(".xdg-volume-info", fuse.S_IFREG|0644, root)
	volume.SetVirtualContent([]byte("[Volume Info]\nName=Probe\n"))
	filesystem.RegisterVirtualFile(volume)
	mount, err := os.MkdirTemp("", "onemount-probe-*")
	require.NoError(t, err)
	t.Cleanup(func() {
		if err := os.Remove(mount); err != nil {
			t.Error("could not remove empty test mount point")
		}
	})
	server, err := fuse.NewServer(filesystem, mount, fs.NewMountOptions("onemount-probe"))
	require.NoError(t, err)
	go server.Serve()
	t.Cleanup(func() {
		if err := server.Unmount(); err != nil {
			t.Error("could not unmount test filesystem")
		}
	})
	require.NoError(t, server.WaitMount())
	return mount
}

func waitPublished(t *testing.T, auth *graph.Auth, name, content string) {
	t.Helper()
	require.Eventually(t, func() bool {
		item, err := graph.GetItemPath("/"+name, auth)
		if err != nil || item == nil || item.Size != uint64(len(content)) {
			return false
		}
		data, _, err := graph.GetItemContent(item.ID, auth)
		return err == nil && bytes.Equal(data, []byte(content))
	}, 12*time.Second, 500*time.Millisecond, "missing independent cloud bytes")
}

func TestIT_SystemMountedFixture(t *testing.T) {
	m := graph.NewMockGraphClient()
	t.Cleanup(m.Cleanup)
	root := &graph.DriveItem{ID: "mock-root-id", Name: "root", Folder: &graph.Folder{}}
	m.AddMockItem("/me/drive/root", root)
	m.AddMockItems("/me/drive/items/"+root.ID+"/children", nil)
	mount := mountProbe(t, &m.Auth)
	entries, err := os.ReadDir(mount)
	require.NoError(t, err)
	for _, entry := range entries {
		require.NotEqual(t, "onemount.db", entry.Name())
	}
	info, err := os.Stat(filepath.Join(mount, ".xdg-volume-info"))
	require.NoError(t, err)
	require.False(t, info.IsDir())
}

// TestSystemST_Mount_01_01_RealOneDriveMount tests mounting with real OneDrive integration.
//
// Test Case ID: ST-MOUNT-01-01
// Description: Verify filesystem can mount and access real OneDrive content
// Prerequisites: Valid authentication tokens and network connectivity
// Expected Result: Mount succeeds and real OneDrive files are accessible
// Requirements: 2.1, 2.2, 3.1
func TestSystemST_Mount_01_01_RealOneDriveMount(t *testing.T) {
	mountPoint, _ := liveMount(t)
	// Test basic directory listing
	entries, err := os.ReadDir(mountPoint)
	if err != nil {
		t.Fatalf("Failed to read mount point directory: %v", err)
	}

	t.Logf("Found %d entries in OneDrive root", len(entries))
	// Test file stat operations
	for _, entry := range entries {
		if entry.IsDir() {
			continue // Skip directories for this test
		}

		filePath := filepath.Join(mountPoint, entry.Name())
		info, err := os.Stat(filePath)
		if err != nil {
			t.Error("could not stat a mounted entry")
			continue
		}

		if info.Size() < 0 {
			t.Error("negative file size")
		}

		if info.ModTime().IsZero() {
			t.Error("missing file timestamp")
		}

		// Only test first file to avoid long test times
		break
	}

	t.Log("Real OneDrive mount test completed successfully")
}

// TestSystemST_Mount_02_01_FileOperations tests file operations with real OneDrive.
//
// Test Case ID: ST-MOUNT-02-01
// Description: Verify file read/write operations work with real OneDrive
// Prerequisites: Valid authentication tokens and mounted filesystem
// Expected Result: File operations succeed and sync to OneDrive
// Requirements: 3.2, 4.1, 4.2
func TestSystemST_Mount_02_01_FileOperations(t *testing.T) {
	mountPoint, auth := liveMount(t)
	// Test file creation
	file, err := os.CreateTemp(mountPoint, "onemount-test-*.txt")
	require.NoError(t, err)
	testFilePath := file.Name()
	testContent := "OneMount synthetic mounted edit"
	_, err = file.WriteString(testContent)
	require.NoError(t, err)
	err = file.Close()
	if err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	// Verify file was created
	info, err := os.Stat(testFilePath)
	if err != nil {
		t.Fatalf("Failed to stat created file: %v", err)
	}

	if info.Size() != int64(len(testContent)) {
		t.Errorf("File size mismatch: expected %d, got %d", len(testContent), info.Size())
	}

	// Read file back
	readContent, err := os.ReadFile(testFilePath)
	if err != nil {
		t.Fatalf("Failed to read test file: %v", err)
	}

	if string(readContent) != testContent {
		t.Errorf("File content mismatch:\nExpected: %s\nGot: %s", testContent, string(readContent))
	}

	waitPublished(t, auth, filepath.Base(testFilePath), testContent)
	// Test file modification
	modifiedContent := testContent + "\nModified at: " + time.Now().String()
	err = os.WriteFile(testFilePath, []byte(modifiedContent), 0644)
	if err != nil {
		t.Fatalf("Failed to modify test file: %v", err)
	}

	// Verify modification
	readModified, err := os.ReadFile(testFilePath)
	if err != nil {
		t.Fatalf("Failed to read modified file: %v", err)
	}

	if string(readModified) != modifiedContent {
		t.Errorf("Modified file content mismatch:\nExpected: %s\nGot: %s", modifiedContent, string(readModified))
	}

	waitPublished(t, auth, filepath.Base(testFilePath), modifiedContent)
	// Clean up test file
	err = os.Remove(testFilePath)
	if err != nil {
		t.Errorf("Failed to remove test file: %v", err)
	}

	// This assertion covers local removal only.

	// Verify file was deleted
	if _, err := os.Stat(testFilePath); !os.IsNotExist(err) {
		t.Error("Test file still exists after deletion")
	}

	t.Log("File operations test completed successfully")
}

// TestSystemST_Mount_03_01_DirectoryOperations tests directory operations with real OneDrive.
//
// Test Case ID: ST-MOUNT-03-01
// Description: Verify directory create/delete operations work with real OneDrive
// Prerequisites: Valid authentication tokens and mounted filesystem
// Expected Result: Directory operations succeed and sync to OneDrive
// Requirements: 4.1
func TestSystemST_Mount_03_01_DirectoryOperations(t *testing.T) {
	mountPoint, auth := liveMount(t)
	testDirPath, err := os.MkdirTemp(mountPoint, "onemount-test-dir-*")
	if err != nil {
		t.Fatalf("Failed to create test directory: %v", err)
	}

	// Verify directory was created
	info, err := os.Stat(testDirPath)
	if err != nil {
		t.Fatalf("Failed to stat created directory: %v", err)
	}

	if !info.IsDir() {
		t.Error("Created path is not a directory")
	}

	// Create a file inside the directory
	testFileName := "test-file.txt"
	testFilePath := filepath.Join(testDirPath, testFileName)
	testContent := "File inside test directory"

	err = os.WriteFile(testFilePath, []byte(testContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create file in test directory: %v", err)
	}

	waitPublished(t, auth, filepath.Join(filepath.Base(testDirPath), testFileName), testContent)
	// List directory contents
	entries, err := os.ReadDir(testDirPath)
	if err != nil {
		t.Fatalf("Failed to read test directory: %v", err)
	}

	if len(entries) != 1 {
		t.Errorf("Expected 1 file in directory, got %d", len(entries))
	}

	if len(entries) > 0 && entries[0].Name() != testFileName {
		t.Errorf("Expected file name %s, got %s", testFileName, entries[0].Name())
	}

	// Clean up - remove file first, then directory
	err = os.Remove(testFilePath)
	if err != nil {
		t.Errorf("Failed to remove test file: %v", err)
	}

	err = os.Remove(testDirPath)
	if err != nil {
		t.Errorf("Failed to remove test directory: %v", err)
	}

	// This assertion covers local removal only.

	// Verify directory was deleted
	if _, err := os.Stat(testDirPath); !os.IsNotExist(err) {
		t.Error("Test directory still exists after deletion")
	}

	t.Log("Directory operations test completed successfully")
}
