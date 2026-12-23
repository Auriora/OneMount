// Package fs provides the filesystem implementation for onemount.
package fs

// The download_manager.go file implements a background download manager for OneDrive files.
// This helps decouple the local file system logic from the OneDrive sync logic by running
// file downloads in separate worker threads. This improves performance by handling the
// OneDrive cloud file sync in the background, except when waiting for a file or folder to download.
//
// ETag-Based Cache Validation:
// This download manager does NOT use HTTP if-none-match headers for conditional GET requests.
// Microsoft Graph API's pre-authenticated download URLs (from @microsoft.graph.downloadUrl)
// point directly to Azure Blob Storage and do not support conditional GET with ETags.
//
// Instead, ETag-based cache validation occurs via the delta sync process:
// 1. Delta sync fetches metadata changes including updated ETags
// 2. When an ETag changes, the content cache entry is invalidated
// 3. Next file access triggers a full re-download via this download manager
// 4. QuickXORHash checksum verification ensures content integrity
//
// This approach is more efficient than per-file conditional GET because delta sync
// proactively detects changes in batch, reducing API calls and network overhead.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/auriora/onemount/internal/logging"

	"github.com/auriora/onemount/internal/errors"
	"github.com/auriora/onemount/internal/graph"
	"github.com/auriora/onemount/internal/metadata"
	"github.com/auriora/onemount/internal/retry"
	bolt "go.etcd.io/bbolt"
)

const (
	// downloadQueued indicates the download is queued but not started
	downloadQueued DownloadState = iota
	// downloadStarted indicates the download is in progress
	downloadStarted
	// downloadCompleted indicates the download completed successfully
	downloadCompleted
	// downloadErrored indicates the download failed
	downloadErrored
)

const (
	// Default chunk size for downloads (1MB)
	downloadChunkSize uint64 = 1024 * 1024

	// Poll interval when waiting for download completion.
	downloadWaitPollInterval = 100 * time.Millisecond
)

var bucketDownloads = []byte("downloads")

// DownloadSession represents a file download session with recovery capabilities
type DownloadSession struct {
	Foreground bool
	ID         string
	Path       string
	State      DownloadState
	Error      error
	StartTime  time.Time
	EndTime    time.Time

	// Recovery and progress tracking fields
	Size                uint64    `json:"size"`
	BytesDownloaded     uint64    `json:"bytesDownloaded"`
	LastSuccessfulChunk int       `json:"lastSuccessfulChunk"`
	TotalChunks         int       `json:"totalChunks"`
	ChunkSize           uint64    `json:"chunkSize"`
	LastProgressTime    time.Time `json:"lastProgressTime"`
	RecoveryAttempts    int       `json:"recoveryAttempts"`
	CanResume           bool      `json:"canResume"`
	DownloadURL         string    `json:"downloadUrl"`
	ETag                string    `json:"eTag"`

	mutex sync.RWMutex
}

// updateProgress updates the download progress
func (ds *DownloadSession) updateProgress(chunkIndex int, bytesDownloaded uint64) {
	ds.mutex.Lock()
	defer ds.mutex.Unlock()
	ds.LastSuccessfulChunk = chunkIndex
	ds.BytesDownloaded = bytesDownloaded
	ds.LastProgressTime = time.Now()
}

// canResumeDownload checks if the download can be resumed from the last checkpoint
func (ds *DownloadSession) canResumeDownload() bool {
	ds.mutex.RLock()
	defer ds.mutex.RUnlock()
	return ds.CanResume && ds.LastSuccessfulChunk >= 0 && ds.TotalChunks > 0
}

// getResumeOffset returns the byte offset from which to resume the download
func (ds *DownloadSession) getResumeOffset() uint64 {
	ds.mutex.RLock()
	defer ds.mutex.RUnlock()
	if ds.LastSuccessfulChunk < 0 {
		return 0
	}
	return uint64(ds.LastSuccessfulChunk+1) * ds.ChunkSize
}

