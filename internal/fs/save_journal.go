package fs

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/auriora/onemount/internal/graph"
	"github.com/auriora/onemount/internal/metadata"
	"github.com/auriora/onemount/internal/quickxorhash"
	bolt "go.etcd.io/bbolt"
)

// The mount's database and its sibling snapshot directory form one journal.
// Only a committed head authorizes replay. Staging files never do.
var saveBucket = []byte("save-heads-v1")

type saveRevision struct {
	Recovery   recoveryState
	RemoteCopy *conflictCopy
	Conflict   string
	Move       *saveMove
	Entry      metadata.Entry
	Account    string
	Generation uint64
	Edit       uint64
	Snapshot   string
}

func (f *Filesystem) saveDir() string {
	return filepath.Join(filepath.Dir(f.db.Path()), "saved-revisions")
}
func (f *Filesystem) pendingSave(id string) *saveRevision {
	v, ok := f.saveHeads.Load(id)
	if !ok {
		return nil
	}
	return v.(*saveRevision)
}
func (f *Filesystem) saveBoundary(point string) error {
	if h := f.testHooks; h != nil && h.SaveBoundary != nil {
		return h.SaveBoundary(point)
	}
	return nil
}

func syncDirectory(path string) error {
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

// streamCopy never buffers a document in memory. Publish only after the
// complete file has reached disk, then sync the directory containing the name.
func (f *Filesystem) streamCopy(source, dir string, stage bool) (string, string, uint64, error) {
	src, err := os.Open(source)
	if err != nil {
		return "", "", 0, err
	}
	defer src.Close()
	info, err := src.Stat()
	if err != nil {
		return "", "", 0, err
	}
	disk, err := f.reserveDisk(uint64(info.Size()))
	if err != nil {
		return "", "", 0, err
	}
	defer disk()
	if f.pressure != nil {
		release, err := f.pressure.acquire(f.ctx, 64<<10, true)
		if err != nil {
			return "", "", 0, err
		}
		defer release()
	}
	tmp, err := os.CreateTemp(dir, ".stage-")
	if err != nil {
		return "", "", 0, err
	}
	keepTemp := false
	defer func() {
		if !keepTemp {
			_ = os.Remove(tmp.Name())
		}
	}()
	hash := quickxorhash.New()
	n, err := io.Copy(io.MultiWriter(tmp, hash), src)
	if err == nil && stage {
		err = f.saveBoundary("copy")
	}
	if err == nil {
		err = tmp.Sync()
	}
	if e := tmp.Close(); err == nil {
		err = e
	}
	if err == nil && stage {
		err = f.saveBoundary("file-sync")
	}
	if err != nil {
		return "", "", 0, err
	}
	if !stage {
		// Recovery verifies this private copy before replacing the working file.
		keepTemp = true
		return filepath.Base(tmp.Name()), base64.StdEncoding.EncodeToString(hash.Sum(nil)), uint64(n), nil
	}
	target := "revision-" + strings.TrimPrefix(filepath.Base(tmp.Name()), ".stage-")
	path := filepath.Join(dir, target)
	if err = os.Link(tmp.Name(), path); err != nil {
		return "", "", 0, err
	}
	if err = f.saveBoundary("publish"); err == nil {
		err = syncDirectory(dir)
	}
	if err == nil {
		err = f.saveBoundary("directory-sync")
	}
	if err != nil {
		_ = os.Remove(path)
	}
	return target, base64.StdEncoding.EncodeToString(hash.Sum(nil)), uint64(n), err
}

func (f *Filesystem) stageSave(inode *Inode) (*saveRevision, error) {
	dir := f.saveDir()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	if err := syncDirectory(filepath.Dir(dir)); err != nil {
		return nil, err
	}
	id := inode.ID()
	entry := f.metadataEntryFromInode(id, inode, time.Now().UTC())
	name, hash, size, err := f.streamCopy(f.content.contentPath(id), dir, true)
	if err != nil {
		return nil, err
	}
	entry.ContentHash, entry.Size, entry.State = hash, size, metadata.ItemStateDirtyLocal
	return &saveRevision{Entry: *entry, Account: f.auth.Account, Snapshot: name, Edit: inode.editVersion}, nil
}

// saveMu orders publication against writers and completion. bbolt syncs
// both data and meta pages before Update returns.
func (f *Filesystem) publishSave(r *saveRevision) error {
	id := r.Entry.ID
	if reason, ok := f.saveConflicts.Load(id); ok {
		r.Conflict = reason.(string)
	}
	if old := f.pendingSave(id); old != nil && old.Conflict != "" {
		r.Conflict = old.Conflict
		r.RemoteCopy = old.RemoteCopy
	}
	if r.Conflict != "" {
		r.Entry.State = metadata.ItemStateConflict
	}
	err := f.db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists(saveBucket)
		if err != nil {
			return err
		}
		if r.Generation, err = b.NextSequence(); err != nil {
			return err
		}
		if err = f.saveBoundary("serialize"); err != nil {
			return err
		}
		data, err := json.Marshal(r)
		if err != nil {
			return err
		}
		if err = b.Put([]byte(id), data); err != nil {
			return err
		}
		if r.Move != nil && r.Move.ReplacedID != "" {
			if err = b.Delete([]byte(r.Move.ReplacedID)); err != nil {
				return err
			}
		}
		// Retire any legacy checkpoint atomically with its replacement.
		if legacy := tx.Bucket(bucketUploads); legacy != nil {
			if err := legacy.Delete([]byte(id)); err != nil {
				return err
			}
			if r.Move != nil && r.Move.ReplacedID != "" {
				if err := legacy.Delete([]byte(r.Move.ReplacedID)); err != nil {
					return err
				}
			}
		}
		return f.saveBoundary("transaction")
	})
	if err != nil {
		return err
	}
	if r.Move != nil && r.Move.ReplacedID != "" {
		f.saveHeads.Delete(r.Move.ReplacedID)
	}
	f.saveHeads.Store(id, r)
	f.saveConflicts.Delete(id)
	return f.saveBoundary("commit")
}

