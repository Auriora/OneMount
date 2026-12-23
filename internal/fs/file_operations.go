package fs

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/auriora/onemount/internal/errors"
	"github.com/auriora/onemount/internal/graph"
	"github.com/auriora/onemount/internal/logging"
	"github.com/auriora/onemount/internal/metadata"
	"github.com/hanwen/go-fuse/v2/fuse"
)

const (
	// openDownloadTimeout enforces a hard limit on foreground file opens.
	openDownloadTimeout = 60 * time.Second
)

// Mknod creates a regular file. The server doesn't have this yet.
func (f *Filesystem) Mknod(_ <-chan struct{}, in *fuse.MknodIn, name string, out *fuse.EntryOut) fuse.Status {
	if isNameRestricted(name) {
		return fuse.EINVAL
	}

	parent := f.GetNodeID(in.NodeId)
	if parent == nil {
		if f.TranslateID(in.NodeId) == "" {
			return fuse.EBADF
		}
		return fuse.ENOENT
	}
	parentID := parent.ID()

	path := filepath.Join(parent.Path(), name)
	ctx := logging.DefaultLogger.With().
		Str("op", "Mknod").
		Uint64("nodeID", in.NodeId).
		Str("path", path).
		Logger()
	if f.IsOffline() {
		ctx.Info().Msg("File creation in offline mode will be cached locally")
	}

	lower := strings.ToLower(name)
	for _, childID := range parent.GetChildren() {
		child := f.GetID(childID)
		if child == nil {
			continue
		}
		if strings.ToLower(child.Name()) == lower {
			return fuse.Status(syscall.EEXIST)
		}
	}

	inode := NewInode(name, in.Mode, parent)
	ctx.Debug().
		Str("childID", inode.ID()).
		Str("mode", Octal(in.Mode)).
		Msg("Creating inode.")
	out.NodeId = f.InsertChild(parentID, inode)
	out.Attr = inode.makeAttr()
	out.SetAttrTimeout(timeout)
	out.SetEntryTimeout(timeout)
	if f.IsOffline() || isLocalID(inode.ID()) {
		f.markPendingUpload(inode.ID())
	} else {
		f.markHydratedState(inode.ID())
	}
	return fuse.OK
}

// Create creates a regular file and opens it. The server doesn't have this yet.
func (f *Filesystem) Create(cancel <-chan struct{}, in *fuse.CreateIn, name string, out *fuse.CreateOut) fuse.Status {
	if hooks := f.testHooks; hooks != nil && hooks.CreateHook != nil {
		if status, handled := hooks.CreateHook(f, in, name, out); handled {
			return status
		}
	}

	// we reuse mknod here
	result := f.Mknod(
		cancel,
		// we don't actually use the umask or padding here, so they don't get passed
		&fuse.MknodIn{
			InHeader: in.InHeader,
			Mode:     in.Mode,
		},
		name,
		&out.EntryOut,
	)
	if result == fuse.Status(syscall.EEXIST) {
		// if the inode already exists, we should truncate the existing file and
		// return the existing file inode as per "man creat"
		parent := f.GetNodeID(in.NodeId)
		if parent == nil {
			if f.TranslateID(in.NodeId) == "" {
				return fuse.EBADF
			}
			return fuse.ENOENT
		}
		parentID := parent.ID()
		child, _ := f.GetChild(parentID, name, f.auth)
		if child == nil {
			return fuse.ENOENT
		}
		logger := logging.Debug().
			Str("op", "Create").
			Uint64("nodeID", in.NodeId).
			Str("id", parentID).
			Str("childID", child.ID()).
			Str("path", child.Path()).
			Str("mode", Octal(in.Mode))
		logger.Msg("Child inode already exists, truncating.")

		f.saveMu.Lock()
		defer f.saveMu.Unlock()
		if err := f.content.Close(child.ID()); err != nil {
			return cacheErrorStatus(err)
		}
		if err := os.Truncate(f.content.contentPath(child.ID()), 0); err != nil && !os.IsNotExist(err) {
			return cacheErrorStatus(err)
		}
		if _, err := f.content.Open(child.ID()); err != nil {
			return cacheErrorStatus(err)
		}
		child.mu.Lock()
		child.DriveItem.Size = 0
		child.writeFailure = 0
		child.editVersion++
		child.mu.Unlock()
		out.NodeId = child.NodeID()
		out.Attr = child.makeAttr()
		f.markPendingUpload(child.ID())
		return fuse.OK
	}
	// no further initialized required to open the file, it's empty
	return result
}

