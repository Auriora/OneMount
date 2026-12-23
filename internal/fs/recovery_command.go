package fs

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/auriora/onemount/internal/metadata"
	bolt "go.etcd.io/bbolt"
)

const recoveryUsage = "usage: onemount recover CACHE ACCOUNT list | export GENERATION NEWFILE | export-remote GENERATION NEWFILE | retry GENERATION | restore GENERATION | local GENERATION | remote GENERATION | merge GENERATION FILE"

// RecoveryCommand excludes active writers and opens inspections read-only.
// Never mount, refresh credentials, or contact the service from this path.
func RecoveryCommand(args []string, out io.Writer) error {
	if len(args) < 3 || args[1] == "" {
		return fmt.Errorf("%s", recoveryUsage)
	}
	dir, account, action := args[0], args[1], args[2]
	path := filepath.Join(dir, "onemount.db")
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
		return fmt.Errorf("recovery requires an owner-only database")
	}
	readOnly := action == "list" || action == "export" || action == "export-remote"
	db, err := bolt.Open(path, 0600, &bolt.Options{ReadOnly: readOnly, Timeout: 250 * time.Millisecond})
	if err != nil {
		return fmt.Errorf("stop the affected mount before recovery: %w", err)
	}
	defer db.Close()
	f := &Filesystem{db: db}
	if action == "list" && len(args) == 3 {
		return db.View(func(tx *bolt.Tx) error { return listRecovery(tx, account, out) })
	}
	if len(args) < 4 {
		return fmt.Errorf("%s", recoveryUsage)
	}
	generation, err := strconv.ParseUint(args[3], 10, 64)
	if err != nil || generation == 0 {
		return fmt.Errorf("invalid generation")
	}
	var file string
	switch action {
	case "export", "export-remote", "merge":
		if len(args) != 5 {
			return fmt.Errorf("%s", recoveryUsage)
		}
		file = args[4]
	case "local", "remote", "retry", "restore":
		if len(args) != 4 {
			return fmt.Errorf("%s", recoveryUsage)
		}
	default:
		return fmt.Errorf("%s", recoveryUsage)
	}
	if !readOnly {
		if err := db.View(checkRecoverySchema); err != nil {
			return err
		}
	}
	run := db.Update
	if readOnly {
		run = db.View
	}
	return run(func(tx *bolt.Tx) error {
		b := tx.Bucket(saveBucket)
		if b == nil {
			return fmt.Errorf("no saved revisions")
		}
		var selected *saveRevision
		source := b
		if action == "restore" {
			source = tx.Bucket(historyBucket)
		}
		if source == nil {
			return fmt.Errorf("history unavailable")
		}
		err := source.ForEach(func(key, data []byte) error {
			var r saveRevision
			if json.Unmarshal(data, &r) != nil {
				return fmt.Errorf("invalid revision")
			}
			if !validSaveName(r.Entry.ID) || (action != "restore" && string(key) != r.Entry.ID) {
				return fmt.Errorf("invalid item binding")
			}
			if r.Generation == generation && strings.EqualFold(r.Account, account) {
				if selected != nil {
					return fmt.Errorf("ambiguous revision")
				}
				selected = &r
			}
			return nil
		})
		if err != nil {
			return err
		}
		if selected == nil {
			return fmt.Errorf("no matching account and generation")
		}
		r := selected
		id := []byte(r.Entry.ID)
		if action == "retry" {
			if r.Recovery.InFlight && r.Conflict == "" {
				return fmt.Errorf("restart to reconcile interrupted publication before retry")
			}
			if r.Conflict != "" && (r.RemoteCopy != nil || !r.Recovery.Failed) {
				return fmt.Errorf("resolve conflict before retry")
			}
			if r.Recovery.Reason == "throttled" && time.Now().Before(r.Recovery.After) {
				return fmt.Errorf("server retry delay still active")
			}
			r.Recovery.Failed = false
			r.Recovery.Attempts = 0
			r.Recovery.After = time.Time{}
			r.Recovery.Reason = ""
			return putRevision(b, id, r)
		}
		if action == "export-remote" || action == "remote" {
			if r.RemoteCopy == nil {
				return fmt.Errorf("remote conflict copy unavailable")
			}
			r.Snapshot, r.Entry.ContentHash, r.Entry.Size = r.RemoteCopy.Snapshot, r.RemoteCopy.Hash, r.RemoteCopy.Size
		}
		if !validSaveName(r.Snapshot) || !strings.HasPrefix(r.Snapshot, "revision-") {
			return fmt.Errorf("no content snapshot")
		}
		path := filepath.Join(f.saveDir(), r.Snapshot)
		if action == "export" || action == "export-remote" {
			return f.exportSave(path, file, r)
		}
		if action == "restore" {
			if b.Get(id) != nil {
				return fmt.Errorf("pending work blocks history restore")
			}
			receipts := tx.Bucket(confirmedBucket)
			var latest saveRevision
			if receipts == nil || json.Unmarshal(receipts.Get(id), &latest) != nil || !strings.EqualFold(latest.Account, account) {
				return fmt.Errorf("missing current receipt")
			}
			if err := b.ForEach(func(_, data []byte) error {
				var other saveRevision
				if json.Unmarshal(data, &other) != nil || other.Entry.RemoteID == latest.Entry.ID || (other.Entry.ParentID == latest.Entry.ParentID && strings.EqualFold(other.Entry.Name, latest.Entry.Name)) {
					return fmt.Errorf("unresolved replacement blocks history restore")
				}
				return nil
			}); err != nil {
				return err
			}
			r.Entry.ETag = latest.Entry.ETag
			r.Entry.Name = latest.Entry.Name
			r.Entry.ParentID = latest.Entry.ParentID
		} else {
			if r.Conflict == "" || r.RemoteCopy == nil || r.RemoteCopy.ETag == "" || (r.Move != nil && r.Move.ReplacedID == "") {
				return fmt.Errorf("unverified conflict, export both versions first")
			}
			r.Entry.ETag = r.RemoteCopy.ETag
			if action == "merge" {
				path = file
			}
		}
		if info, err := os.Lstat(path); err != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("expected a regular revision file")
		}
		name, hash, size, err := f.streamCopy(path, f.saveDir(), true)
		if err != nil {
			return err
		}
		if action != "merge" && (hash != r.Entry.ContentHash || size != r.Entry.Size) {
			os.Remove(filepath.Join(f.saveDir(), name))
			return fmt.Errorf("damaged revision")
		}
		r.Entry.ContentHash, r.Entry.Size, r.Entry.State = hash, size, metadata.ItemStateDirtyLocal
		r.Snapshot = name
		r.Generation, err = b.NextSequence()
		if err != nil {
			return err
		}
		r.Edit++
		r.Recovery = recoveryState{}
		r.Conflict = ""
		r.RemoteCopy = nil
		return putRevision(b, id, r)
	})
}

