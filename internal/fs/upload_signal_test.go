package fs

import (
	"context"
	"encoding/json"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/auriora/onemount/internal/graph"
	"github.com/auriora/onemount/internal/testutil/framework"
	"github.com/auriora/onemount/internal/testutil/helpers"
	"github.com/stretchr/testify/require"
	bolt "go.etcd.io/bbolt"
)

// TestUT_FS_Signal_01_UploadManager_GracefulShutdown tests that the upload manager
// handles signals gracefully and persists upload progress
// Note: This test does not run in parallel due to shared mock HTTP client state.
func TestIT_FS_Signal_01_UploadManager_GracefulShutdown(t *testing.T) {
	dir := t.TempDir()
	var gen uint64
	t.Run("checkpoint", func(t *testing.T) {
		f := openSaveTest(t, dir)
		f.SetOfflineMode(OfflineModeReadWrite)
		n := saveFile(t, f, "document", "notes", strings.Repeat("x", int(uploadChunkSize)+1))
		s, err := f.uploads.QueueUpload(n)
		require.NoError(t, err)
		gen = s.Generation
		attemptSave(t, f, recoveryTransport{server: &revisionServer{tag: "base"}, status: 503})
		require.Equal(t, uploadChunkSize, f.pendingSave("document").Recovery.Offset)
		f.uploads.signalChan <- syscall.SIGTERM
		select {
		case <-f.uploads.shutdownContext.Done():
		case <-time.After(3 * time.Second):
			t.Fatal("shutdown did not complete")
		}
		require.True(t, f.uploads.IsShuttingDown())
	})
	f := openSaveTest(t, dir)
	r := f.pendingSave("document")
	require.NotNil(t, r)
	require.Equal(t, gen, r.Generation)
	s := f.sessionFor(r)
	require.True(t, s.CanResume)
	require.Equal(t, uploadChunkSize, s.BytesUploaded)
}