// Open handles file open operations for the FUSE filesystem.
// This method is called when a file is opened by the kernel. It verifies if the file
// content is available locally, and if not or if the checksum doesn't match, it queues
// a download from OneDrive. For directories, it performs a non-blocking open to prevent
// 'ls' commands from hanging when there are pending downloads.
//
// The method handles both online and offline modes. In offline mode, it allows write
// operations but logs that changes will sync when online.
//
// Parameters:
//   - cancel: Channel that signals if the operation should be canceled
//   - in: Input parameters for the open operation, including node ID and flags
//   - out: Output parameters for the open operation
//
// Returns:
//   - fuse.OK if the file was opened successfully
//   - fuse.ENOENT if the file doesn't exist
//   - fuse.EIO if there was an error creating the cache file
//   - fuse.EREMOTEIO if the download failed
func (f *Filesystem) Open(cancel <-chan struct{}, in *fuse.OpenIn, out *fuse.OpenOut) fuse.Status {
	methodName, startTime := logging.LogMethodEntry("Open", in.NodeId)

	inode := f.GetNodeID(in.NodeId)
	if inode == nil {
		defer func() {
			logging.LogMethodExit(methodName, time.Since(startTime), fuse.ENOENT)
		}()
		return fuse.ENOENT
	}
	id := inode.ID()

	path := inode.Path()
	if logging.IsDebugEnabled() {
		logging.Debug().
			Str("op", "OpenEntry").
			Uint64("nodeID", in.NodeId).
			Str(logging.FieldPath, path).
			Msg("Received Open request")
	}

	// Short-circuit virtual files before any cache interaction
	if inode.IsVirtual() {
		if logging.IsDebugEnabled() {
			logging.Debug().
				Uint64("nodeID", in.NodeId).
				Str(logging.FieldID, id).
				Str(logging.FieldPath, path).
				Msg("Opening virtual file")
		}
		f.updateFileStatus(inode)
		defer func() {
			logging.LogMethodExit(methodName, time.Since(startTime), fuse.OK)
		}()
		return fuse.OK
	}

	// Check if this is a thumbnail request
	name := inode.Name()
	if _, _, ok := parseThumbnailRequest(name); ok {
		// This is a thumbnail request, handle it
		status, handleID := f.HandleThumbnailRequest(cancel, in, name, out)
		if status == fuse.OK {
			out.Fh = handleID
		}
		defer func() {
			logging.LogMethodExit(methodName, time.Since(startTime), status)
		}()
		return status
	}

	// Create a context for this operation with request ID, user ID, and path
	logCtx := logging.NewLogContextWithRequestAndUserID("file_open").
		WithPath(path)

	logger := logging.WithLogContext(logCtx)

	if hooks := f.testHooks; hooks != nil && hooks.OpenHook != nil {
		if status, handled := hooks.OpenHook(f, in, out); handled {
			defer func() {
				logging.LogMethodExit(methodName, time.Since(startTime), status)
			}()
			return status
		}
	}

	// Short-circuit directory opens so we never touch the content cache
	// or queue bogus downloads when a caller (like a directory listing)
	// accidentally routes through Open instead of OpenDir.
	if inode.IsDir() {
		if logging.IsDebugEnabled() {
			logger.Debug().
				Uint64("nodeID", in.NodeId).
				Str(logging.FieldID, id).
				Str(logging.FieldPath, path).
				Msg("Opening directory without triggering downloads")
		}
		f.updateFileStatus(inode)
		defer func() {
			logging.LogMethodExit(methodName, time.Since(startTime), fuse.OK)
		}()
		return fuse.OK
	}

	flags := int(in.Flags)
	if flags&os.O_RDWR+flags&os.O_WRONLY > 0 && f.IsOffline() {
		logger.Info().
			Bool("readWrite", flags&os.O_RDWR > 0).
			Bool("writeOnly", flags&os.O_WRONLY > 0).
			Msg("Write operations in offline mode will be cached locally")
	}

	if logging.IsDebugEnabled() {
		logger.Debug().
			Uint64("nodeID", in.NodeId).
			Str(logging.FieldID, id).
			Msg("Opening file")
	}

	f.saveMu.Lock()
	if f.protectedSave(inode.ID()) {
		err := f.ensureSavedContent(inode)
		f.saveMu.Unlock()
		if err != nil {
			return fuse.EIO
		}
		return fuse.OK
	}
	f.saveMu.Unlock()
	// Lock ordering: inode.mu only (no filesystem lock needed)
	// Content cache operations use internal locks.
	// See docs/guides/developer/concurrency-guidelines.md for lock ordering policy.
	inode.mu.Lock()

	// try grabbing from disk
	fd, err := f.content.Open(id)
	if err != nil {
		inode.mu.Unlock()
		logging.LogErrorWithContext(err, logCtx, "Could not create cache file",
			logging.FieldID, id,
			logging.FieldPath, path)
		defer func() {
			logging.LogMethodExit(methodName, time.Since(startTime), fuse.EIO)
		}()
		return fuse.EIO
	}

	if head := f.pendingSave(id); isLocalID(id) || inode.hasChanges || (head != nil && head.Snapshot != "") {
		// just use whatever's present if we're the only ones who have it
		inode.mu.Unlock()
		return fuse.OK
	}

	// If we're in offline mode, use the cached content regardless of checksum
	if f.IsOffline() {
		logger.Info().Msg("Using cached content in offline mode regardless of checksum")

		// we check size ourselves in case the API file sizes are WRONG (it happens)
		st, err := fd.Stat()
		if err != nil {
			inode.mu.Unlock()
			logging.LogErrorWithContext(err, logCtx, "Could not fetch file stats",
				logging.FieldID, id,
				logging.FieldPath, path)
			defer func() {
				logging.LogMethodExit(methodName, time.Since(startTime), fuse.EIO)
			}()
			return fuse.EIO
		}
		inode.DriveItem.Size = uint64(st.Size())
		inode.mu.Unlock()
		defer func() {
			logging.LogMethodExit(methodName, time.Since(startTime), fuse.OK)
		}()
		return fuse.OK
	}

	if inode.DriveItem.VerifyChecksum(graph.QuickXORHashStream(fd)) {
		// disk content is only used if the checksums match
		logger.Info().Msg("Found content in cache")

		// we check size ourselves in case the API file sizes are WRONG (it happens)
		st, err := fd.Stat()
		if err != nil {
			inode.mu.Unlock()
			logging.LogErrorWithContext(err, logCtx, "Could not fetch file stats",
				logging.FieldID, id,
				logging.FieldPath, path)
			defer func() {
				logging.LogMethodExit(methodName, time.Since(startTime), fuse.EIO)
			}()
			return fuse.EIO
		}
		inode.DriveItem.Size = uint64(st.Size())
		inode.mu.Unlock()
		defer func() {
			logging.LogMethodExit(methodName, time.Since(startTime), fuse.OK)
		}()
		return fuse.OK
	}

	// Release the lock before network operations
	inode.mu.Unlock()

	logger.Info().Msg("Not using cached item due to file hash mismatch, fetching content from API")

	// Queue the download for a foreground file open. File content is never prefetched
	// during metadata-only directory traversal.
	if _, err := f.downloads.QueueDownloadWithPriority(id, DownloadPriorityForeground); err != nil {
		logging.LogErrorWithContext(err, logCtx, "Failed to queue download",
			logging.FieldID, id,
			logging.FieldPath, path)
		f.MarkFileError(id, err)
		defer func() {
			logging.LogMethodExit(methodName, time.Since(startTime), fuse.EIO)
		}()
		return fuse.EIO
	}

	// For directory listing operations (like 'ls'), we don't want to block waiting for downloads
	// Check if this is a directory - if so, return immediately without waiting for download
	// This prevents the 'ls' command from hanging when there are pending downloads
	if inode.IsDir() {
		if logging.IsDebugEnabled() {
			logger.Debug().Msg("Non-blocking open for directory")
		}
		// Update file status attributes but don't wait for download
		f.updateFileStatus(inode)
		defer func() {
			logging.LogMethodExit(methodName, time.Since(startTime), fuse.OK)
		}()
		return fuse.OK
	}

	// For actual file read/write operations, wait for the download to complete
	// with a timeout to avoid indefinite blocking.
	if err := f.downloads.WaitForDownloadWithTimeout(id, openDownloadTimeout); err != nil {
		if errors.IsTimeoutError(err) {
			logging.LogErrorWithContext(err, logCtx, "Download timed out",
				logging.FieldID, id,
				logging.FieldPath, path,
				"timeout", openDownloadTimeout.String())
		} else {
			logging.LogErrorWithContext(err, logCtx, "Download failed",
				logging.FieldID, id,
				logging.FieldPath, path)
		}
		f.MarkFileError(id, err)
		defer func() {
			logging.LogMethodExit(methodName, time.Since(startTime), fuse.EREMOTEIO)
		}()
		return fuse.EREMOTEIO
	}

	// Update file status attributes
	f.updateFileStatus(inode)

	defer func() {
		logging.LogMethodExit(methodName, time.Since(startTime), fuse.OK)
	}()
	return fuse.OK
}