// markAsResumable marks the session as resumable and calculates total chunks
func (ds *DownloadSession) markAsResumable(size uint64, chunkSize uint64) {
	ds.mutex.Lock()
	defer ds.mutex.Unlock()
	ds.CanResume = true
	ds.Size = size
	ds.ChunkSize = chunkSize
	ds.TotalChunks = int(math.Ceil(float64(size) / float64(chunkSize)))
	ds.LastSuccessfulChunk = -1 // No chunks downloaded yet
}

// DownloadManager handles background file downloads
type DownloadManager struct {
	ctx        context.Context
	cancel     context.CancelFunc
	admission  sync.Mutex
	stopOnce   sync.Once
	fs         *Filesystem
	auth       *graph.Auth
	sessions   map[string]*DownloadSession
	queue      chan string
	foreground chan string
	mutex      sync.RWMutex
	workerWg   sync.WaitGroup
	numWorkers int
	stopChan   chan struct{}
	db         *bolt.DB
	completed  sync.Map // tracks IDs whose sessions finished and were cleaned up
	// retry configuration (overridable for tests via env)
	retryConfig     retry.Config
	copyRetryConfig retry.Config
}

// DownloadStats provides a snapshot of hydration/downloading activity for telemetry.
type DownloadStats struct {
	QueueDepth int
	Active     int
}

// NewDownloadManager creates a new download manager
func NewDownloadManager(fs *Filesystem, auth *graph.Auth, numWorkers int, queueSize int, db *bolt.DB) *DownloadManager {
	parent := context.Background()
	if fs != nil && fs.ctx != nil {
		parent = fs.ctx
	}
	ctx, cancel := context.WithCancel(parent)
	dm := &DownloadManager{ctx: ctx, cancel: cancel,
		fs:              fs,
		auth:            auth,
		sessions:        make(map[string]*DownloadSession),
		queue:           make(chan string, queueSize), // Background download requests
		foreground:      make(chan string, queueSize), // Foreground download requests
		numWorkers:      numWorkers,
		stopChan:        make(chan struct{}),
		db:              db,
		retryConfig:     tunedRetryConfig(),
		copyRetryConfig: tunedRetryConfig(),
	}

	// Restore any incomplete download sessions from disk
	dm.restoreDownloadSessions()

	// Start worker goroutines
	dm.startWorkers()

	return dm
}

// tunedRetryConfig returns a retry config, using shorter delays when ONEMOUNT_TEST_FAST_RETRY is set.
func tunedRetryConfig() retry.Config {
	cfg := retry.DefaultConfig()
	if os.Getenv("ONEMOUNT_TEST_FAST_RETRY") != "" {
		cfg.MaxRetries = 1
		cfg.InitialDelay = 10 * time.Millisecond
		cfg.MaxDelay = 50 * time.Millisecond
		cfg.Multiplier = 1.5
		cfg.Jitter = 0.1
	}
	return cfg
}

// Snapshot returns a lightweight view of the download manager's workload.
func (dm *DownloadManager) Snapshot() DownloadStats {
	stats := DownloadStats{}
	if dm == nil {
		return stats
	}
	dm.mutex.RLock()
	defer dm.mutex.RUnlock()
	if dm.queue != nil {
		stats.QueueDepth = len(dm.queue)
	}
	if dm.foreground != nil {
		stats.QueueDepth += len(dm.foreground)
	}
	for _, session := range dm.sessions {
		session.mutex.RLock()
		state := session.State
		session.mutex.RUnlock()
		if state == downloadStarted {
			stats.Active++
		}
	}
	return stats
}

