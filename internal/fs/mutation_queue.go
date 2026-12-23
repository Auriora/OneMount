package fs

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"time"

	"github.com/auriora/onemount/internal/graph"
	"github.com/auriora/onemount/internal/logging"
	"github.com/auriora/onemount/internal/metadata"
)

const (
	defaultMutationWorkers  = 2
	defaultMutationQueueLen = 128
)

type mutationJob struct {
	name string
	id   string
	work func(context.Context) error
}

// startMutationQueue spins up bounded workers so FUSE entry points never block on Graph mutations.
func (f *Filesystem) startMutationQueue() {
	if f.mutationQueue != nil {
		return
	}
	f.mutationQueue = make(chan mutationJob, defaultMutationQueueLen)
	f.mutationQueueStop = make(chan struct{})
	workers := defaultMutationWorkers
	if f.pressure != nil {
		workers = f.pressure.Workers
	}
	for i := 0; i < workers; i++ {
		f.Wg.Add(1)
		go func() {
			defer f.Wg.Done()
			for {
				select {
				case <-f.ctx.Done():
					return
				case <-f.mutationQueueStop:
					return
				case job, ok := <-f.mutationQueue:
					if !ok {
						return
					}
					f.runMutation(job.name, job.id, job.work)
				}
			}
		}()
	}
}

func (f *Filesystem) stopMutationQueue() {
	f.mutationStopOnce.Do(func() {
		if f.mutationQueueStop != nil {
			close(f.mutationQueueStop)
		}
	})
}

func (f *Filesystem) queueRemoteDirCreate(parentID, tempID, name string) bool {
	if parentID == "" || tempID == "" || name == "" {
		return false
	}
	if f.auth == nil {
		logging.Warn().
			Str("parentID", parentID).
			Str("tempID", tempID).
			Msg("Skipped remote directory create because auth is nil")
		return false
	}

	work := func(ctx context.Context) error {
		item, err := graph.MkdirWithContext(ctx, name, parentID, f.auth)
		if err != nil {
			return err
		}
		if item.ModTime == nil {
			ts := time.Now()
			item.ModTime = &ts
		}
		return f.promoteTempInode(tempID, item)
	}

	return f.queueMutation("mkdir", tempID, work)
}

func (f *Filesystem) queueRemoteDelete(id string) bool {
	if id == "" || isLocalID(id) || f.auth == nil {
		return false
	}
	return f.queueMutation("delete", id, func(ctx context.Context) error {
		if err := graph.DeleteWithContext(ctx, "/me/drive/items/"+url.PathEscape(id), f.auth); err != nil {
			return err
		}
		f.clearChildPendingRemote(id)
		f.transitionItemState(id, metadata.ItemStateDeleted)
		return nil
	})
}

// queueRemoteDeleteTestHook runs a remote delete synchronously for tests, ensuring state transition to DELETED.
func (f *Filesystem) queueRemoteDeleteTestHook(id string) error {
	if id == "" || isLocalID(id) {
		return nil
	}
	// Skip network call in test hook; assume success
	f.clearChildPendingRemote(id)
	// Use DELETED_LOCAL to preserve local tombstone semantics for sync.
	if f.metadataStore != nil {
		_, _ = f.metadataStore.Update(context.Background(), id, func(entry *metadata.Entry) error {
			if entry == nil {
				return metadata.ErrNotFound
			}
			entry.State = metadata.ItemStateDeleted
			entry.Children = nil
			entry.SubdirCount = 0
			return nil
		})
	}
	f.transitionToState(id, metadata.ItemStateDeleted)
	return nil
}

func (f *Filesystem) runMutationWithRetry(operation, id string, fn func() error) {
	f.queueMutation(operation, id, func(context.Context) error { return fn() })
}
func (f *Filesystem) queueMutation(operation, id string, fn func(context.Context) error) bool {
	if f.ctx != nil && f.ctx.Err() != nil {
		return false
	}
	job := mutationJob{name: operation, id: id, work: fn}
	// Do not spawn a detached worker on saturation. Refuse admission
	// visibly so the owner can reconcile local state before retrying.
	select {
	case <-f.mutationQueueStop:
		f.MarkFileError(id, context.Canceled)
	case f.mutationQueue <- job:
		return true
	default:
		f.MarkFileError(id, errors.New("mutation queue full, reconcile pending change"))
	}
	return false
}

func (f *Filesystem) runMutation(operation, id string, fn func(context.Context) error) {
	parent := f.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, pulse, stop := watchProgress(parent, func() { f.reportStall(id) })
	defer stop()
	const maxAttempts = 5
	baseDelay := 200 * time.Millisecond
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if f.ctx != nil {
			select {
			case <-f.ctx.Done():
				return
			default:
			}
		}
		if err := fn(ctx); err != nil {
			if ctx.Err() != nil {
				return
			}
			pulse()
			logging.Warn().
				Str("mutation", operation).
				Str("id", id).
				Int("attempt", attempt).
				Err(err).
				Msg("Async mutation failed")
			if attempt == maxAttempts {
				f.MarkFileError(id, err)
				return
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(baseDelay * time.Duration(attempt)):
			}
			continue
		}
		return
	}
}