// Unlink deletes a child file.
func (f *Filesystem) Unlink(_ <-chan struct{}, in *fuse.InHeader, name string) fuse.Status {
	parent := f.GetNodeID(in.NodeId)
	if parent == nil {
		return fuse.ENOENT
	}
	parentID := parent.ID()
	child, _ := f.GetChild(parentID, name, f.auth)
	if child == nil {
		// the file we are unlinking never existed
		return fuse.ENOENT
	}

	f.saveMu.Lock()
	defer f.saveMu.Unlock()
	id := child.ID()
	if head := f.pendingSave(id); head != nil {
		if err := f.cancelLocalCreate(head); err != nil {
			return cacheErrorStatus(err)
		}
	}
	path := child.Path()
	ctx := logging.DefaultLogger.With().
		Str("op", "Unlink").
		Uint64("nodeID", in.NodeId).
		Str("id", parentID).
		Str("childID", id).
		Str("path", path).
		Logger()

	if f.IsOffline() {
		ctx.Info().Msg("File deletion in offline mode will be cached locally")
	}

	ctx.Debug().Msg("Unlinking inode.")

	// if no ID, the item is local-only, and does not need to be deleted on the
	// server
	if !isLocalID(id) && !f.IsOffline() {
		if !f.queueRemoteDelete(id) {
			return fuse.Status(syscall.EAGAIN)
		}
	}

	f.DeleteID(id)
	if err := f.content.Delete(id); err != nil {
		ctx.Error().Err(err).Str("id", id).Msg("Failed to delete file content")
	}
	return fuse.OK
}