// restoreDownloadSessions restores incomplete download sessions from the database
func (dm *DownloadManager) restoreDownloadSessions() {
	if dm.db == nil {
		return
	}

	var requeued int
	dm.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketDownloads)
		if b == nil {
			return nil
		}
		return b.ForEach(func(key []byte, val []byte) error {
			session := &DownloadSession{}
			err := json.Unmarshal(val, session)
			if err != nil {
				logging.Error().Err(err).Msg("Failed to restore download session from disk")
				return err
			}

			// Reset state to queued for recovery
			session.State = downloadQueued
			session.RecoveryAttempts++

			dm.mutex.Lock()
			dm.sessions[session.ID] = session
			dm.mutex.Unlock()

			// Re-enqueue for processing
			select {
			case dm.queue <- session.ID:
				requeued++
			default:
				// Keep the checkpoint on disk for an explicit retry. Workers
				// start after this read transaction, so no queue space can free up here.
				delete(dm.sessions, session.ID)
				logging.Warn().Msg("Download queue full, deferring remaining checkpoints")
				return errors.NewResourceBusyError("recovery queue full", nil)
			}

			logging.Info().
				Str("id", session.ID).
				Str("path", session.Path).
				Int("recoveryAttempts", session.RecoveryAttempts).
				Msg("Restored download session for recovery")

			return nil
		})
	})
	if requeued > 0 {
		logging.Info().Int("requeued", requeued).Msg("Re-enqueued restored download sessions")
	}
}

// startWorkers starts the download worker goroutines
func (dm *DownloadManager) startWorkers() {
	for i := 0; i < dm.numWorkers; i++ {
		dm.workerWg.Add(1)
		go dm.worker()
	}
}

// worker processes download requests from the queue
func (dm *DownloadManager) worker() {
	defer dm.workerWg.Done()

	for dm.ctx.Err() == nil {
		select {
		case id := <-dm.foreground:
			dm.processDownload(id)
			continue
		case <-dm.stopChan:
			return
		default:
		}

		select {
		case id := <-dm.foreground:
			dm.processDownload(id)
		case id := <-dm.queue:
			dm.processDownload(id)
		case <-dm.stopChan:
			return
		}
	}
}

