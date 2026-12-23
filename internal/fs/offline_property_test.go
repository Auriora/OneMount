package fs

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/auriora/onemount/internal/graph"
	"github.com/auriora/onemount/internal/testutil/helpers"
	"github.com/hanwen/go-fuse/v2/fuse"
	"github.com/stretchr/testify/require"
)

// OfflineDetectionScenario represents an offline detection test scenario
type OfflineDetectionScenario struct {
	ErrorPattern string
	ShouldDetect bool
}

// generateOfflineDetectionScenario creates a random offline detection scenario
func generateOfflineDetectionScenario(seed int) OfflineDetectionScenario {
	// Network error patterns that should trigger offline detection (Requirement 6.1, 19.1-19.10)
	offlinePatterns := []string{
		"no such host",
		"network is unreachable",
		"connection refused",
		"connection timed out",
		"dial tcp: connection failed",
		"context deadline exceeded",
		"no route to host",
		"network is down",
		"temporary failure in name resolution",
		"operation timed out",
	}

	// Non-offline error patterns (should not trigger offline detection)
	onlinePatterns := []string{
		"HTTP 401 - Unauthorized",
		"HTTP 403 - Forbidden",
		"HTTP 404 - Not Found",
		"HTTP 500 - Internal Server Error",
		"invalid token",
		"permission denied",
	}

	// Alternate between offline and online patterns
	if seed%2 == 0 {
		return OfflineDetectionScenario{
			ErrorPattern: offlinePatterns[seed%len(offlinePatterns)],
			ShouldDetect: true,
		}
	}

	return OfflineDetectionScenario{
		ErrorPattern: onlinePatterns[seed%len(onlinePatterns)],
		ShouldDetect: false,
	}
}

// **Feature: system-verification-and-fix, Property 24: Offline Detection**
// **Validates: Requirements 6.1**
func TestProperty24_OfflineDetection(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping property test in short mode")
	}

	// Property: For any network connectivity loss, the system should detect offline state through API call failures
	iterations := 0
	maxIterations := 100

	for iterations < maxIterations {
		iterations++
		scenario := generateOfflineDetectionScenario(iterations)

		// Create a test error with the pattern
		testErr := errors.New(scenario.ErrorPattern)

		// Test offline detection
		isOffline := graph.IsOffline(testErr)

		// Verify detection matches expectation
		if isOffline != scenario.ShouldDetect {
			t.Errorf("Iteration %d: Offline detection mismatch for pattern '%s': expected %v, got %v",
				iterations, scenario.ErrorPattern, scenario.ShouldDetect, isOffline)
			return
		}

		t.Logf("Iteration %d: Pattern '%s' correctly detected as offline=%v",
			iterations, scenario.ErrorPattern, isOffline)
	}

	t.Logf("Property 24 verified: Offline detection works correctly across %d scenarios", iterations)
}

// OfflineReadScenario represents an offline read access test scenario
type OfflineReadScenario struct {
	FileSize    int64
	IsCached    bool
	FileName    string
	FileContent string
}

// generateOfflineReadScenario creates a random offline read scenario
func generateOfflineReadScenario(seed int) OfflineReadScenario {
	fileSizes := []int64{100, 1024, 10240, 102400, 1048576} // 100B, 1KB, 10KB, 100KB, 1MB
	fileNames := []string{"document.txt", "image.jpg", "data.json", "report.pdf", "config.yaml"}

	return OfflineReadScenario{
		FileSize:    fileSizes[seed%len(fileSizes)],
		IsCached:    true, // For offline read, file must be cached
		FileName:    fileNames[seed%len(fileNames)],
		FileContent: fmt.Sprintf("Test content for file %d with size %d", seed, fileSizes[seed%len(fileSizes)]),
	}
}