func (f *Filesystem) exportSave(src, dst string, r *saveRevision) error {
	if info, err := os.Lstat(src); err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("expected a regular snapshot")
	}
	dir := filepath.Dir(dst)
	name, hash, size, err := f.streamCopy(src, dir, false)
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, name)
	defer os.Remove(tmp)
	if hash != r.Entry.ContentHash || size != r.Entry.Size {
		return fmt.Errorf("damaged revision")
	}
	if err = os.Link(tmp, dst); err != nil {
		return err
	}
	return syncDirectory(dir)
}

func listRecovery(tx *bolt.Tx, account string, out io.Writer) error {
	for _, group := range []struct {
		bucket []byte
		state  string
	}{{saveBucket, "pending"}, {confirmedBucket, "confirmed"}, {historyBucket, "history"}} {
		b := tx.Bucket(group.bucket)
		if b == nil {
			continue
		}
		err := b.ForEach(func(_, v []byte) error {
			var r saveRevision
			if json.Unmarshal(v, &r) != nil {
				return fmt.Errorf("invalid revision")
			}
			if !strings.EqualFold(r.Account, account) {
				return fmt.Errorf("account mismatch")
			}
			state := group.state
			if r.Recovery.Offline {
				state = "offline"
			}
			if r.Recovery.InFlight {
				state = "interrupted"
			}
			if r.Recovery.Failed {
				state = "failed"
			}
			if r.Conflict != "" {
				state = "conflict"
			}
			copyName := ""
			if r.RemoteCopy != nil {
				copyName = r.RemoteCopy.Name
			}
			_, err := fmt.Fprintf(out, "%d\t%s\t%q\t%s\t%q\n", r.Generation, state, r.Entry.Name, r.Recovery.Reason, copyName)
			return err
		})
		if err != nil {
			return err
		}
	}
	for _, bucket := range [][]byte{bucketUploads, quarantineBucket} {
		if legacy := tx.Bucket(bucket); legacy != nil && legacy.Stats().KeyN > 0 {
			_, err := fmt.Fprintf(out, "legacy records requiring review: %d\n", legacy.Stats().KeyN)
			if err != nil {
				return err
			}
		}
	}
	return nil
}