// processDownload handles the actual download of a file
func (dm *DownloadManager) processDownload(id string) {
	// Get the session
	dm.mutex.RLock()
	session, exists := dm.sessions[id]
	dm.mutex.RUnlock()

	if !exists {
		logging.LogError(errors.New("download session not found"), "Failed to process download",
			logging.FieldOperation, "processDownload",
			logging.FieldID, id)
		return
	}

	// Update session state
	session.mutex.Lock()
	if session.State != downloadQueued {
		session.mutex.Unlock()
		return
	}
	session.State = downloadStarted
	session.StartTime = time.Now()
	session.mutex.Unlock()

	// Get the inode
	inode := dm.fs.GetID(id)
	if inode == nil {
		err := errors.NewNotFoundError("inode not found", nil)
		dm.setSessionError(session, err)
		return
	}

	ctx := dm.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	release, err := dm.fs.pressure.acquire(ctx, 256<<10, session.Foreground)
	if err != nil {
		dm.setSessionError(session, err)
		return
	}
	defer release()
	expected := inode.Size()
	if expected >= 1<<63 {
		dm.setSessionError(session, fmt.Errorf("invalid download size"))
		return
	}
	disk, err := dm.fs.reserveDisk(expected * 2)
	if err != nil {
		dm.setSessionError(session, err)
		return
	}
	defer disk()
	// Update file status
	dm.fs.SetFileStatus(id, FileStatusInfo{
		Status:    StatusDownloading,
		Timestamp: time.Now(),
	})

	// Create a temporary file for download
	tempID := "temp-" + id
	temp, err := dm.fs.content.Open(tempID)
	if err != nil {
		dm.setSessionError(session, err)
		return
	}
	defer func() {
		if err := dm.fs.content.Delete(tempID); err != nil {
			logging.LogError(err, "Failed to delete temporary file",
				logging.FieldOperation, "processDownload.cleanup",
				"tempID", tempID)
		}
	}()

	// Create a retry config for the download operation
	retryConfig := dm.retryConfig

	// Download the file content with retry
	var size uint64
	var actualHash string
	var retryAfter time.Time
	err = retry.Do(ctx, func() error {
		if delay := time.Until(retryAfter); delay > 0 {
			timer := time.NewTimer(delay)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-timer.C:
			}
		}

		// Reset the file position before each attempt
		if _, err := temp.Seek(0, 0); err != nil {
			return errors.Wrap(err, "failed to reset file position")
		}

		// Truncate the file before each attempt
		if err := temp.Truncate(0); err != nil {
			return errors.Wrap(err, "failed to truncate temporary file")
		}

		// Download the file content
		var downloadErr error
		size, downloadErr = graph.StreamItem(ctx, id, dm.auth, temp, expected)
		if downloadErr != nil {
			// Streaming does not replay a partially consumed response. Let
			// this loop truncate the staging file and issue a fresh request.
			var response *graph.SaveError
			if errors.As(downloadErr, &response) {
				retryAfter = time.Now().Add(response.Delay)
				if response.Status == 429 {
					return errors.NewResourceBusyError("download throttled", downloadErr)
				}
				if response.Status >= 500 && response.Status < 600 {
					return errors.NewOperationError("download server failure", downloadErr)
				}
			}
			return errors.Wrap(downloadErr, "failed to download file content")
		}

		// Compute checksum and verify when an expected hash is present.
		actualHash = graph.QuickXORHashStream(temp)
		inode.mu.RLock()
		expectedHash := ""
		if inode.DriveItem.File != nil {
			expectedHash = inode.DriveItem.File.Hashes.QuickXorHash
		}
		inode.mu.RUnlock()

		if expectedHash != "" && !strings.EqualFold(expectedHash, actualHash) {
			return errors.NewValidationError("checksum verification failed", nil)
		}

		return nil
	}, retryConfig)

	if err != nil {
		dm.setSessionError(session, err)
		return
	}

	// Recheck after network I/O. A write may have arrived while fetching.
	dm.fs.saveMu.Lock()
	defer dm.fs.saveMu.Unlock()
	if dm.fs.protectedSave(id) {
		session.mutex.Lock()
		session.State = downloadCompleted
		session.EndTime = time.Now()
		session.mutex.Unlock()
		return
	}
	// Get file content
	// Access content field directly
	fd, err := dm.fs.content.Open(id)
	if err != nil {
		dm.setSessionError(session, err)
		return
	}

	// Reset file positions
	if _, err := temp.Seek(0, 0); err != nil {
		dm.setSessionError(session, err)
		return
	}

	if _, err := fd.Seek(0, 0); err != nil {
		dm.setSessionError(session, err)
		return
	}

	if err := fd.Truncate(0); err != nil {
		dm.setSessionError(session, err)
		return
	}

	// Copy content from temp file to destination with retry
	err = retry.Do(ctx, func() error {
		// Reset file positions before each attempt
		if _, err := temp.Seek(0, 0); err != nil {
			return errors.Wrap(err, "failed to reset temp file position")
		}

		if _, err := fd.Seek(0, 0); err != nil {
			return errors.Wrap(err, "failed to reset destination file position")
		}

		if err := fd.Truncate(0); err != nil {
			return errors.Wrap(err, "failed to truncate destination file")
		}

		// Copy content
		_, copyErr := copyBuffer(fd, temp)
		if copyErr != nil {
			return errors.Wrap(copyErr, "failed to copy file content")
		}

		// Ensure data is flushed to disk
		if syncErr := fd.Sync(); syncErr != nil {
			return errors.Wrap(syncErr, "failed to sync file to disk")
		}

		return nil
	}, retryConfig)

	if err != nil {
		dm.setSessionError(session, err)
		return
	}

	// Update inode size
	inode.mu.Lock()
	inode.DriveItem.Size = size
	if inode.DriveItem.File == nil {
		inode.DriveItem.File = &graph.File{}
	}
	inode.DriveItem.File.Hashes.QuickXorHash = actualHash
	inode.mu.Unlock()

	dm.fs.markHydratedState(id)
	dm.fs.transitionToState(id, metadata.ItemStateHydrated,
		metadata.WithHydrationEvent(),
		metadata.WithWorker("download:"+id),
		metadata.WithContentHash(actualHash),
		metadata.WithSize(size),
		metadata.ClearPendingRemote())

	// Update file status
	dm.fs.SetFileStatus(id, FileStatusInfo{
		Status:    StatusLocal,
		Timestamp: time.Now(),
	})

	// Update session state and progress tracking
	session.mutex.Lock()
	session.State = downloadCompleted
	session.EndTime = time.Now()
	// Update progress tracking to reflect completed download
	if session.Size == 0 {
		session.Size = size
	}
	session.BytesDownloaded = size
	if session.CanResume && session.TotalChunks > 0 {
		session.LastSuccessfulChunk = session.TotalChunks - 1 // All chunks completed
	}
	session.mutex.Unlock()

	logging.Info().
		Str("id", id).
		Str("path", session.Path).
		Msg("File download completed")

	// Note: Session cleanup is deferred to allow status checking after completion
	// The session will be cleaned up when a new download is queued or during shutdown
}

