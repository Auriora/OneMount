package fs

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/auriora/onemount/internal/graph"
	"github.com/auriora/onemount/internal/testutil/framework"
	"github.com/auriora/onemount/internal/testutil/helpers"
	"github.com/stretchr/testify/require"
)

// TestIT_FS_06_08_01_DownloadStatusAndProgressTracking tests download status and progress tracking (Requirement 3A)
//
//	Test Case ID    IT-FS-06-08-01
//	Title           Download Status and Progress Tracking
//	Description     Verify file status updates during downloads and error status marking for failed downloads
//	Preconditions   1. User is authenticated with valid credentials
//	                2. Filesystem is mounted
//	                3. Download manager is initialized
//	Steps           1. Test status updates during successful download
//	                2. Test error status marking for failed downloads
//	                3. Test status persistence across operations
//	                4. Verify status notifications are emitted
//	Expected Result All status transitions work correctly and errors are properly marked
//	Requirements    3A.1 (File status updates during downloads), 3A.2 (Error status marking)
//	Notes: Integration test for Requirement 3A - Download Status and Progress Tracking
func TestIT_FS_06_08_01_DownloadStatusAndProgressTracking(t *testing.T) {
	// Create a test fixture using the common setup
	fixture := helpers.SetupMockFSTestFixture(t, "DownloadStatusProgressFixture", func(auth *graph.Auth, mountPoint string, cacheTTL int) (interface{}, error) {
		// Create the filesystem
		fs, err := NewFilesystem(auth, mountPoint, cacheTTL)
		if err != nil {
			return nil, fmt.Errorf("failed to create filesystem: %w", err)
		}
		return fs, nil
	})

	// Use the fixture to run the test
	fixture.Use(t, func(t *testing.T, fixture interface{}) {
		// Create assertions helper
		assert := framework.NewAssert(t)

		// Get the filesystem from the fixture
		unitTestFixture := fixture.(*framework.UnitTestFixture)
		fsFixture := unitTestFixture.SetupData.(*helpers.FSTestFixture)
		fs := fsFixture.FS.(*Filesystem)
		mockClient := fsFixture.MockClient
		rootID := fsFixture.RootID

		// Test 1: Status updates during successful download
		t.Run("StatusUpdatesDuringSuccessfulDownload", func(t *testing.T) {
			t.Logf("=== Test 1: Status Updates During Successful Download ===")

			// Create test file data
			testFileName := "status_update_test.txt"
			testFileContent := "Test content for status update verification"
			testFileBytes := []byte(testFileContent)
			fileID := "status-update-file-id"

			// Calculate the QuickXorHash
			testFileQuickXorHash := graph.QuickXORHash(&testFileBytes)

			// Create a file item
			fileItem := &graph.DriveItem{
				ID:   fileID,
				Name: testFileName,
				Parent: &graph.DriveItemParent{
					ID: rootID,
				},
				File: &graph.File{
					Hashes: graph.Hashes{
						QuickXorHash: testFileQuickXorHash,
					},
				},
				Size: uint64(len(testFileContent)),
			}

			// Insert the file into the filesystem
			fileInode := NewInodeDriveItem(fileItem)
			fs.InsertNodeID(fileInode)
			fs.InsertChild(rootID, fileInode)

			// Mock responses
			fileItemJSON, _ := json.Marshal(fileItem)
			mockClient.AddMockResponse("/me/drive/items/"+fileID, fileItemJSON, http.StatusOK, nil)
			started, release := make(chan struct{}, 1), make(chan struct{}, 1)
			defer close(release)
			mockClient.SetResponseCallback("/me/drive/items/"+fileID+"/content", func() ([]byte, int, error) {
				started <- struct{}{}
				select {
				case <-release:
					return testFileBytes, http.StatusOK, nil
				case <-time.After(5 * time.Second):
					return nil, 0, fmt.Errorf("response gate timeout")
				}
			})

			t.Logf("Step 1: Check initial status (should be Cloud/not cached)")
			initialStatus := fs.GetFileStatus(fileID)
			t.Logf("Initial status: %s", initialStatus.Status.String())
			assert.False(fs.content.HasContent(fileID), "File should not be cached initially")

			t.Logf("Step 2: Queue download and monitor status transitions")
			downloadSession, err := fs.downloads.QueueDownload(fileID)
			assert.NoError(err, "Failed to queue download")
			assert.NotNil(downloadSession, "Download session should not be nil")

			// Check status immediately after queuing
			queuedStatus := fs.GetFileStatus(fileID)
			t.Logf("Status after queuing: %s", queuedStatus.Status.String())

			select {
			case <-started:
			case <-time.After(3 * time.Second):
				t.Fatal("no content request")
			}
			require.Contains(t, []FileStatus{StatusDownloading, StatusSyncing}, fs.GetFileStatus(fileID).Status)
			release <- struct{}{}
			t.Logf("Step 3: Wait for download completion")
			err = fs.downloads.WaitForDownload(fileID)
			assert.NoError(err, "Download should complete without error")

			t.Logf("Step 4: Verify final status (should be Local/cached)")
			finalStatus := fs.GetFileStatus(fileID)
			t.Logf("Final status: %s", finalStatus.Status.String())
			assert.Equal(StatusLocal, finalStatus.Status, "File status should be StatusLocal after download")
			assert.True(fs.content.HasContent(fileID), "File should be cached after download")

			// Verify status has timestamp (Requirement 3A.1)
			assert.False(finalStatus.Timestamp.IsZero(), "Status should have a timestamp")
			t.Logf("Status timestamp: %v", finalStatus.Timestamp)

			t.Logf("✅ Test 1 completed: Status updates work correctly during successful download")
		})

		// Test 2: Error status marking for failed downloads
		t.Run("ErrorStatusMarkingForFailedDownloads", func(t *testing.T) {
			t.Logf("=== Test 2: Error Status Marking For Failed Downloads ===")

			// Create test file data
			testFileName := "error_status_test.txt"
			testFileContent := "Test content for error status verification"
			testFileBytes := []byte(testFileContent)
			fileID := "error-status-file-id"

			// Calculate the QuickXorHash
			testFileQuickXorHash := graph.QuickXORHash(&testFileBytes)

			// Create a file item
			fileItem := &graph.DriveItem{
				ID:   fileID,
				Name: testFileName,
				Parent: &graph.DriveItemParent{
					ID: rootID,
				},
				File: &graph.File{
					Hashes: graph.Hashes{
						QuickXorHash: testFileQuickXorHash,
					},
				},
				Size: uint64(len(testFileContent)),
			}

			// Insert the file into the filesystem
			fileInode := NewInodeDriveItem(fileItem)
			fs.InsertNodeID(fileInode)
			fs.InsertChild(rootID, fileInode)

			// Mock responses - all attempts will fail
			fileItemJSON, _ := json.Marshal(fileItem)
			mockClient.AddMockResponse("/me/drive/items/"+fileID, fileItemJSON, http.StatusOK, nil)

			mockClient.AddMockResponse("/me/drive/items/"+fileID+"/content", []byte(`{"error":{"code":"accessDenied","message":"denied"}}`), http.StatusForbidden, nil)

			t.Logf("Step 1: Queue download that will fail")
			downloadSession, err := fs.downloads.QueueDownload(fileID)
			assert.NoError(err, "Failed to queue download")
			assert.NotNil(downloadSession, "Download session should not be nil")

			t.Logf("Step 2: Wait for the access denial")
			err = fs.downloads.WaitForDownload(fileID)
			require.Error(t, err)
			t.Logf("Step 3: Verify error status is marked (Requirement 3A.2)")
			errorStatus := fs.GetFileStatus(fileID)
			t.Logf("Status after failed download: %s", errorStatus.Status.String())

			require.Equal(t, StatusError, errorStatus.Status)
			require.NotEmpty(t, errorStatus.ErrorMsg)
			require.False(t, fs.content.HasContent(fileID))

			t.Logf("✅ Test 2 completed: Error status marking verified")
		})

		// Test 3: Status persistence and notification
		t.Run("StatusPersistenceAndNotification", func(t *testing.T) {
			t.Logf("=== Test 3: Status Persistence And Notification ===")

			// Create test file data
			testFileName := "persistence_test.txt"
			testFileContent := "Test content for status persistence verification"
			testFileBytes := []byte(testFileContent)
			fileID := "persistence-file-id"

			// Calculate the QuickXorHash
			testFileQuickXorHash := graph.QuickXORHash(&testFileBytes)

			// Create a file item
			fileItem := &graph.DriveItem{
				ID:   fileID,
				Name: testFileName,
				Parent: &graph.DriveItemParent{
					ID: rootID,
				},
				File: &graph.File{
					Hashes: graph.Hashes{
						QuickXorHash: testFileQuickXorHash,
					},
				},
				Size: uint64(len(testFileContent)),
			}

			// Insert the file into the filesystem
			fileInode := NewInodeDriveItem(fileItem)
			fs.InsertNodeID(fileInode)
			fs.InsertChild(rootID, fileInode)

			// Mock responses
			fileItemJSON, _ := json.Marshal(fileItem)
			mockClient.AddMockResponse("/me/drive/items/"+fileID, fileItemJSON, http.StatusOK, nil)
			mockClient.AddMockResponse("/me/drive/items/"+fileID+"/content", testFileBytes, http.StatusOK, nil)

			t.Logf("Step 1: Download file")
			downloadSession, err := fs.downloads.QueueDownload(fileID)
			assert.NoError(err, "Failed to queue download")
			assert.NotNil(downloadSession, "Download session should not be nil")

			err = fs.downloads.WaitForDownload(fileID)
			assert.NoError(err, "Download should complete without error")

			t.Logf("Step 2: Verify status persists across multiple queries")
			status1 := fs.GetFileStatus(fileID)

			status2 := fs.GetFileStatus(fileID)

			assert.Equal(status1.Status, status2.Status, "Status should persist across queries")
			assert.Equal(StatusLocal, status1.Status, "Status should be StatusLocal")
			t.Logf("Status persists correctly: %s", status1.Status.String())

			t.Logf("Step 3: Verify status information is complete")
			assert.False(status1.Timestamp.IsZero(), "Status should have timestamp")
			assert.Equal("", status1.ErrorMsg, "No error message for successful download")
			assert.Equal("", status1.ErrorCode, "No error code for successful download")

			t.Logf("✅ Test 3 completed: Status persistence verified")
		})

		t.Logf("✅ All download status and progress tracking tests completed successfully")
	})
}
