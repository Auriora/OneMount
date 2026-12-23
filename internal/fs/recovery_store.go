package fs

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	bolt "go.etcd.io/bbolt"
)

var (
	confirmedBucket = []byte("save-confirmed-v1")
	historyBucket   = []byte("save-history-v1")
)

func generationKey(g uint64) []byte {
	var key [8]byte
	binary.BigEndian.PutUint64(key[:], g)
	return key[:]
}

// The receipt, history ownership transfer and retirement of the pending
// record commit together. Only names returned after commit may be unlinked.
func recordConfirmation(tx *bolt.Tx, r saveRevision, remoteID string, discard *[]string) error {
	receipts, err := tx.CreateBucketIfNotExists(confirmedBucket)
	if err != nil {
		return err
	}
	r.Entry.ID = remoteID
	r.Entry.RemoteID = remoteID
	r.Recovery = recoveryState{}
	r.Move = nil
	r.RemoteCopy = nil
	snapshot := r.Snapshot
	r.Snapshot = ""
	if err = putRevision(receipts, []byte(remoteID), &r); err != nil {
		return err
	}
	if snapshot == "" {
		return nil
	}
	quota, parseErr := strconv.ParseUint(os.Getenv("ONEMOUNT_HISTORY_BYTES"), 10, 63)
	if parseErr != nil {
		quota = 0
	}
	if quota == 0 || r.Entry.Size > quota {
		*discard = append(*discard, snapshot)
		return nil
	}
	history, err := tx.CreateBucketIfNotExists(historyBucket)
	if err != nil {
		return err
	}
	r.Snapshot = snapshot
	if err = putRevision(history, generationKey(r.Generation), &r); err != nil {
		return err
	}
	// Newest generations have priority. Charge even empty snapshots one byte.
	remaining := quota
	var drop [][]byte
	cursor := history.Cursor()
	for k, v := cursor.Last(); k != nil; k, v = cursor.Prev() {
		var old saveRevision
		if json.Unmarshal(v, &old) != nil || !strings.EqualFold(old.Account, r.Account) || !validSaveName(old.Snapshot) || !strings.HasPrefix(old.Snapshot, "revision-") {
			return fmt.Errorf("invalid history record")
		}
		size := old.Entry.Size
		if size == 0 {
			size = 1
		}
		if size <= remaining {
			remaining -= size
			continue
		}
		drop = append(drop, append([]byte(nil), k...))
		*discard = append(*discard, old.Snapshot)
	}
	for _, k := range drop {
		if err := history.Delete(k); err != nil {
			return err
		}
	}
	return nil
}

func (f *Filesystem) discardConfirmed(names []string) error {
	for _, name := range names {
		if err := os.Remove(filepath.Join(f.saveDir(), name)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

// A newer journal may contain the only recoverable copy. An older reader
// must not mount it writable or interpret unknown fields as an empty queue.
func checkRecoverySchema(tx *bolt.Tx) error {
	return tx.ForEach(func(name []byte, _ *bolt.Bucket) error {
		for _, known := range [][]byte{saveBucket, confirmedBucket, historyBucket, quarantineBucket} {
			prefix, _, _ := strings.Cut(string(known), "-v1")
			if strings.HasPrefix(string(name), prefix+"-v") && string(name) != string(known) {
				return fmt.Errorf("unsupported recovery journal version, preserve this cache")
			}
		}
		return nil
	})
}