// setSessionError updates a session with an error and records it in metadata state.
func (dm *DownloadManager) setSessionError(session *DownloadSession, err error) {
	session.mutex.Lock()
	session.State = downloadErrored
	session.Error = err
	session.EndTime = time.Now()
	session.RecoveryAttempts++
	session.mutex.Unlock()

	// Update file status
	dm.fs.MarkFileError(session.ID, err)

	dm.fs.transitionItemState(session.ID, metadata.ItemStateError,
		metadata.WithHydrationEvent(),
		metadata.WithWorker("download:"+session.ID),
		metadata.WithTransitionError(err, false))

	// Persist updated session state for potential recovery
	if dm.db != nil && session.RecoveryAttempts <= 3 {
		contents, _ := json.Marshal(session)
		dm.db.Batch(func(tx *bolt.Tx) error {
			b, _ := tx.CreateBucketIfNotExists(bucketDownloads)
			return b.Put([]byte(session.ID), contents)
		})
	}

	logging.LogError(err, "File download failed",
		logging.FieldOperation, "setSessionError",
		logging.FieldID, session.ID,
		logging.FieldPath, session.Path,
		"recoveryAttempts", session.RecoveryAttempts)
}

// finishDownloadSession removes a completed download session from memory and database
func (dm *DownloadManager) finishDownloadSession(id string) {
	dm.mutex.Lock()
	defer dm.mutex.Unlock()

	// Remove from memory
	delete(dm.sessions, id)
	// Mark as completed so late waiters can still observe success
	dm.completed.Store(id, struct{}{})

	// Remove from database
	if dm.db != nil {
		dm.db.Batch(func(tx *bolt.Tx) error {
			if b := tx.Bucket(bucketDownloads); b != nil {
				b.Delete([]byte(id))
			}
			return nil
		})
	}
}

// DownloadPriority indicates how urgently a download should be processed.
type DownloadPriority int

const (
	// DownloadPriorityBackground is used for background hydration.
	DownloadPriorityBackground DownloadPriority = iota
	// DownloadPriorityForeground is used for user-initiated file opens.
	DownloadPriorityForeground
)

// QueueDownload adds a file to the background download queue.
func (dm *DownloadManager) QueueDownload(id string) (*DownloadSession, error) {
	return dm.QueueDownloadWithPriority(id, DownloadPriorityBackground)
}