// Read handles file read operations for the FUSE filesystem.
// This method is called when a file's content is read by the kernel. It retrieves
// the file content from the local cache and returns it to the caller. The method
// uses file descriptor passing for efficient data transfer to the kernel.
//
// Parameters:
//   - cancel: Channel that signals if the operation should be canceled
//   - in: Input parameters for the read operation, including node ID, offset, and size
//   - buf: Buffer to store the read data
//
// Returns:
//   - fuse.ReadResult: A read result object containing the data or file descriptor
//   - fuse.OK if the read was successful
//   - fuse.EBADF if the inode doesn't exist
//   - fuse.EIO if there was an error opening the cache file
func (f *Filesystem) Read(cancel <-chan struct{}, in *fuse.ReadIn, buf []byte) (fuse.ReadResult, fuse.Status) {
	methodName, startTime := logging.LogMethodEntry("Read", in.NodeId, len(buf))

	// Check for cancellation before starting the read operation
	select {
	case <-cancel:
		logging.Debug().Msg("Read operation cancelled")
		emptyResult := fuse.ReadResultData(make([]byte, 0))
		defer func() {
			logging.LogMethodExit(methodName, time.Since(startTime), emptyResult, fuse.EINTR)
		}()
		return emptyResult, fuse.EINTR
	default:
	}

	// Check if this is a thumbnail file handle
	if in.Fh != 0 {
		// Get the file handle
		fh := f.GetFileHandle(in.Fh)
		if fh != nil {
			// This is a thumbnail file handle, use its Read method
			ctx := context.Background()
			result, errno := fh.Read(ctx, buf, int64(in.Offset))
			if errno != 0 {
				defer func() {
					logging.LogMethodExit(methodName, time.Since(startTime), nil, fuse.Status(errno))
				}()
				return nil, fuse.Status(errno)
			}
			defer func() {
				logging.LogMethodExit(methodName, time.Since(startTime), result, fuse.OK)
			}()
			return result, fuse.OK
		}
	}

	f.saveMu.Lock()
	defer f.saveMu.Unlock()
	// Regular file read
	inode := f.GetNodeID(in.NodeId)
	if inode == nil {
		emptyResult := fuse.ReadResultData(make([]byte, 0))
		defer func() {
			logging.LogMethodExit(methodName, time.Since(startTime), emptyResult, fuse.EBADF)
		}()
		return emptyResult, fuse.EBADF
	}

	id := inode.ID()
	path := inode.Path()
	if logging.IsDebugEnabled() {
		logging.Debug().
			Str("op", "ReadEntry").
			Uint64("nodeID", in.NodeId).
			Str(logging.FieldID, id).
			Str(logging.FieldPath, path).
			Int(logging.FieldOffset, int(in.Offset)).
			Int(logging.FieldSize, int(in.Size)).
			Msg("Received Read request")
	}
	if inode.IsVirtual() {
		chunk := inode.ReadVirtualContent(int(in.Offset), int(in.Size))
		result := fuse.ReadResultData(chunk)
		logging.LogMethodExit(methodName, time.Since(startTime), result, fuse.OK)
		return result, fuse.OK
	}

	if f.protectedSave(id) {
		if err := f.ensureSavedContent(inode); err != nil {
			return fuse.ReadResultData(nil), fuse.EIO
		}
		// A shared cache descriptor can be closed by another handle before
		// the kernel consumes a splice result. Return owned bytes instead.
		fd, err := os.Open(f.content.contentPath(id))
		if err != nil {
			return fuse.ReadResultData(nil), cacheErrorStatus(err)
		}
		defer fd.Close()
		n, err := fd.ReadAt(buf[:min(int64(len(buf)), int64(in.Size))], int64(in.Offset))
		if err != nil && err != io.EOF {
			return fuse.ReadResultData(nil), cacheErrorStatus(err)
		}
		return fuse.ReadResultData(buf[:n]), fuse.OK
	}
	logCtx := logging.NewLogContextWithRequestAndUserID("file_read").
		WithPath(path)

	logger := logging.WithLogContext(logCtx)

	if logging.IsTraceEnabled() {
		logger.Trace().
			Uint64("nodeID", in.NodeId).
			Str(logging.FieldID, id).
			Int(logging.FieldSize, len(buf)).
			Int(logging.FieldOffset, int(in.Offset)).
			Msg("Reading file")
	}

	fd, err := f.content.Open(id)
	if err != nil {
		logging.LogErrorWithContext(err, logCtx, "Cache Open() failed",
			logging.FieldOperation, "file_read",
			logging.FieldID, id,
			logging.FieldPath, path)
		emptyResult := fuse.ReadResultData(make([]byte, 0))
		defer func() {
			logging.LogMethodExit(methodName, time.Since(startTime), emptyResult, fuse.EIO)
		}()
		return emptyResult, fuse.EIO
	}

	// we are locked for the remainder of this op
	inode.mu.RLock()
	defer inode.mu.RUnlock()

	result := fuse.ReadResultFd(fd.Fd(), int64(in.Offset), int(in.Size))
	defer func() {
		logging.LogMethodExit(methodName, time.Since(startTime), result, fuse.OK)
	}()
	return result, fuse.OK
}

