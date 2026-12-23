# Error Recovery for Uploads and Downloads

A successful filesystem flush can precede remote completion. Transfer checkpoints support retries, but a failed upload can stop being tracked. Keep local edits until an independent cloud download confirms the expected contents.

## Overview

The [upload manager](../../../internal/fs/upload_manager.go#L359) schedules sessions. The [upload session](../../../internal/fs/upload_session.go#L479) selects the transfer protocol and handles retries for individual chunks. See [user recovery steps](../user/troubleshooting-guide.md#emergency-recovery).

## Upload Recovery

### Features

- Below 4 MiB the session uses a single upload. At 4 MiB and above it uses an upload session with chunks up to 10 MiB.
- The [queue](../../../internal/fs/upload_manager.go#L632) uses a separate 100 MiB threshold for selecting disk streaming versus in-memory content.
- For a failed session the manager increments its retry counter. A resumable checkpoint takes precedence while the counter is at most three. Otherwise the manager marks a permanent error at two or more and removes the session from tracking. A smaller counter permits a restart.
- [Chunk retries](../../../internal/fs/upload_session.go#L654) allow up to five retries on transport errors or server errors. That limit does not apply to the entire session.

### Implementation Details

#### UploadSession Structure

The `UploadSession` struct has been enhanced with recovery fields:

```go
type UploadSession struct {
    // ... existing fields ...
    
    // Recovery and progress tracking fields
    LastSuccessfulChunk int       `json:"lastSuccessfulChunk"`
    TotalChunks         int       `json:"totalChunks"`
    BytesUploaded       uint64    `json:"bytesUploaded"`
    LastProgressTime    time.Time `json:"lastProgressTime"`
    RecoveryAttempts    int       `json:"recoveryAttempts"`
    CanResume           bool      `json:"canResume"`
}
```

#### Recovery Process

1. **Checkpoint Creation**: After each successful chunk upload, progress is updated and persisted
2. **Failure Detection**: Network errors, server errors, and timeouts trigger recovery logic
3. **Resume Attempt**: If possible, upload resumes from the next chunk after the last successful one
4. **Fallback**: If resume fails, the upload restarts from the beginning
5. **Persistence** — Offline admission attempts a database write but [ignores its result](../../../internal/fs/upload_manager.go#L695). Verify recovery after process termination separately.

### Usage Example

```go
// Upload a large file with automatic recovery
session, err := uploadManager.QueueUploadWithPriority(inode, PriorityHigh)
if err != nil {
    return err
}

// Wait for completion (handles recovery automatically)
err = uploadManager.WaitForUpload(session.ID)
if err != nil {
    log.Printf("Upload failed after recovery attempts: %v", err)
}
```

## Download Recovery

### Features

1. **Chunk-based Downloads**: Large files are downloaded in 1MB chunks with progress tracking
2. **Resume Capability**: Interrupted downloads can resume from the last successful chunk
3. **Session Persistence**: Download sessions survive application restarts
4. **Error Recovery**: Automatic retry with exponential backoff for network failures

### Implementation Details

#### DownloadSession Structure

The `DownloadSession` struct includes recovery capabilities:

```go
type DownloadSession struct {
    // ... existing fields ...
    
    // Recovery and progress tracking fields
    Size                uint64    `json:"size"`
    BytesDownloaded     uint64    `json:"bytesDownloaded"`
    LastSuccessfulChunk int       `json:"lastSuccessfulChunk"`
    TotalChunks         int       `json:"totalChunks"`
    ChunkSize           uint64    `json:"chunkSize"`
    LastProgressTime    time.Time `json:"lastProgressTime"`
    RecoveryAttempts    int       `json:"recoveryAttempts"`
    CanResume           bool      `json:"canResume"`
}
```

#### Recovery Process

1. **Session Restoration**: On startup, incomplete download sessions are restored from the database
2. **Progress Tracking**: Each successful chunk download updates the checkpoint
3. **Resume Logic**: Failed downloads attempt to resume from the last successful chunk
4. **Cleanup**: Completed downloads are removed from the database

### Usage Example

```go
// Queue a download with automatic recovery
_, err := downloadManager.QueueDownload(fileID)
if err != nil {
    return err
}

// Wait for completion (handles recovery automatically)
err = downloadManager.WaitForDownload(fileID)
if err != nil {
    log.Printf("Download failed after recovery attempts: %v", err)
}
```

## Database Schema

The recovery system uses two database buckets:

### Uploads Bucket
- **Key**: Upload session ID
- **Value**: JSON-serialized UploadSession with recovery state

### Downloads Bucket
- **Key**: Download session ID  
- **Value**: JSON-serialized DownloadSession with recovery state

## Configuration

### Upload Recovery Settings

The limits in [upload recovery](#upload-recovery) are code-level controls. The current [configuration](../../../cmd/common/config.go) does not define an `upload.maxRetries` YAML option.

### Download Recovery Settings

- **Chunk Size**: 1MB (configurable via `downloadChunkSize` constant)
- **Max Recovery Attempts**: 3 attempts before giving up
- **Worker Threads**: 4 concurrent download workers

## Error Handling

### Retryable Errors

The system automatically retries the following error types:
- Network connectivity issues
- Server errors (5xx HTTP status codes)
- Timeout errors
- Rate limiting (429 HTTP status code)

### Non-Retryable Errors

The following errors cause immediate failure:
- Authentication errors (401, 403)
- File not found errors (404)
- Validation errors (400)
- Quota exceeded errors

## Monitoring and Logging

### Log Messages

The system provides detailed logging for recovery operations:

```
INFO  Resuming upload from last checkpoint: chunk=5, bytes=52428800
WARN  Upload session failed, attempting recovery: attempts=2
ERROR Upload max retries exceeded - upload failed permanently.
```

### Status Updates

File status is updated throughout the recovery process:
- `StatusUploading`: Transfer in progress
- `StatusDownloading`: Download in progress  
- `StatusError`: Transfer failed after all recovery attempts
- `StatusLocal`: Transfer completed successfully

## Best Practices

1. **Monitor Transfer Progress**: Use the session APIs to track transfer progress
2. **Handle Errors Gracefully**: Always check for errors and provide user feedback
3. **Avoid Concurrent Transfers**: Don't queue multiple transfers for the same file
4. **Clean Up Resources**: The system automatically cleans up completed transfers

## Testing

Follow the [Docker test workflow](../../4-testing/README.md). Check the expected bytes after interruption, retry exhaustion and remount. The [recovery report](../../updates/2026-12-23-recovery-status.md) records verification and release limits.
