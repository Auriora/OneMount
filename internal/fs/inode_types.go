package fs

import (
	"errors"
	"sync"
	"time"

	"github.com/auriora/onemount/internal/graph"
)

// Inode represents a file or folder in the onemount filesystem.
// It wraps a DriveItem from the Microsoft Graph API and adds filesystem-specific
// metadata and functionality. The Inode struct is thread-safe, with all methods
// properly handling concurrent access through its mutex pointer.
//
// The embedded DriveItem's fields should never be accessed directly, as they are
// not safe for concurrent access. Instead, use the provided methods to access
// and modify the Inode's properties.
//
// Reads and writes are performed directly on DriveItems rather than implementing
// a separate file handle interface to minimize the complexity of operations like
// Flush. All modifications to the Inode are tracked and synchronized with OneDrive
// when appropriate.
//
// Note: The mutex is a pointer to avoid issues with struct copying and to improve
// performance by reducing the size of the Inode struct when passed by value.
type Inode struct {
	mu              *sync.RWMutex     // Protects access to all fields
	graph.DriveItem                   // The underlying OneDrive item
	nodeID          uint64            // Filesystem node ID used by the kernel
	packedIDs       string            // immutable NUL-separated directory snapshot, mutually exclusive with children
	children        []string          // Slice of child item IDs, nil when uninitialized
	writeFailure    uint32            // first incomplete write, protected by Filesystem.saveMu
	editVersion     uint64            // local edit counter, protected by Filesystem.saveMu
	hasChanges      bool              // Flag to trigger an upload on flush
	subdir          uint32            // Number of subdirectories, used by NLink()
	mode            uint32            // File mode/permissions, do not set manually
	xattrs          map[string][]byte // Extended attributes
	virtual         bool              // Whether this inode represents a virtual (local-only) file
	virtualContent  []byte            // Content for virtual files served directly from memory
}

// SerializeableInode is like a Inode, but can be serialized for local storage
// to disk
type SerializeableInode struct {
	graph.DriveItem
	Children []string
	Subdir   uint32
	Mode     uint32
	Xattrs   map[string][]byte
}

// InodeInfo is an interface that provides basic information about an inode
// This is used to avoid circular dependencies between packages
type InodeInfo interface {
	// ID returns the unique identifier of the inode
	ID() string

	// Name returns the name of the inode
	Name() string

	// IsDir returns true if the inode represents a directory
	IsDir() bool
}

// SetVirtualContent marks the inode as a virtual file and stores its content entirely in memory.
func (i *Inode) SetVirtualContent(content []byte) {
	i.mu.Lock()
	i.virtual = true
	if content == nil {
		i.virtualContent = nil
		i.DriveItem.Size = 0
		i.mu.Unlock()
		return
	}
	copied := make([]byte, len(content))
	copy(copied, content)
	i.virtualContent = copied
	i.DriveItem.Size = uint64(len(copied))
	i.mu.Unlock()
}

// IsVirtual returns true if the inode represents a virtual file that should not hit the content cache.
func (i *Inode) IsVirtual() bool {
	if i == nil {
		return false
	}
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.virtual
}

// WriteVirtualContent writes data to the virtual file buffer at the given offset.
// It returns the number of bytes written or an error if the inode is not virtual
// or if the offset is invalid.
func (i *Inode) WriteVirtualContent(offset int, data []byte) (int, error) {
	if len(data) == 0 {
		return 0, nil
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	if !i.virtual {
		return 0, errors.New("inode is not virtual")
	}
	if offset < 0 {
		return 0, errors.New("negative offset for virtual write")
	}
	end := offset + len(data)
	if end > len(i.virtualContent) {
		newBuf := make([]byte, end)
		copy(newBuf, i.virtualContent)
		i.virtualContent = newBuf
	}
	copy(i.virtualContent[offset:], data)
	i.DriveItem.Size = uint64(len(i.virtualContent))
	now := time.Now()
	i.DriveItem.ModTime = &now
	return len(data), nil
}

// TruncateVirtualContent resizes the virtual file buffer to the requested size.
// When expanding, the new tail region is zero-filled.
func (i *Inode) TruncateVirtualContent(size uint64) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if !i.virtual {
		return errors.New("inode is not virtual")
	}
	current := uint64(len(i.virtualContent))
	if size == current {
		return nil
	}
	if size < current {
		i.virtualContent = append([]byte(nil), i.virtualContent[:size]...)
	} else {
		extend := make([]byte, size-current)
		i.virtualContent = append(i.virtualContent, extend...)
	}
	i.DriveItem.Size = uint64(len(i.virtualContent))
	now := time.Now()
	i.DriveItem.ModTime = &now
	return nil
}

// ReadVirtualContent returns a slice of the virtual file content for the requested offset/size.
func (i *Inode) ReadVirtualContent(offset, size int) []byte {
	i.mu.RLock()
	defer i.mu.RUnlock()
	if !i.virtual || len(i.virtualContent) == 0 || offset >= len(i.virtualContent) {
		return []byte{}
	}
	end := offset + size
	if end > len(i.virtualContent) || size == 0 {
		end = len(i.virtualContent)
	}
	slice := i.virtualContent[offset:end]
	result := make([]byte, len(slice))
	copy(result, slice)
	return result
}

// ClearChildren clears the cached children slice and resets the subdirectory count.
func (i *Inode) ClearChildren() {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.packedIDs = ""
	i.children = nil
	i.subdir = 0
}
