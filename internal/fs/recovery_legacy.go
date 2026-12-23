package fs

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	bolt "go.etcd.io/bbolt"
)

var quarantineBucket = []byte("legacy-recovery-v1")

// Older checkpoints have neither an account binding nor a journal
// generation. They cannot safely authorize write, resume or cancellation.
// Preserve the original serialized value even if it cannot be decoded.
type legacyRecord struct {
	Original []byte
	Snapshot string
}

func (f *Filesystem) quarantineLegacy() error {
	return f.db.Update(func(tx *bolt.Tx) error {
		old := tx.Bucket(bucketUploads)
		if old == nil {
			return nil
		}
		dest, err := tx.CreateBucketIfNotExists(quarantineBucket)
		if err != nil {
			return err
		}
		err = old.ForEach(func(k, v []byte) error {
			record := legacyRecord{Original: v}
			var s UploadSession
			if json.Unmarshal(v, &s) == nil && s.ID == string(k) && validSaveName(s.ID) && s.ContentPath != "" {
				// Never follow an arbitrary legacy path. Only pin verified private bytes.
				path := f.content.contentPath(s.ID)
				if filepath.Clean(s.ContentPath) == filepath.Clean(path) {
					if info, err := os.Lstat(path); err == nil && info.Mode().IsRegular() {
						if err := os.MkdirAll(f.saveDir(), 0700); err != nil {
							return err
						}
						name, hash, size, err := f.streamCopy(path, f.saveDir(), true)
						if err != nil {
							return err
						}
						record.Snapshot = name
						if size != s.Size || hash != s.QuickXORHash {
							f.MarkFileError(s.ID, fmt.Errorf("legacy bytes require review"))
						}
					}
				}
			}
			key, err := dest.NextSequence()
			if err != nil {
				return err
			}
			data, err := json.Marshal(record)
			if err != nil {
				return err
			}
			return dest.Put(generationKey(key), data)
		})
		if err != nil {
			return err
		}
		return tx.DeleteBucket(bucketUploads)
	})
}
