package metadata

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	bolt "go.etcd.io/bbolt"
)

func TestUT_Metadata_BoltStoreSaveAndGet(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "metadata.db")
	db, err := bolt.Open(dbPath, 0600, &bolt.Options{Timeout: time.Second})
	if err != nil {
		t.Fatalf("open bolt: %v", err)
	}
	defer db.Close()

	if err := db.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists([]byte("metadata_v2"))
		return err
	}); err != nil {
		t.Fatalf("create bucket: %v", err)
	}

	store, err := NewBoltStore(db, []byte("metadata_v2"))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}

	candidate := &Entry{ID: "batch", Name: "batch", State: ItemStateGhost}
	if err := store.SaveBatch(context.Background(), []*Entry{candidate, nil}); err == nil {
		t.Fatal("accepted invalid batch")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := store.SaveBatch(ctx, []*Entry{candidate}); err != context.Canceled {
		t.Fatalf("cancelled batch: %v", err)
	}
	if _, err := store.Get(context.Background(), candidate.ID); err != ErrNotFound {
		t.Fatalf("failed batch exposed an entry: %v", err)
	}

	entry := &Entry{
		ID:    "item-1",
		Name:  "file.txt",
		State: ItemStateHydrated,
	}
	if err := store.Save(context.Background(), entry); err != nil {
		t.Fatalf("save: %v", err)
	}

	got, err := store.Get(context.Background(), "item-1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Name != entry.Name || got.State != ItemStateHydrated {
		t.Fatalf("unexpected entry: %+v", got)
	}
	if got.CreatedAt.IsZero() || got.UpdatedAt.IsZero() {
		t.Fatalf("expected timestamps to be set")
	}
}

func TestUT_Metadata_BoltStoreUpdate(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "metadata.db")
	db, err := bolt.Open(dbPath, 0600, &bolt.Options{Timeout: time.Second})
	if err != nil {
		t.Fatalf("open bolt: %v", err)
	}
	defer db.Close()
	if err := db.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists([]byte("metadata_v2"))
		return err
	}); err != nil {
		t.Fatalf("create bucket: %v", err)
	}
	store, err := NewBoltStore(db, []byte("metadata_v2"))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}

	entry := &Entry{
		ID:    "item-2",
		Name:  "notes.docx",
		State: ItemStateGhost,
	}
	if err := store.Save(context.Background(), entry); err != nil {
		t.Fatalf("save: %v", err)
	}

	updated, err := store.Update(context.Background(), "item-2", func(e *Entry) error {
		e.State = ItemStateHydrated
		return nil
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.State != ItemStateHydrated {
		t.Fatalf("expected hydrated state, got %s", updated.State)
	}
}
