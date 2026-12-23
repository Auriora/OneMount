package fs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/auriora/onemount/internal/graph"
	dbus "github.com/godbus/dbus/v5"
)

// The timer uses Go's monotonic clock. There is no timer for queued or
// idle revisions. A timeout cancels just the affected request.
var errStalled = errors.New("worker progress deadline exceeded")

func watchProgress(parent context.Context, stalled func()) (context.Context, func(), func()) {
	deadline, err := time.ParseDuration(os.Getenv("ONEMOUNT_STALL_TIMEOUT"))
	if err != nil || deadline <= 0 {
		deadline = 5 * time.Minute
	}
	ctx, cancel := context.WithCancelCause(parent)
	pulse := make(chan struct{}, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		timer := time.NewTimer(deadline)
		defer timer.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-pulse:
				timer.Reset(deadline)
			case <-timer.C:
				cancel(errStalled)
				stalled()
				return
			}
		}
	}()
	return ctx, func() {
		select {
		case pulse <- struct{}{}:
		default:
		}
	}, func() { cancel(nil); <-done }
}

func (f *Filesystem) reportStall(id string) {
	f.MarkFileError(id, errStalled)
	// No item identifiers, URLs or content in the diagnostic.
	if f.db != nil {
		dir := filepath.Dir(f.db.Path())
		fd, err := os.CreateTemp(dir, ".stall-")
		if err != nil {
			return
		}
		defer os.Remove(fd.Name())
		_, err = fmt.Fprintln(fd, time.Now().UTC().Format(time.RFC3339), "worker stalled, preserve cache and inspect onemount recover")
		if closeErr := fd.Close(); err == nil && closeErr == nil {
			_ = os.Rename(fd.Name(), filepath.Join(dir, "last-stall.txt"))
		}
	}
}

func (u *UploadManager) runSave(f *Filesystem, r *saveRevision, s *UploadSession) (result error) {
	ctx, pulse, stop := watchProgress(u.shutdownContext, func() { f.reportStall(r.Entry.ID) })
	defer func() {
		stop()
		if errors.Is(context.Cause(ctx), errStalled) {
			result = errStalled
		}
	}()
	s.progress = pulse
	s.checkpoint = func() error { return f.checkpointSave(r, s) }

	if u.auth == nil || !strings.EqualFold(r.Account, u.auth.Account) || u.auth.AccessToken == "" {
		return &graph.SaveError{Status: 401}
	}
	if r.Conflict != "" {
		return u.fetchConflict(ctx, f, r, s)
	}
	if r.Recovery.InFlight && !isLocalID(s.ID) {
		item, err := u.readRemote(ctx, s.ID)
		if err != nil {
			return err
		}
		if item.ETag != s.BaseETag {
			sameName := item.Name == s.Name && item.Parent != nil && item.Parent.ID == s.ParentID
			sameBytes := item.Size == s.Size && item.File.Hashes.QuickXorHash == s.QuickXORHash
			if !sameName || (!sameBytes && (r.Move == nil || !r.Move.MoveOnly)) || (r.Move != nil && r.Move.SourceID != "" && r.Move.SourceID != s.ID) {
				return graph.ErrRevisionConflict
			}
			s.ETag = item.ETag
			return nil
		}
	}
	if s.CanResume && isLocalID(s.ID) {
		s.CanResume = false
	}
	if s.CanResume {
		// Revalidate the base and accepted range. An expired or unverifiable
		// session never authorizes skipping bytes on a fresh upload.
		item, err := u.readRemote(ctx, s.ID)
		if err != nil {
			return err
		}
		if item.ETag != s.BaseETag {
			return graph.ErrRevisionConflict
		}
		if err = s.validateCheckpoint(ctx); err != nil {
			return err
		}
	}
	return u.sendSaveContext(ctx, r, s)
}

func (u *UploadManager) readRemote(ctx context.Context, id string) (*graph.DriveItem, error) {
	data, err := graph.RequestWithContext(ctx, "/me/drive/items/"+url.PathEscape(id), u.auth, "GET", nil)
	if err != nil {
		return nil, err
	}
	var item graph.DriveItem
	if json.Unmarshal(data, &item) != nil || item.ID != id || item.ETag == "" || item.ETag == "*" || item.File == nil {
		return nil, errors.New("unverified remote identity")
	}
	return &item, nil
}

func (u *UploadManager) fetchConflict(ctx context.Context, f *Filesystem, r *saveRevision, s *UploadSession) error {
	item, err := u.readRemote(ctx, s.ID)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(f.saveDir(), ".conflict-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	path := "/me/drive/items/" + url.PathEscape(s.ID) + "/content"
	for offset := uint64(0); offset < item.Size; {
		length := uint64(uploadChunkSize)
		if item.Size-offset < length {
			length = item.Size - offset
		}
		var data []byte
		data, err = graph.RequestWithContext(ctx, path, u.auth, "GET", nil, graph.MatchRevision(item.ETag), graph.ByteRange(offset, offset+length-1))
		if err != nil {
			break
		}
		if uint64(len(data)) != length {
			err = errors.New("invalid conflict range")
			break
		}
		if _, err = tmp.Write(data); err != nil {
			break
		}
		offset += length
		s.progress()
	}
	if e := tmp.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	snapshot, hash, size, err := f.streamCopy(tmp.Name(), f.saveDir(), true)
	if err != nil {
		return err
	}
	if hash != item.File.Hashes.QuickXorHash || item.Size != size {
		os.Remove(filepath.Join(f.saveDir(), snapshot))
		return errors.New("unverified conflict bytes")
	}
	ext := filepath.Ext(s.Name)
	name := strings.TrimSuffix(s.Name, ext) + " (Conflict Copy " + time.Now().UTC().Format("2006-01-02 15-04-05") + ")" + ext
	f.saveMu.Lock()
	defer f.saveMu.Unlock()
	current := f.pendingSave(r.Entry.ID)
	if current == nil || current.Generation != r.Generation || current.Conflict == "" {
		os.Remove(filepath.Join(f.saveDir(), snapshot))
		return nil
	}
	next := *current
	next.RemoteCopy = &conflictCopy{Name: name, Snapshot: snapshot, ETag: item.ETag, Size: item.Size, Hash: hash}
	next.Recovery = recoveryState{}
	if err := f.replaceHead(&next); err != nil {
		os.Remove(filepath.Join(f.saveDir(), snapshot))
		return err
	}
	return nil
}

func (f *Filesystem) warnRecovery(r *saveRevision) {
	if node := f.GetID(r.Entry.ID); node != nil {
		f.updateFileStatus(node)
	}
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" {
		return
	}
	if _, loaded := f.recoveryAlerts.LoadOrStore(r.Generation, true); loaded {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		const service = "org.freedesktop.Notifications"
		conn, err := dbus.ConnectSessionBus()
		if err != nil {
			f.recoveryAlerts.Delete(r.Generation)
			return
		}
		defer conn.Close()
		call := conn.Object(service, "/org/freedesktop/Notifications").CallWithContext(ctx, service+".Notify", 0, "OneMount", uint32(0), "dialog-warning", "OneMount needs attention", "A save is blocked. Preserve the cache, stop the affected mount and run onemount recover to list or export revisions.", []string{}, map[string]dbus.Variant{}, int32(0))
		if call.Err != nil {
			f.recoveryAlerts.Delete(r.Generation)
		}
	}()
}
