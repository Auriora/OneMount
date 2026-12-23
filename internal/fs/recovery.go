package fs

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	omerrors "github.com/auriora/onemount/internal/errors"
	"github.com/auriora/onemount/internal/graph"
	bolt "go.etcd.io/bbolt"
)

type recoveryState struct {
	InFlight bool
	Offline  bool
	Attempts int
	Failed   bool
	Reason   string
	After    time.Time
	// A checkpoint is private to this immutable generation. Never log the URL.
	URL     string
	Expires time.Time
	Offset  uint64
}

type conflictCopy struct {
	Name, Snapshot, ETag, Hash string
	Size                       uint64
}

// Caller holds saveMu. Never publish a stale worker's state over a later edit.
func (f *Filesystem) replaceHead(next *saveRevision) error {
	id := next.Entry.ID
	err := f.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(saveBucket)
		var old saveRevision
		if b == nil || json.Unmarshal(b.Get([]byte(id)), &old) != nil || old.Generation != next.Generation || old.Account != next.Account {
			return fmt.Errorf("save generation changed")
		}
		return putRevision(b, []byte(id), next)
	})
	if err == nil {
		f.saveHeads.Store(id, next)
	}
	return err
}
func putRevision(b *bolt.Bucket, k []byte, r *saveRevision) error {
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return b.Put(k, data)
}

func (f *Filesystem) checkpointSave(sent *saveRevision, s *UploadSession) error {
	f.saveMu.Lock()
	defer f.saveMu.Unlock()
	r := f.pendingSave(sent.Entry.ID)
	if r == nil || r.Generation != sent.Generation {
		return nil
	}
	if r.Conflict != "" {
		return graph.ErrRevisionConflict
	}
	next := *r
	next.Recovery.URL = s.UploadURL
	next.Recovery.Expires = s.ExpirationDateTime
	next.Recovery.Offset = s.BytesUploaded
	return f.replaceHead(&next)
}

func (f *Filesystem) failSave(head *saveRevision, cause error) {
	next := *head
	state := &next.Recovery
	state.InFlight = false
	if state.Attempts < 3 {
		state.Attempts++
	}
	state.Reason = "transport"
	delay := time.Second << min(int64(state.Attempts-1), 6)
	var response *graph.SaveError
	switch {
	case errors.Is(cause, errStalled):
		state.Reason = "stalled"
		state.Failed = true
	case errors.As(cause, &response):
		switch response.Status {
		case 401:
			state.Reason = "authentication"
			state.Failed = true
		case 429:
			state.Reason = "throttled"
		case 404, 410:
			state.Reason = "expired session"
			state.URL = ""
			state.Offset = 0
		default:
			if response.Status >= 500 {
				state.Reason = "service"
			} else {
				state.Reason = "rejected"
				state.Failed = true
			}
		}
		delay = max(delay, response.Delay)
	case omerrors.IsAuthError(cause):
		state.Reason = "authentication"
		state.Failed = true
	}
	if state.Reason == "authentication" {
		f.recoveryAuthPaused = true
	}
	state.Failed = state.Failed || state.Attempts >= 3
	state.After = time.Now().Add(delay)
	if err := f.replaceHead(&next); err != nil {
		// The last committed lease still protects the bytes. Stop retrying
		// in memory too while the database cannot record a safe retry time.
		next.Recovery.Failed = true
		f.saveHeads.Store(head.Entry.ID, &next)
		f.MarkFileError(head.Entry.ID, err)
		return
	}
	f.restoreStatus(&next)
}
