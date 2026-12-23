package fs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/auriora/onemount/internal/graph"
	"github.com/auriora/onemount/internal/metadata"
)

// The dirty interval starts before the first fsync. Pending replacements
// also protect the destination ID until remote acknowledgement.
func (f *Filesystem) protectedSave(id string) bool {
	if r := f.pendingSave(id); r != nil && r.Snapshot != "" {
		return true
	}
	if v, ok := f.metadata.Load(id); ok && v.(*Inode).HasChanges() {
		return true
	}
	return false
}

func (f *Filesystem) saveForRemote(id string) *saveRevision {
	if r := f.pendingSave(id); r != nil {
		return r
	}
	var match *saveRevision
	f.saveHeads.Range(func(_, v any) bool {
		r := v.(*saveRevision)
		if r.Entry.RemoteID == id || (r.Move != nil && r.Move.ReplacedID == id) {
			match = r
			return false
		}
		return true
	})
	return match
}

// A conflicting cloud item remains independently accessible in OneDrive.
// Freeze automatic publication, including after restart. Never adopt the
// conflicting ETag as permission to overwrite that version.
func (f *Filesystem) blockSave(id, reason string) error {

	r := f.pendingSave(id)
	if r == nil {
		f.saveConflicts.Store(id, reason)
		f.MarkFileConflict(id, reason)
		return nil
	}
	if r.Conflict != "" {
		return nil
	}
	next := *r
	next.Conflict = reason
	next.Entry.State = metadata.ItemStateConflict
	if err := f.replaceHead(&next); err != nil {
		f.saveHeads.Store(id, &next)
		f.MarkFileError(id, err)
		return err
	}
	f.restoreStatus(&next)
	return nil
}

func (f *Filesystem) protectDelta(d *graph.DriveItem) (bool, error) {
	id := d.ID
	r := f.saveForRemote(id)
	var base, hash string
	if r != nil {
		id, base, hash = r.Entry.ID, r.Entry.ETag, r.Entry.ContentHash
	} else if f.protectedSave(id) {
		node := f.GetID(id)
		node.mu.RLock()
		base = node.DriveItem.ETag
		node.mu.RUnlock()
	} else {
		return false, nil
	}
	if d.Deleted != nil {
		return true, f.blockSave(id, "Remote item deleted. Local edits retained.")
	}
	if d.ETag == "" || d.ETag == base {
		return true, nil
	}
	if d.File != nil && hash != "" && d.File.Hashes.QuickXorHash == hash {
		return true, nil
	}
	if f.activeSaves[id] != nil {
		// A delta can report our own in-flight predecessor before its response.
		if d.File != nil && d.File.Hashes.QuickXorHash == f.activeSaves[id].QuickXORHash {
			return true, nil
		}
	}
	return true, f.blockSave(id, "Remote revision changed. Both versions retained.")
}

func (f *Filesystem) restoreStatus(r *saveRevision) {
	if r.Conflict != "" {
		f.MarkFileConflict(r.Entry.ID, r.Conflict)
		f.warnRecovery(r)
		return
	}
	if r.Recovery.Failed || r.Recovery.Reason != "" {
		f.SetFileStatus(r.Entry.ID, FileStatusInfo{Status: StatusError, ErrorMsg: r.Recovery.Reason + " — use onemount recover", ErrorCode: r.Recovery.Reason, Timestamp: time.Now()})
		if r.Recovery.Failed {
			f.warnRecovery(r)
		}
		return
	}
	status := FileStatusInfo{Status: StatusLocalModified, Timestamp: time.Now()}
	if r.Recovery.Offline {
		status.ErrorCode = "offline"
		status.ErrorMsg = "Offline, saved locally"
	}
	if r.Recovery.InFlight {
		status.ErrorCode = "interrupted"
		status.ErrorMsg = "Interrupted, awaiting verification"
	}
	f.SetFileStatus(r.Entry.ID, status)
}

// Repair a missing working file only when the journal still describes the
// latest edit. Never manufacture an empty document on a dirty cache miss.
func (f *Filesystem) ensureSavedContent(inode *Inode) error {
	id := inode.ID()
	if f.content.HasContent(id) {
		return nil
	}
	r := f.pendingSave(id)
	if r == nil && isLocalID(id) && inode.editVersion == 0 && inode.Size() == 0 {
		_, err := f.content.Open(id)
		return err
	}
	if r == nil || inode.editVersion != r.Edit || r.Snapshot == "" {
		return fmt.Errorf("unsaved working file is missing")
	}
	tmp, hash, size, err := f.streamCopy(filepath.Join(f.saveDir(), r.Snapshot), f.content.directory, false)
	if err != nil {
		return err
	}
	path := f.content.contentPath(tmp)
	defer os.Remove(path)
	if hash != r.Entry.ContentHash || size != r.Entry.Size {
		return fmt.Errorf("damaged save snapshot")
	}
	return os.Rename(path, f.content.contentPath(id))
}

func isRevisionConflict(err error) bool {
	return errors.Is(err, graph.ErrRevisionConflict)
}

// A directory refresh can run between an editor's open and write. Keep
// the kernel's existing node and the directory entry on the same inode.
func (f *Filesystem) refreshRemoteChild(item *graph.DriveItem) *Inode {
	f.saveMu.Lock()
	defer f.saveMu.Unlock()
	if f.saveForRemote(item.ID) != nil || f.protectedSave(item.ID) {
		return nil
	}
	var child *Inode
	if v, ok := f.metadata.Load(item.ID); ok {
		child = v.(*Inode)
		child.mu.Lock()
		// Keep the revision an open editor actually read. The upload
		// precondition must not be silently advanced by a listing.
		if !f.content.IsOpen(item.ID) {
			child.DriveItem = *item
		}
		child.mu.Unlock()
	} else {
		child = NewInodeDriveItem(item)
	}
	f.InsertNodeID(child)
	f.metadata.Store(item.ID, child)
	f.persistMetadataEntry(item.ID, child)
	return child
}