// QueueDownloadWithPriority adds a file to the download queue with priority.
func (dm *DownloadManager) QueueDownloadWithPriority(id string, priority DownloadPriority) (*DownloadSession, error) {
	if dm.fs.protectedSave(id) {
		return nil, errors.New("local edits prevent hydration")
	}
	// Serialize checkpoint creation with admission so a rejected caller
	// cannot remove or replace another caller's checkpoint.
	dm.admission.Lock()
	defer dm.admission.Unlock()
	if dm.ctx != nil && dm.ctx.Err() != nil {
		return nil, context.Canceled
	}
	// Check if the file is already being downloaded
	dm.mutex.RLock()
	session, exists := dm.sessions[id]
	dm.mutex.RUnlock()

	if exists {
		// Return the existing session
		return session, nil
	}

	// Get the inode to get the path
	inode := dm.fs.GetID(id)
	if inode == nil {
		return nil, errors.NewNotFoundError("inode not found", nil)
	}

	dm.fs.persistMetadataEntry(id, inode)
	dm.fs.transitionItemState(id, metadata.ItemStateHydrating,
		metadata.WithHydrationEvent(),
		metadata.WithWorker("download-queue:"+id))

	path := inode.Path()
	// Clear any stale completion marker from prior downloads of the same item
	dm.completed.Delete(id)

	// Create a new session with recovery capabilities
	session = &DownloadSession{Foreground: priority == DownloadPriorityForeground,
		ID:                  id,
		Path:                path,
		State:               downloadQueued,
		LastSuccessfulChunk: -1,
		BytesDownloaded:     0,
		RecoveryAttempts:    0,
		CanResume:           false,
	}

	// Initialize session for large files that support resumable downloads
	if size := inode.Size(); size > downloadChunkSize {
		session.markAsResumable(size, downloadChunkSize)
	}

	target := dm.queue
	if session.Foreground {
		target = dm.foreground
	}
	if len(target) == cap(target) {
		dm.fs.transitionItemState(id, metadata.ItemStateGhost)
		return nil, errors.NewResourceBusyError("download queue is full", nil)
	}
	if dm.db != nil {
		contents, err := json.Marshal(session)
		if err != nil {
			return nil, err
		}
		if err = dm.db.Update(func(tx *bolt.Tx) error {
			b, err := tx.CreateBucketIfNotExists(bucketDownloads)
			if err != nil {
				return err
			}
			return b.Put([]byte(id), contents)
		}); err != nil {
			dm.fs.transitionItemState(id, metadata.ItemStateGhost)
			return nil, err
		}
	}
	dm.mutex.Lock()
	dm.sessions[id] = session
	dm.mutex.Unlock()
	target <- id // admission is the only sender after startup

	return session, nil
}

// GetDownloadStatus returns the status of a download
func (dm *DownloadManager) GetDownloadStatus(id string) (DownloadState, error) {
	dm.mutex.RLock()
	session, exists := dm.sessions[id]
	dm.mutex.RUnlock()

	if !exists {
		return 0, errors.NewNotFoundError("download session not found", nil)
	}

	session.mutex.RLock()
	state := session.State
	session.mutex.RUnlock()

	// Clean up completed sessions after returning their status
	if state == downloadCompleted {
		// Use a goroutine to avoid blocking the caller
		go dm.finishDownloadSession(id)
	}

	return state, nil
}

// WaitForDownload waits for a download to complete
func (dm *DownloadManager) WaitForDownload(id string) error {
	return dm.waitForDownload(id, 0)
}

// WaitForDownloadWithTimeout waits for a download to complete or times out.
func (dm *DownloadManager) WaitForDownloadWithTimeout(id string, timeout time.Duration) error {
	if timeout <= 0 {
		return dm.waitForDownload(id, 0)
	}
	return dm.waitForDownload(id, timeout)
}