func (f *Filesystem) commitSave(inode *Inode) error {
	id := inode.ID()
	if head := f.pendingSave(id); head != nil && head.Edit == inode.editVersion {
		return nil
	}
	previous := f.pendingSave(id)
	r, err := f.stageSave(inode)
	if err != nil {
		return err
	}
	r.Recovery.Offline = f.IsOffline()
	if previous != nil {
		if previous.Move != nil {
			move := *previous.Move
			move.MoveOnly = false
			r.Move = &move
		}
		r.Entry.RemoteID = previous.Entry.RemoteID
		r.Entry.ETag = previous.Entry.ETag
	}
	if err = f.publishSave(r); err != nil {
		if f.pendingSave(id) != r {
			_ = os.Remove(filepath.Join(f.saveDir(), r.Snapshot))
		}
		return err
	}
	if previous != nil && previous.Snapshot != "" {
		active := f.activeSaves[id]
		if active == nil || active.Generation != previous.Generation {
			_ = os.Remove(filepath.Join(f.saveDir(), previous.Snapshot))
		}
	}
	inode.mu.Lock()
	inode.DriveItem.Size = r.Entry.Size
	inode.DriveItem.File = &graph.File{Hashes: graph.Hashes{QuickXorHash: r.Entry.ContentHash}}
	inode.mu.Unlock()
	f.persistMetadataEntry(id, inode)
	f.restoreStatus(r)
	return nil
}

func validSaveName(name string) bool {
	return name != "" && name != "." && name != ".." && filepath.Base(name) == name && !filepath.IsAbs(name)
}