// Write handles file write operations for the FUSE filesystem.
// This method is called when data is written to a file by the kernel. It writes
// the data to the local cache and marks the file as modified. The changes remain
// local until Flush() is called, which triggers synchronization with OneDrive.
// In offline mode, the changes are tracked for later synchronization when the
// filesystem goes online.
//
// Parameters:
//   - cancel: Channel that signals if the operation should be canceled
//   - in: Input parameters for the write operation, including node ID and offset
//   - data: The data to be written to the file
//
// Returns:
//   - uint32: The number of bytes written
//   - fuse.OK if the write was successful
//   - fuse.EBADF if the inode doesn't exist
//   - fuse.EIO if there was an error writing to the cache file
func (f *Filesystem) Write(cancel <-chan struct{}, in *fuse.WriteIn, data []byte) (uint32, fuse.Status) {
	methodName, startTime := logging.LogMethodEntry("Write", in.NodeId, len(data), in.Offset)

	inode := f.GetNodeID(in.NodeId)
	if inode == nil {
		defer func() {
			logging.LogMethodExit(methodName, time.Since(startTime), uint32(0), int32(fuse.EBADF))
		}()
		return 0, fuse.EBADF
	}
	id := inode.ID()

	nWrite := len(data)
	offset := int(in.Offset)
	path := inode.Path()

	if inode.IsVirtual() {
		written, err := inode.WriteVirtualContent(offset, data)
		if err != nil {
			logging.LogError(err, "Failed to write virtual file",
				logging.FieldID, id,
				logging.FieldOperation, "file_write",
				logging.FieldPath, path)
			defer func() {
				logging.LogMethodExit(methodName, time.Since(startTime), uint32(0), int32(fuse.EIO))
			}()
			return 0, fuse.EIO
		}
		f.SetFileStatus(id, FileStatusInfo{
			Status:    StatusLocalModified,
			Timestamp: time.Now(),
		})
		defer func() {
			logging.LogMethodExit(methodName, time.Since(startTime), uint32(written), int32(fuse.OK))
		}()
		return uint32(written), fuse.OK
	}

	f.saveMu.Lock()
	defer f.saveMu.Unlock()
	id = inode.ID()
	fail := func(n uint32, status fuse.Status) (uint32, fuse.Status) {
		if inode.writeFailure == 0 {
			inode.writeFailure = uint32(status)
		}
		if n > 0 {
			inode.SetHasChanges(true)
			inode.editVersion++
			f.markDirtyLocalState(id)
		}
		return n, status
	}
	logCtx := logging.NewLogContextWithRequestAndUserID("file_write").
		WithPath(path)

	logger := logging.WithLogContext(logCtx)

	if hooks := f.testHooks; hooks != nil && hooks.WriteHook != nil {
		if bytes, status, handled := hooks.WriteHook(f, in, data); handled {
			defer func() {
				logging.LogMethodExit(methodName, time.Since(startTime), bytes, int32(status))
			}()
			if status != fuse.OK {
				return fail(bytes, status)
			}
			if int(bytes) != len(data) {
				return fail(bytes, fuse.EIO)
			}
			return bytes, status
		}
	}

	// Check for cancellation before starting the write operation
	select {
	case <-cancel:
		logger.Debug().Msg("Write operation cancelled")
		defer func() {
			logging.LogMethodExit(methodName, time.Since(startTime), uint32(0), int32(fuse.EINTR))
		}()
		return 0, fuse.EINTR
	default:
	}

	if logging.IsTraceEnabled() {
		logger.Trace().
			Uint64("nodeID", in.NodeId).
			Str(logging.FieldID, id).
			Int(logging.FieldSize, nWrite).
			Int(logging.FieldOffset, offset).
			Msg("Writing to file")
	}

	// In offline mode, we allow writes but they will be cached locally
	if f.IsOffline() {
		logger.Info().Msg("Write operations in offline mode will be cached locally")
	}

	// Check for large file operations and log warnings
	const largeFileThreshold = 1024 * 1024 * 1024 // 1GB
	if nWrite > largeFileThreshold {
		logger.Warn().
			Int("writeSize", nWrite).
			Msg("Large write operation detected - this may take some time")
	}

	if f.protectedSave(id) {
		if err := f.ensureSavedContent(inode); err != nil {
			return fail(0, cacheErrorStatus(err))
		}
	}
	fd, err := f.content.Open(id)
	if err != nil {
		return fail(0, cacheErrorStatus(err))
	}

	// Include the future immutable snapshot before changing working bytes.
	if offset < 0 || uint64(offset) > uint64(1<<63-1)-uint64(len(data)) {
		return fail(0, fuse.EINVAL)
	}
	size := inode.Size()
	end := uint64(offset) + uint64(len(data))
	claim := size
	if end > size {
		claim = end + (end - size)
	}
	release, err := f.reserveDisk(claim)
	if err != nil {
		f.MarkFileError(id, err)
		return fail(0, cacheErrorStatus(err))
	}
	defer release()
	inode.mu.Lock()
	n, err := fd.WriteAt(data, int64(offset))
	if err != nil || n != len(data) {
		inode.mu.Unlock()
		return fail(uint32(n), cacheErrorStatus(err))
	}
	st, err := fd.Stat()
	if err != nil {
		inode.mu.Unlock()
		return fail(uint32(n), cacheErrorStatus(err))
	}
	inode.DriveItem.Size = uint64(st.Size())
	inode.hasChanges = true
	inode.editVersion++
	inode.mu.Unlock()
	f.transitionItemState(id, metadata.ItemStateDirtyLocal)

	// Mark file as locally modified
	f.SetFileStatus(id, FileStatusInfo{
		Status:    StatusLocalModified,
		Timestamp: time.Now(),
	})

	if logging.IsDebugEnabled() {
		logger.Debug().
			Int("bytesWritten", n).
			Uint64("newSize", uint64(st.Size())).
			Msg("File write completed successfully")
	}

	defer func() {
		logging.LogMethodExit(methodName, time.Since(startTime), uint32(n), int32(fuse.OK))
	}()
	return uint32(n), fuse.OK
}