func (dm *DownloadManager) waitForDownload(id string, timeout time.Duration) error {
	var deadline time.Time
	if timeout > 0 {
		deadline = time.Now().Add(timeout)
	}

	for {
		if !deadline.IsZero() && time.Now().After(deadline) {
			return errors.NewTimeoutError("download timed out", nil)
		}

		dm.mutex.RLock()
		session, exists := dm.sessions[id]
		dm.mutex.RUnlock()

		if !exists {
			if _, completed := dm.completed.Load(id); completed {
				dm.completed.Delete(id)
				return nil
			}
			return errors.NewNotFoundError("download session not found", nil)
		}

		session.mutex.RLock()
		state := session.State
		err := session.Error
		session.mutex.RUnlock()

		switch state {
		case downloadCompleted:
			return nil
		case downloadErrored:
			return err
		default:
			// Queued sessions can outlive their workers on disk. A caller
			// waiting on this mount must still return during shutdown.
			select {
			case <-dm.stopChan:
				return context.Canceled
			case <-time.After(downloadWaitPollInterval):
			}
		}
	}
}

// Stop stops the download manager and waits for all workers to finish
func (dm *DownloadManager) Stop() {
	logging.Info().Msg("Stopping download manager...")
	dm.stopOnce.Do(func() {
		if dm.cancel != nil {
			dm.cancel()
		}
		close(dm.stopChan)
	})

	// Get timeout from filesystem configuration
	timeout := 5 * time.Second // Default fallback
	if dm.fs != nil && dm.fs.timeoutConfig != nil {
		timeout = dm.fs.timeoutConfig.DownloadWorkerShutdown
	}

	if dm.fs != nil && dm.fs.pressure != nil && dm.fs.pressure.Shutdown > 0 {
		timeout = dm.fs.pressure.Shutdown
	}
	// Wait for all workers to finish with a timeout
	done := make(chan struct{})
	go func() {
		dm.workerWg.Wait()
		close(done)
	}()

	// Wait for workers to finish or timeout
	select {
	case <-done:
		logging.Info().Msg("Download manager stopped successfully")
	case <-time.After(timeout):
		if dm.fs != nil {
			dm.fs.reportStall("download-manager")
		}
		logging.Warn().
			Dur("timeout", timeout).
			Msg("Timed out waiting for download manager to stop")
	}
}

// GetID returns the ID of the item being downloaded
func (ds *DownloadSession) GetID() string {
	ds.mutex.RLock()
	defer ds.mutex.RUnlock()
	return ds.ID
}

// GetPath returns the path of the item being downloaded
func (ds *DownloadSession) GetPath() string {
	ds.mutex.RLock()
	defer ds.mutex.RUnlock()
	return ds.Path
}

// GetState returns the current state of the download
func (ds *DownloadSession) GetState() DownloadState {
	ds.mutex.RLock()
	defer ds.mutex.RUnlock()
	return ds.State
}

// GetError returns any error that occurred during download
func (ds *DownloadSession) GetError() error {
	ds.mutex.RLock()
	defer ds.mutex.RUnlock()
	return ds.Error
}

// IsComplete returns true if the download has completed successfully
func (ds *DownloadSession) IsComplete() bool {
	ds.mutex.RLock()
	defer ds.mutex.RUnlock()
	return ds.State == downloadCompleted
}

// copyBuffer copies from src to dst using a buffer
func copyBuffer(dst, src *os.File) (int64, error) {
	buf := make([]byte, 32*1024)
	var written int64

	for {
		nr, err := src.Read(buf)
		if nr > 0 {
			nw, err := dst.Write(buf[0:nr])
			if nw < 0 || nr < nw {
				nw = 0
				if err == nil {
					err = errors.NewOperationError("invalid write result", nil)
				}
			}
			written += int64(nw)
			if err != nil {
				return written, err
			}
			if nr != nw {
				return written, errors.NewOperationError("short write", nil)
			}
		}
		if err != nil {
			if err == io.EOF {
				return written, nil
			}
			return written, err
		}
	}
}
