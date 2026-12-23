package fs

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/auriora/onemount/internal/metadata"
	"github.com/hanwen/go-fuse/v2/fuse"
)

// One record is both a durable namespace overlay and the remote intent.
// The destination is never unlinked on Graph to make room for a rename.
type saveMove struct {
	Parent, Name         string
	ReplacedID, Backup   string
	SourceID, SourceETag string
	MoveOnly             bool
}

func (f *Filesystem) renameFile(node, parent, existing *Inode, name string, flags uint32) fuse.Status {
	f.saveMu.Lock()
	defer f.saveMu.Unlock()
	id := node.ID()
	if existing == node {
		existing = nil
	}
	if flags & ^uint32(1) != 0 {
		return fuse.EINVAL
	}
	if existing != nil && flags&1 != 0 {
		return fuse.Status(syscall.EEXIST)
	}
	if node.writeFailure != 0 {
		return fuse.Status(node.writeFailure)
	}
	if f.activeSaves[id] != nil {
		return fuse.Status(syscall.EBUSY)
	}
	move := &saveMove{Parent: node.ParentID(), Name: node.Name()}
	prev := f.pendingSave(id)
	if prev != nil && prev.Move != nil {
		*move = *prev.Move
		if existing != nil && move.ReplacedID != "" {
			return fuse.Status(syscall.EBUSY)
		}
	}
	var r *saveRevision
	if !node.HasChanges() && !isLocalID(id) && existing == nil && prev == nil {
		// Metadata-only moves must not hydrate or publish an empty file.
		entry := f.metadataEntryFromInode(id, node, time.Now().UTC())
		move.MoveOnly = true
		r = &saveRevision{Entry: *entry, Account: f.auth.Account, Edit: node.editVersion}
	} else {
		if !f.content.HasContent(id) {
			if !isLocalID(id) || node.Size() != 0 {
				return fuse.EIO
			}
			if _, err := f.content.Open(id); err != nil {
				return cacheErrorStatus(err)
			}
		}
		var err error
		r, err = f.stageSave(node)
		if err != nil {
			return cacheErrorStatus(err)
		}
		if prev != nil {
			r.Entry.RemoteID = prev.Entry.RemoteID
			r.Entry.ETag = prev.Entry.ETag
		}
		move.MoveOnly = false
	}
	defer func() {
		if f.pendingSave(id) != r {
			for _, name := range []string{r.Snapshot, move.Backup} {
				if name != "" && (prev == nil || prev.Move == nil || name != prev.Move.Backup) {
					_ = os.Remove(filepath.Join(f.saveDir(), name))
				}
			}
		}
	}()
	var replaced *saveRevision
	if existing != nil {
		if existing.IsDir() {
			return fuse.EISDIR
		}
		target := existing.ID()
		if h := f.pendingSave(target); h != nil && h.Conflict != "" {
			return fuse.Status(syscall.EBUSY)
		}
		if f.activeSaves[target] != nil || existing.writeFailure != 0 {
			return fuse.Status(syscall.EBUSY)
		}
		move.ReplacedID = target
		if f.content.HasContent(target) {
			backup, err := f.stageSave(existing)
			if err != nil {
				return cacheErrorStatus(err)
			}
			move.Backup = backup.Snapshot
		} else if existing.HasChanges() || f.pendingSave(target) != nil {
			return fuse.EIO
		}
		dest := f.metadataEntryFromInode(target, existing, time.Now())
		if h := f.pendingSave(target); h != nil {
			replaced = h
			dest = &h.Entry
		}
		if dest.RemoteID != "" {
			move.SourceID, move.SourceETag = r.Entry.RemoteID, r.Entry.ETag
			r.Entry.RemoteID, r.Entry.ETag = dest.RemoteID, dest.ETag
		}
	}
	r.Move = move
	r.Entry.Name, r.Entry.ParentID = name, parent.ID()
	r.Entry.State = metadata.ItemStateDirtyLocal
	if err := f.saveBoundary("rename-prepared"); err != nil {
		return cacheErrorStatus(err)
	}
	if err := f.publishSave(r); err != nil {
		return cacheErrorStatus(err)
	}
	if err := f.saveBoundary("rename-committed"); err != nil {
		return cacheErrorStatus(err)
	}
	// Both source and destination are now recoverable from the new record.
	for _, old := range []*saveRevision{prev, replaced} {
		if old != nil && old.Snapshot != "" {
			_ = os.Remove(filepath.Join(f.saveDir(), old.Snapshot))
		}
	}
	f.installMove(r, node)
	if err := f.saveBoundary("rename-installed"); err != nil {
		return cacheErrorStatus(err)
	}
	return fuse.OK
}

func (f *Filesystem) detachName(parentID, id string) {
	parent := f.GetID(parentID)
	if parent == nil {
		return
	}
	parent.mu.Lock()
	parent.expandChildrenLocked()
	filtered := parent.children[:0]
	for _, child := range parent.children {
		if child != id {
			filtered = append(filtered, child)
		}
	}
	parent.children = filtered
	parent.mu.Unlock()
	f.persistMetadataEntry(parentID, parent)
}

func (f *Filesystem) installMove(r *saveRevision, node *Inode) {
	m := r.Move
	if m.ReplacedID != "" {
		f.detachName(r.Entry.ParentID, m.ReplacedID)
		f.metadata.Delete(m.ReplacedID)
		f.markEntryDeleted(m.ReplacedID)
	}
	f.detachName(m.Parent, r.Entry.ID)
	node.mu.Lock()
	node.DriveItem.Name = r.Entry.Name
	node.DriveItem.Parent.ID = r.Entry.ParentID
	node.hasChanges = !m.MoveOnly
	node.mu.Unlock()
	f.InsertID(r.Entry.ID, node)
	f.restoreStatus(r)
}

func (f *Filesystem) overlaySaveNames(parent string, children map[string]*Inode) {
	f.saveHeads.Range(func(_, v any) bool {
		r := v.(*saveRevision)
		if m := r.Move; m != nil {
			if m.Parent == parent {
				key := strings.ToLower(m.Name)
				if n := children[key]; n != nil && n.ID() == r.Entry.ID {
					delete(children, key)
				}
			}
			for key, n := range children {
				if n.ID() == m.ReplacedID || (n.ID() == r.Entry.ID && (parent != r.Entry.ParentID || key != strings.ToLower(r.Entry.Name))) {
					delete(children, key)
				}
			}
		}
		if r.Entry.ParentID == parent {
			if node := f.GetID(r.Entry.ID); node != nil {
				children[strings.ToLower(r.Entry.Name)] = node
			}
		}
		return true
	})
}