// cacheErrorStatus preserves actionable errors such as ENOSPC for the editor.
func cacheErrorStatus(err error) fuse.Status {
	var errno syscall.Errno
	if errors.As(err, &errno) && errno != 0 {
		return fuse.Status(errno)
	}
	return fuse.EIO
}

// Fsync is a signal to ensure writes to the Inode are flushed to stable
// storage. This method is used to trigger uploads of file content.
func (f *Filesystem) Fsync(_ <-chan struct{}, in *fuse.FsyncIn) fuse.Status {
	f.saveMu.Lock()
	defer f.saveMu.Unlock()
	return f.syncLocked(in)
}

func (f *Filesystem) syncLocked(in *fuse.FsyncIn) fuse.Status {
	inode := f.GetNodeID(in.NodeId)
	if inode == nil {
		return fuse.EBADF
	}
	if inode.writeFailure != 0 {
		return fuse.Status(inode.writeFailure)
	}
	id := inode.ID()
	if inode.IsVirtual() {
		return fuse.OK
	}

	ctx := logging.DefaultLogger.With().
		Str("op", "Fsync").
		Str("id", id).
		Uint64("nodeID", in.NodeId).
		Str("path", inode.Path()).
		Logger()
	ctx.Debug().Msg("")
	if inode.HasChanges() {
		if err := f.ensureSavedContent(inode); err != nil {
			return cacheErrorStatus(err)
		}
		inode.mu.Lock()
		fd, err := f.content.Open(id)
		if err != nil {
			inode.mu.Unlock()
			logging.LogError(err, "Could not get fd",
				logging.FieldOperation, "Fsync",
				logging.FieldID, id,
				logging.FieldPath, inode.Path())
			return cacheErrorStatus(err)
		}
		if err := fd.Sync(); err != nil {
			inode.mu.Unlock()
			logging.LogError(err, "Failed to sync file to disk",
				logging.FieldOperation, "Fsync",
				logging.FieldID, id,
				logging.FieldPath, inode.Path())
			return cacheErrorStatus(err)
		}
		inode.mu.Unlock()
		if err := f.commitSave(inode); err != nil {
			f.MarkFileError(id, err)
			if os.IsNotExist(err) {
				return fuse.EREMOTEIO
			}
			return cacheErrorStatus(err)
		}
		return fuse.OK
	}
	return fuse.OK
}