// TestUT_FS_Signal_02_UploadSession_ContextCancellation tests that upload sessions
// handle context cancellation properly
// Note: This test does not run in parallel due to shared mock HTTP client state.
func TestIT_FS_Signal_02_UploadSession_ContextCancellation(t *testing.T) {
	// Note: t.Parallel() removed due to race conditions with mock HTTP client cleanup

	// Create a test fixture using the common setup
	fixture := helpers.SetupFSTestFixture(t, "ContextCancellationFixture", func(auth *graph.Auth, mountPoint string, cacheTTL int) (interface{}, error) {
		// Create the filesystem
		fs, err := NewFilesystem(auth, mountPoint, cacheTTL)
		if err != nil {
			return nil, err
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

		// Create a test file
		testData := []byte("test content for context cancellation")
		fileID := "test-context-cancel"
		rootID := fsFixture.RootID
		fileItem := &graph.DriveItem{
			ID:   fileID,
			Name: "context_cancel_test.txt",
			Size: uint64(len(testData)),
			File: &graph.File{},
			Parent: &graph.DriveItemParent{
				ID: rootID,
			},
		}

		// Create upload session
		fileInode := NewInodeDriveItem(fileItem)
		session, err := NewUploadSession(fileInode, &testData)
		assert.NoError(err, "Failed to create upload session")

		// Create a context that will be cancelled immediately
		ctx, cancel := context.WithCancel(context.Background())
		cancel() // Cancel immediately to ensure context cancellation is detected

		// Try to upload with cancelled context - this should fail quickly
		err = session.UploadWithContext(ctx, fs.auth, fs.uploads.db)

		// Upload should have been cancelled
		assert.Error(err, "Upload should have been cancelled")
		assert.Contains(err.Error(), "cancelled", "Error should indicate cancellation")
	})
}

// TestUT_FS_Signal_02b_UploadSession_ContextCancellation_LargeFile tests that large file upload sessions
// handle context cancellation properly
// Note: This test does not run in parallel due to shared mock HTTP client state.
func TestIT_FS_Signal_02b_UploadSession_ContextCancellation_LargeFile(t *testing.T) {
	// Note: t.Parallel() removed due to race conditions with mock HTTP client cleanup

	// Create a test fixture using the common setup
	fixture := helpers.SetupFSTestFixture(t, "ContextCancellationLargeFileFixture", func(auth *graph.Auth, mountPoint string, cacheTTL int) (interface{}, error) {
		// Create the filesystem
		fs, err := NewFilesystem(auth, mountPoint, cacheTTL)
		if err != nil {
			return nil, err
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

		// Create a large test file (>4MB to trigger large file upload path)
		testData := make([]byte, 5*1024*1024) // 5MB
		for i := range testData {
			testData[i] = byte(i % 256)
		}
		fileID := "test-context-cancel-large"
		rootID := fsFixture.RootID
		fileItem := &graph.DriveItem{
			ID:   fileID,
			Name: "context_cancel_large_test.txt",
			Size: uint64(len(testData)),
			File: &graph.File{},
			Parent: &graph.DriveItemParent{
				ID: rootID,
			},
		}

		// Create upload session
		fileInode := NewInodeDriveItem(fileItem)
		session, err := NewUploadSession(fileInode, &testData)
		assert.NoError(err, "Failed to create upload session")

		// Create a context that will be cancelled immediately
		ctx, cancel := context.WithCancel(context.Background())
		cancel() // Cancel immediately to ensure context cancellation is detected

		// Try to upload with cancelled context - this should fail quickly
		err = session.UploadWithContext(ctx, fs.auth, fs.uploads.db)

		// Upload should have been cancelled
		assert.Error(err, "Upload should have been cancelled")
		assert.Contains(err.Error(), "cancelled", "Error should indicate cancellation")
	})
}

// TestUT_FS_Signal_03_UploadSession_ProgressPersistence tests that upload progress
// is persisted correctly during interruptions
// Note: This test does not run in parallel due to shared mock HTTP client state.
func TestIT_FS_Signal_03_UploadSession_ProgressPersistence(t *testing.T) {
	// Note: t.Parallel() removed due to race conditions with mock HTTP client cleanup

	// Create a test fixture using the common setup
	fixture := helpers.SetupFSTestFixture(t, "ProgressPersistenceFixture", func(auth *graph.Auth, mountPoint string, cacheTTL int) (interface{}, error) {
		// Create the filesystem
		fs, err := NewFilesystem(auth, mountPoint, cacheTTL)
		if err != nil {
			return nil, err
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

		// Create a test file
		testData := []byte("test content for progress persistence")
		fileID := "test-progress-persist"
		rootID := fsFixture.RootID
		fileItem := &graph.DriveItem{
			ID:   fileID,
			Name: "progress_persist_test.txt",
			Size: uint64(len(testData)),
			File: &graph.File{},
			Parent: &graph.DriveItemParent{
				ID: rootID,
			},
		}

		// Configure mock client to handle upload requests
		mockClient := fsFixture.MockClient
		uploadPath := "/me/drive/items/" + fileID + "/content"
		mockClient.AddMockResponse(uploadPath, []byte(`{"id":"`+fileID+`","name":"progress_persist_test.txt"}`), 200, nil)

		// Create upload session
		fileInode := NewInodeDriveItem(fileItem)
		session, err := NewUploadSession(fileInode, &testData)
		assert.NoError(err, "Failed to create upload session")

		// Mark as resumable first, then simulate progress
		// Note: markAsResumable() resets LastSuccessfulChunk to -1, so it must be called before updateProgress()
		session.markAsResumable()
		session.updateProgress(2, 1024)

		// Test persistence
		err = session.persistProgress(fs.uploads.db)
		assert.NoError(err, "Failed to persist progress")

		// Verify persistence by reading from database
		var persistedData []byte
		err = fs.uploads.db.View(func(tx *bolt.Tx) error {
			b := tx.Bucket([]byte("uploads"))
			if b != nil {
				persistedData = b.Get([]byte(fileID))
			}
			return nil
		})
		assert.NoError(err, "Failed to read persisted data")
		assert.NotNil(persistedData, "Persisted data should not be nil")

		// Verify that the persisted session contains the progress
		var restoredSession UploadSession
		err = json.Unmarshal(persistedData, &restoredSession)
		assert.NoError(err, "Failed to unmarshal persisted session")
		assert.Equal(2, restoredSession.LastSuccessfulChunk, "Last successful chunk should be persisted")
		assert.Equal(uint64(1024), restoredSession.BytesUploaded, "Bytes uploaded should be persisted")
		assert.True(restoredSession.CanResume, "Session should be marked as resumable")
	})
}