func (f *Filesystem) queueRemoteRename(remoteID, newParentID, newName string) bool {
	if remoteID == "" || newName == "" || f.auth == nil || isLocalID(remoteID) {
		return false
	}
	return f.queueMutation("rename", remoteID, func(ctx context.Context) error {
		if err := graph.RenameWithContext(ctx, remoteID, newName, newParentID, f.auth); err != nil {
			return err
		}
		f.markHydratedState(remoteID)
		return nil
	})
}

func (f *Filesystem) promoteTempInode(tempID string, remoteItem *graph.DriveItem) error {
	if tempID == "" || remoteItem == nil || remoteItem.ID == "" {
		return errors.New("invalid promotion input")
	}
	// Serialize the local ID change with unlink and directory refresh.
	// The remote mkdir has already returned before taking the lock.
	f.saveMu.Lock()
	defer f.saveMu.Unlock()
	inode := f.GetID(tempID)
	if inode == nil {
		return errors.New("temporary inode missing")
	}
	if err := f.MoveID(tempID, remoteItem.ID); err != nil {
		return err
	}

	promoted := f.GetID(remoteItem.ID)
	if promoted == nil {
		return errors.New("promoted inode missing")
	}

	promoted.mu.Lock()
	promoted.DriveItem.ID = remoteItem.ID
	promoted.DriveItem.Name = remoteItem.Name
	promoted.DriveItem.Parent = remoteItem.Parent
	promoted.DriveItem.ETag = remoteItem.ETag
	promoted.DriveItem.Size = remoteItem.Size
	promoted.DriveItem.ModTime = remoteItem.ModTime
	promoted.DriveItem.Folder = remoteItem.Folder
	promoted.DriveItem.File = remoteItem.File
	promoted.mu.Unlock()

	f.clearChildPendingRemote(remoteItem.ID)
	f.markHydratedState(remoteItem.ID)
	f.persistMetadataEntry(remoteItem.ID, promoted)

	if f.metadataStore != nil && tempID != remoteItem.ID {
		_, _ = f.metadataStore.Update(context.Background(), tempID, func(entry *metadata.Entry) error {
			if entry == nil {
				return metadata.ErrNotFound
			}
			entry.State = metadata.ItemStateDeleted
			entry.Children = nil
			entry.SubdirCount = 0
			entry.PendingRemote = false
			return nil
		})
	}
	return nil
}

// sendSave runs outside saveMu. A remote rename is conditional and refuses
// collisions. Overwrites instead update the observed destination by ID.
// Never delete a destination or retry a rename as an unconditional replace.
func (u *UploadManager) sendSave(r *saveRevision, s *UploadSession) error {
	return u.sendSaveContext(u.shutdownContext, r, s)
}
func (u *UploadManager) sendSaveContext(ctx context.Context, r *saveRevision, s *UploadSession) error {
	m := r.Move
	if m != nil && !isLocalID(s.ID) && (m.ReplacedID == "" || s.ID == r.Entry.ID) {
		if s.BaseETag == "" || s.BaseETag == "*" {
			return errors.New("pending rename requires a remote revision")
		}
		path := "/me/drive/items/" + url.PathEscape(s.ID)
		patch, err := json.Marshal(graph.DriveItem{Name: s.Name, Parent: &graph.DriveItemParent{ID: s.ParentID}, ConflictBehavior: "fail"})
		if err != nil {
			return err
		}
		body, err := graph.PatchWithContext(ctx, path, u.auth, bytes.NewReader(patch), graph.MatchRevision(s.BaseETag))
		ambiguous := err != nil
		if ambiguous {
			// A lost response can mean the server applied the move. Never infer
			// success from the name alone or from a cached directory listing.
			body, err = graph.RequestWithContext(ctx, path, u.auth, "GET", nil)
			if err != nil {
				return err
			}
		}
		var item graph.DriveItem
		if json.Unmarshal(body, &item) != nil || item.ID != s.ID || item.Name != s.Name || item.Parent == nil || item.Parent.ID != s.ParentID || item.ETag == "" {
			return errors.New("pending rename could not be verified")
		}
		if ambiguous && !m.MoveOnly {
			// A matching name alone cannot authorize an overwrite with a new ETag.
			if item.File == nil || item.Size != s.Size || item.File.Hashes.QuickXorHash != s.QuickXORHash {
				return graph.ErrRevisionConflict
			}
			s.ETag = item.ETag
			return nil
		}
		if m.MoveOnly {
			s.ETag = item.ETag
			return nil
		}
		s.BaseETag = item.ETag
	}
	if err := s.UploadWithContext(ctx, u.auth, nil); err != nil {
		return err
	}
	if m != nil && m.SourceID != "" && m.SourceID != s.ID {
		if m.SourceETag == "" || m.SourceETag == "*" {
			return errors.New("pending temporary file cleanup requires a remote revision")
		}
		_, err := graph.RequestWithContext(ctx, "/me/drive/items/"+url.PathEscape(m.SourceID), u.auth, "DELETE", nil, graph.MatchRevision(m.SourceETag))
		return err
	}
	return nil
}