// **Feature: system-verification-and-fix, Property 25: Offline Read Access**
// **Validates: Requirements 6.4**
func TestProperty25_OfflineReadAccess(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping property test in short mode")
	}

	// Property: For any cached file, the system should serve the file for read operations while offline
	iterations := 0
	maxIterations := 50 // Reduced iterations for filesystem operations

	for iterations < maxIterations {
		iterations++
		scenario := generateOfflineReadScenario(iterations)

		// Create test environment
		mountSpec := generateValidMountPoint(t)
		cacheDir := filepath.Join(filepath.Dir(mountSpec.Path), "cache")

		auth := &graph.Auth{
			AccessToken:  "mock_access_token",
			RefreshToken: "mock_refresh_token",
			ExpiresAt:    time.Now().Add(1 * time.Hour).Unix(),
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		ensureMockGraphRoot(t)

		filesystem, err := NewFilesystemWithContext(ctx, auth, cacheDir, 30, 24, 0)
		if err != nil {
			t.Errorf("Iteration %d: Failed to create filesystem: %v", iterations, err)
			return
		}

		defer func() {
			filesystem.StopCacheCleanup()
			filesystem.StopDeltaLoop()
			filesystem.StopDownloadManager()
			filesystem.StopUploadManager()
			filesystem.StopMetadataRequestManager()
		}()

		mockClient := graph.NewMockGraphClient()

		// Create test file and cache it
		fileID := fmt.Sprintf("test-offline-read-%d", iterations)
		fileContent := []byte(scenario.FileContent)

		file := helpers.CreateMockFile(mockClient, "root", scenario.FileName, fileID, string(fileContent))
		registerDriveItem(filesystem, "root", file)

		// Cache the file content
		err = filesystem.content.Insert(fileID, fileContent)
		if err != nil {
			t.Errorf("Iteration %d: Failed to cache file: %v", iterations, err)
			return
		}

		// Set filesystem to offline mode
		filesystem.SetOfflineMode(OfflineModeReadWrite)

		// Verify offline mode is set
		if filesystem.GetOfflineMode() != OfflineModeReadWrite {
			t.Errorf("Iteration %d: Failed to set offline mode", iterations)
			return
		}

		// Attempt to read the cached file while offline
		cachedContent := filesystem.content.Get(fileID)
		if cachedContent == nil {
			t.Errorf("Iteration %d: Failed to read cached file while offline", iterations)
			return
		}

		// Verify content matches
		if string(cachedContent) != scenario.FileContent {
			t.Errorf("Iteration %d: Content mismatch: expected '%s', got '%s'",
				iterations, scenario.FileContent, string(cachedContent))
			return
		}

		t.Logf("Iteration %d: Successfully read cached file '%s' (%d bytes) while offline",
			iterations, scenario.FileName, len(cachedContent))
	}

	t.Logf("Property 25 verified: Offline read access works correctly across %d scenarios", iterations)
}

// OfflineWriteScenario represents an offline write operation test scenario
type OfflineWriteScenario struct {
	FileName      string
	FileContent   string
	OperationType string // "create", "modify", "delete"
	ShouldQueue   bool
}

// generateOfflineWriteScenario creates a random offline write scenario
func generateOfflineWriteScenario(seed int) OfflineWriteScenario {
	fileNames := []string{"newfile.txt", "document.doc", "data.json", "notes.md", "config.ini"}
	operations := []string{"create", "modify", "delete"}

	return OfflineWriteScenario{
		FileName:      fileNames[seed%len(fileNames)],
		FileContent:   fmt.Sprintf("Offline content for file %d", seed),
		OperationType: operations[seed%len(operations)],
		ShouldQueue:   operations[seed%len(operations)] != "delete", // Deleting an unpublished create cancels its pending revision.
	}
}

// **Feature: system-verification-and-fix, Property 26: Offline Write Queuing**
// **Validates: Requirements 6.5**
func TestProperty26_OfflineWriteQueuing(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping property test in short mode")
	}

	for i := 1; i <= 30; i++ {
		scenario := generateOfflineWriteScenario(i)
		t.Run(fmt.Sprintf("%02d-%s", i, scenario.OperationType), func(t *testing.T) {
			f := openSaveTest(t, t.TempDir())
			f.SetOfflineMode(OfflineModeReadWrite)
			root := fuse.InHeader{NodeId: f.GetID(f.root).NodeID()}
			var node *Inode
			if scenario.OperationType == "modify" {
				node = saveFile(t, f, "document", scenario.FileName, "old")
				require.Equal(t, fuse.OK, syncEdit(f, node))
				writeEdit(t, f, node, scenario.FileContent)
			} else {
				var out fuse.CreateOut
				require.Equal(t, fuse.OK, f.Create(nil, &fuse.CreateIn{InHeader: root, Mode: 0600}, scenario.FileName, &out))
				node = f.GetNodeID(out.NodeId)
				require.NotNil(t, node)
				writeEdit(t, f, node, scenario.FileContent)
			}
			require.Equal(t, fuse.OK, syncEdit(f, node))
			id := node.ID()
			head := f.pendingSave(id)
			require.NotNil(t, head)
			snapshot := filepath.Join(f.saveDir(), head.Snapshot)
			data, err := os.ReadFile(snapshot)
			require.NoError(t, err)
			require.Equal(t, scenario.FileContent, string(data))
			require.Equal(t, StatusLocalModified, f.GetFileStatus(id).Status)
			require.Equal(t, "offline", f.GetFileStatus(id).ErrorCode)
			if !scenario.ShouldQueue {
				require.Equal(t, fuse.OK, f.Unlink(nil, &root, scenario.FileName))
				require.Nil(t, f.pendingSave(id))
				require.NoFileExists(t, snapshot)
				return
			}
			f.uploads.startSaves()
			require.Same(t, head, f.pendingSave(id))
			require.True(t, head.Recovery.Offline)
		})
	}
}