// Flush attempts both sync and close and reports the first failure to the caller.
func (f *Filesystem) Flush(cancel <-chan struct{}, in *fuse.FlushIn) fuse.Status {
	// Check if this is a thumbnail file handle
	if in.Fh != 0 {
		// Get the file handle
		fh := f.GetFileHandle(in.Fh)
		if fh != nil {
			// This is a thumbnail file handle, but we don't need to do anything special
			// The file will be cleaned up in Release
			return fuse.OK
		}
	}

	f.saveMu.Lock()
	defer f.saveMu.Unlock()
	// Regular file flush
	inode := f.GetNodeID(in.NodeId)
	if inode == nil {
		return fuse.EBADF
	}
	if inode.IsVirtual() {
		return fuse.OK
	}

	id := inode.ID()
	if logging.IsDebugEnabled() {
		logging.Debug().
			Str("op", "FlushEntry").
			Uint64("nodeID", in.NodeId).
			Str(logging.FieldID, id).
			Str(logging.FieldPath, inode.Path()).
			Msg("Received Flush request")
	}
	logging.Trace().
		Str("op", "Flush").
		Str("id", id).
		Str("path", inode.Path()).
		Uint64("nodeID", in.NodeId).
		Msg("")
	status := f.syncLocked(&fuse.FsyncIn{InHeader: in.InHeader, Fh: in.Fh})

	// Serialize close with writes. Path and status lookup take the inode lock.
	inode.mu.Lock()
	closeErr := f.content.Close(id)
	inode.mu.Unlock()
	if closeErr != nil {
		logging.Error().Err(closeErr).Str("id", id).Str("path", inode.Path()).Msg("Failed to close file")
		if status == fuse.OK {
			status = cacheErrorStatus(closeErr)
		}
	}

	if status != fuse.OK {
		f.MarkFileError(id, syscall.Errno(status))
	}
	// Update file status attributes after releasing the lock
	f.updateFileStatus(inode)
	if logging.IsDebugEnabled() {
		logging.Debug().
			Str("op", "FlushExit").
			Uint64("nodeID", in.NodeId).
			Str(logging.FieldID, id).
			Msg("Completed Flush request")
	}
	return status
}