func (f *Filesystem) recoverSaves() error {
	f.saveMu.Lock()
	defer f.saveMu.Unlock()
	var heads []*saveRevision
	if err := f.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(saveBucket)
		if b == nil {
			return nil
		}
		return b.ForEach(func(k, v []byte) error {
			r := new(saveRevision)
			if err := json.Unmarshal(v, r); err != nil {
				return err
			}
			if r.Move != nil && r.Move.Backup != "" && (!validSaveName(r.Move.Backup) || !strings.HasPrefix(r.Move.Backup, "revision-")) {
				return fmt.Errorf("invalid replacement backup")
			}
			if r.Entry.ID != string(k) || !validSaveName(r.Entry.ID) || (r.Move == nil || !r.Move.MoveOnly) && (!validSaveName(r.Snapshot) || !strings.HasPrefix(r.Snapshot, "revision-")) || r.Generation == 0 || r.Recovery.Attempts < 0 || r.Recovery.Attempts > 3 || !strings.EqualFold(r.Account, f.auth.Account) {
				return fmt.Errorf("invalid or foreign save record")
			}
			heads = append(heads, r)
			return nil
		})
	}); err != nil {
		return err
	}
	dir := f.saveDir()
	files, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, file := range files {
		if strings.HasPrefix(file.Name(), ".stage-") {
			if err := os.Remove(filepath.Join(dir, file.Name())); err != nil {
				return err
			}
		}
	}
	for _, r := range heads {
		id := r.Entry.ID
		if r.Move != nil && r.Move.MoveOnly {
			f.saveHeads.Store(id, r)
			f.installMove(r, f.inodeFromMetadataEntry(&r.Entry))
			f.restoreStatus(r)
			continue
		}
		// Verify a private copy before replacing any working file. Retain a
		// divergent working file for recovery after an interrupted later edit.
		tmp, hash, size, err := f.streamCopy(filepath.Join(dir, r.Snapshot), f.content.directory, false)
		if err != nil {
			return err
		}
		pending := f.content.contentPath(tmp)
		if hash != r.Entry.ContentHash || size != r.Entry.Size {
			os.Remove(pending)
			return fmt.Errorf("damaged save snapshot")
		}
		live := f.content.contentPath(id)
		if err := f.content.Close(id); err != nil {
			return err
		}
		if fd, err := os.Open(live); err == nil {
			differs := graph.QuickXORHashStream(fd) != hash
			fd.Close()
			if differs {
				if _, _, _, err = f.streamCopy(live, dir, true); err != nil {
					return err
				}
			}
		} else if !os.IsNotExist(err) {
			return err
		}
		if err = os.Rename(pending, live); err != nil {
			return err
		}
		if err = syncDirectory(f.content.directory); err != nil {
			return err
		}
		f.saveHeads.Store(id, r)
		inode := f.inodeFromMetadataEntry(&r.Entry)
		inode.editVersion = r.Edit
		if r.Move != nil {
			f.installMove(r, inode)
		} else {
			f.InsertID(id, inode)
		}
		f.persistMetadataEntry(id, inode)
		f.restoreStatus(r)
	}
	return nil
}

// An editor can explicitly unlink a newly created local file (such as
// its lock file) before reconnect. Retire the durable intent first so
// neither the uploader nor a restart can recreate the deleted name.
// The caller holds saveMu. Never cancel replacements or in-flight writes.
func (f *Filesystem) cancelLocalCreate(r *saveRevision) error {
	id := r.Entry.ID
	if !isLocalID(id) || r.Entry.RemoteID != "" || r.Move != nil || r.Conflict != "" || f.activeSaves[id] != nil {
		return syscall.EBUSY
	}
	if err := f.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(saveBucket)
		if b == nil {
			return syscall.EIO
		}
		return b.Delete([]byte(id))
	}); err != nil {
		return err
	}
	f.saveHeads.Delete(id)
	_ = os.Remove(filepath.Join(f.saveDir(), r.Snapshot))
	return nil
}