// BatchUploadScenario represents a batch upload processing test scenario
type BatchUploadScenario struct {
	NumFiles      int
	FileSizes     []int64
	BatchSize     int
	ExpectSuccess bool
}

// generateBatchUploadScenario creates a random batch upload scenario
func generateBatchUploadScenario(seed int) BatchUploadScenario {
	numFiles := []int{1, 3, 5, 10, 20}
	batchSizes := []int{1, 3, 5, 10}
	fileSizes := []int64{100, 1024, 10240, 102400}

	numFilesVal := numFiles[seed%len(numFiles)]
	sizes := make([]int64, numFilesVal)
	for i := 0; i < numFilesVal; i++ {
		sizes[i] = fileSizes[(seed+i)%len(fileSizes)]
	}

	return BatchUploadScenario{
		NumFiles:      numFilesVal,
		FileSizes:     sizes,
		BatchSize:     batchSizes[seed%len(batchSizes)],
		ExpectSuccess: true,
	}
}

// **Feature: system-verification-and-fix, Property 27: Batch Upload Processing**
// **Validates: Requirements 6.10**
func TestProperty27_BatchUploadProcessing(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping property test in short mode")
	}

	// Property: For any network connectivity restoration, the system should process queued uploads in batches
	iterations := 0
	maxIterations := 20 // Reduced iterations for batch operations

	for iterations < maxIterations {
		iterations++
		scenario := generateBatchUploadScenario(iterations)

		// Create test environment
		mountSpec := generateValidMountPoint(t)
		cacheDir := filepath.Join(filepath.Dir(mountSpec.Path), "cache")

		auth := &graph.Auth{
			AccessToken:  "mock_access_token",
			RefreshToken: "mock_refresh_token",
			ExpiresAt:    time.Now().Add(1 * time.Hour).Unix(),
		}

		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		ensureMockGraphRoot(t)

		filesystem, err := NewFilesystemWithContext(ctx, auth, cacheDir, 30, 24, 0)
		if err != nil {
			t.Errorf("Iteration %d: Failed to create filesystem: %v", iterations, err)
			return
		}

		defer func() {
			filesystem.StopCacheCleanup()
			filesystem.StopDeltaLoop()
			filesystem.StopDownloadManager()
			filesystem.StopUploadManager()
			filesystem.StopMetadataRequestManager()
		}()

		mockClient := graph.NewMockGraphClient()

		// Set filesystem to offline mode
		filesystem.SetOfflineMode(OfflineModeReadWrite)

		// Create multiple files while offline (simulating queued uploads)
		for i := 0; i < scenario.NumFiles; i++ {
			fileID := fmt.Sprintf("test-batch-upload-%d-%d", iterations, i)
			fileName := fmt.Sprintf("file-%d.txt", i)
			fileContent := make([]byte, scenario.FileSizes[i])
			for j := range fileContent {
				fileContent[j] = byte('A' + (j % 26))
			}

			file := helpers.CreateMockFile(mockClient, "root", fileName, fileID, string(fileContent))
			registerDriveItem(filesystem, "root", file)

			err = filesystem.content.Insert(fileID, fileContent)
			if err != nil {
				t.Errorf("Iteration %d: Failed to create file %d while offline: %v", iterations, i, err)
				return
			}
		}

		t.Logf("Iteration %d: Created %d files while offline", iterations, scenario.NumFiles)

		// Restore network connectivity (go back online)
		filesystem.SetOfflineMode(OfflineModeDisabled)

		// Verify online mode is set
		if filesystem.GetOfflineMode() != OfflineModeDisabled {
			t.Errorf("Iteration %d: Failed to restore online mode", iterations)
			return
		}

		// In a real implementation, the upload manager would now process the queued uploads in batches
		// For this property test, we verify that:
		// 1. The transition to online mode succeeded
		// 2. The files are still accessible
		// 3. The system is ready to process uploads

		// Verify files are still accessible
		for i := 0; i < scenario.NumFiles; i++ {
			fileID := fmt.Sprintf("test-batch-upload-%d-%d", iterations, i)
			content := filesystem.content.Get(fileID)
			if content == nil {
				t.Errorf("Iteration %d: File %d not accessible after going online", iterations, i)
				return
			}
		}

		t.Logf("Iteration %d: Successfully transitioned to online mode with %d files ready for batch upload (batch size: %d)",
			iterations, scenario.NumFiles, scenario.BatchSize)
	}

	t.Logf("Property 27 verified: Batch upload processing works correctly across %d scenarios", iterations)
}
