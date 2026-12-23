package fs

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/auriora/onemount/internal/metadata"
	bolt "go.etcd.io/bbolt"
)

// Only the journal owns durable queue admission. A session is disposable
// execution state and must never checkpoint over a newer journal head.
func (f *Filesystem) sessionFor(r *saveRevision) *UploadSession {
	e := r.Entry
	id := e.RemoteID
	if id == "" {
		id = e.ID
	}
	s := &UploadSession{budget: f.pressure, ID: id, OldID: e.ID, Name: e.Name, ParentID: e.ParentID, Size: e.Size,
		Generation: r.Generation, BaseETag: e.ETag, ModTime: e.UpdatedAt, QuickXORHash: e.ContentHash,
		ContentPath: filepath.Join(f.saveDir(), r.Snapshot), LastSuccessfulChunk: -1}
	c := r.Recovery
	if c.URL != "" && c.Expires.After(time.Now()) && c.Offset > 0 && c.Offset < e.Size && c.Offset%uploadChunkSize == 0 {
		s.UploadURL = c.URL
		s.ExpirationDateTime = c.Expires
		s.CanResume = true
		s.BytesUploaded = c.Offset
		s.LastSuccessfulChunk = int(c.Offset/uploadChunkSize) - 1
	}
	return s
}

// startSaves runs on the manager ticker. There can be only one remote
// writer for an item, even if its committed head changes during streaming.
func (u *UploadManager) startSaves() {
	f, ok := u.filesystem()
	if !ok || f.IsOffline() || u.IsShuttingDown() {
		return
	}
	f.saveMu.Lock()
	defer f.saveMu.Unlock()
	if f.recoveryAuthPaused {
		return
	}
	f.saveHeads.Range(func(key, value any) bool {
		id := key.(string)
		r := value.(*saveRevision)
		if r.Conflict != "" && (r.RemoteCopy != nil || r.Snapshot == "" || (isLocalID(id) && (r.Entry.RemoteID == "" || isLocalID(r.Entry.RemoteID)))) {
			return true
		}
		if r.Recovery.Failed || time.Now().Before(r.Recovery.After) || f.activeSaves[id] != nil || isLocalID(r.Entry.ParentID) {
			return true
		}
		if !u.tryIncrementInFlight() {
			return false
		}
		if f.activeSaves == nil {
			f.activeSaves = make(map[string]*UploadSession)
		}
		// Persist the lease before sending. A crash leaves a signal that
		// the expected remote version may already have changed.
		if r.Conflict == "" {
			claimed := *r
			claimed.Recovery.InFlight = true
			claimed.Recovery.Offline = false
			if err := f.replaceHead(&claimed); err != nil {
				u.decrementInFlight()
				f.MarkFileError(id, err)
				return true
			}
		}
		session := f.sessionFor(r)
		f.activeSaves[id] = session
		if r.Conflict == "" {
			f.SetFileStatus(id, FileStatusInfo{Status: StatusSyncing, Timestamp: time.Now()})
		}
		u.workerWg.Add(1)
		go func() {
			defer u.workerWg.Done()
			defer u.decrementInFlight()
			err := u.runSave(f, r, session)
			f.completeSave(r, session, err)
		}()
		return true
	})
}

func (f *Filesystem) completeSave(sent *saveRevision, session *UploadSession, uploadErr error) {
	f.saveMu.Lock()
	defer f.saveMu.Unlock()
	id := sent.Entry.ID
	if f.activeSaves[id] != session {
		return
	}
	delete(f.activeSaves, id)
	head := f.pendingSave(id)
	if head == nil {
		return
	}
	if head.Conflict != "" {
		if sent.Conflict != "" && head.Generation == sent.Generation && uploadErr != nil {
			f.failSave(head, uploadErr)
			return
		}
		f.restoreStatus(head)
		return
	}
	if uploadErr != nil {
		if isRevisionConflict(uploadErr) {
			if err := f.blockSave(id, "Remote version conflict. Both versions retained."); err != nil {
				f.MarkFileError(id, err)
			}
			return
		}
		if sent.Generation == head.Generation {
			f.failSave(head, uploadErr)
		} else {
			f.restoreStatus(head)
		}
		return
	}
	inode := f.GetID(id)
	if inode == nil || session.ID == "" || session.ETag == "" {
		f.failSave(head, fmt.Errorf("unconfirmed upload identity"))
		return
	}
	next := *head
	next.Entry.ETag = session.ETag
	next.Entry.RemoteID = session.ID
	latest := head.Generation == sent.Generation
	// A successful predecessor supplies the base ETag for its successor.
	// Never publish its content, size or synced state over the successor.
	if latest && session.ID != id {
		if err := f.MoveID(id, session.ID); err != nil {
			f.MarkFileError(id, err)
			return
		}
	}
	var discard []string
	err := f.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(saveBucket)
		var current saveRevision
		if b == nil || json.Unmarshal(b.Get([]byte(id)), &current) != nil || current.Generation != head.Generation {
			return fmt.Errorf("save head changed during completion")
		}
		if latest {
			if err := recordConfirmation(tx, next, session.ID, &discard); err != nil {
				return err
			}
			return b.Delete([]byte(id))
		}
		data, err := json.Marshal(next)
		if err != nil {
			return err
		}
		return b.Put([]byte(id), data)
	})
	if err != nil {
		f.MarkFileError(id, err)
		return
	}
	inode.mu.Lock()
	inode.DriveItem.ETag = session.ETag
	clean := latest && inode.editVersion == head.Edit && inode.writeFailure == 0
	if clean {
		inode.hasChanges = false
	}
	inode.mu.Unlock()
	if latest {
		f.saveHeads.Delete(id)
	} else {
		f.saveHeads.Store(id, &next)
	}
	if latest && sent.Move != nil && sent.Move.Backup != "" {
		_ = os.Remove(filepath.Join(f.saveDir(), sent.Move.Backup))
	}
	if err = f.discardConfirmed(discard); err != nil {
		f.MarkFileError(inode.ID(), err)
		return
	}
	if !latest && sent.Snapshot != "" {
		if err = os.Remove(session.ContentPath); err != nil && !os.IsNotExist(err) {
			f.MarkFileError(inode.ID(), err)
			return
		}
	}
	if clean {
		f.persistMetadataEntry(inode.ID(), inode)
		f.transitionToState(inode.ID(), metadata.ItemStateHydrated, metadata.ClearPendingRemote())
		f.SetFileStatus(inode.ID(), FileStatusInfo{Status: StatusLocal, Timestamp: time.Now()})
	} else {
		f.SetFileStatus(inode.ID(), FileStatusInfo{Status: StatusLocalModified, Timestamp: time.Now()})
	}
	f.updateFileStatus(inode)
}
