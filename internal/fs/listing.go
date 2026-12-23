package fs

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/auriora/onemount/internal/graph"
	"github.com/auriora/onemount/internal/metadata"
)

// listedChild reads a directory observation without pinning an unused file
// in the kernel node index. A live inode always owns its current revision.
func (f *Filesystem) listedChild(id string) (*Inode, error) {
	if v, ok := f.metadata.Load(id); ok {
		return v.(*Inode), nil
	}
	if f.metadataStore == nil {
		return f.GetID(id), nil
	}
	entry, err := f.metadataStore.Get(context.Background(), id)
	if err != nil {
		return nil, err
	}
	if entry.State == metadata.ItemStateDeleted {
		return nil, nil
	}
	if entry.ItemType != metadata.ItemKindFile || entry.PendingRemote || entry.Virtual || entry.State != metadata.ItemStateGhost {
		return f.GetID(id), nil
	}
	return f.inodeFromMetadataEntry(entry), nil
}

// resolveListedChild binds a snapshot to its authoritative node before use.
func (f *Filesystem) resolveListedChild(child *Inode) (*Inode, error) {
	if child.NodeID() != 0 {
		return child, nil
	}
	node := f.GetID(child.ID())
	if node == nil {
		return nil, errors.New("listed child is no longer available")
	}
	return node, nil
}

// listedChildren decodes large directories in bounded stripes. Workers never
// share a writable map or hold a database transaction while resolving nodes.
func (f *Filesystem) listedChildren(ids []string) (map[string]*Inode, error) {
	const (
		minStripe  = 128
		maxWorkers = 6
	)
	nodes := make([]*Inode, len(ids))
	workers := 1 + len(ids)/minStripe
	if workers > maxWorkers {
		workers = maxWorkers
	}
	var wg sync.WaitGroup
	var failures [maxWorkers]error
	for stripe := 0; stripe < workers; stripe++ {
		read := func() {
			for i := stripe; i < len(ids); i += workers {
				node, err := f.listedChild(ids[i])
				if err != nil {
					failures[stripe] = err
					return
				}
				nodes[i] = node
			}
		}
		if stripe == workers-1 {
			read()
		} else {
			wg.Add(1)
			go func() { defer wg.Done(); read() }()
		}
	}
	wg.Wait()
	for _, err := range failures {
		if err != nil {
			return nil, err
		}
	}
	children := make(map[string]*Inode, len(nodes))
	for _, child := range nodes {
		if child != nil {
			children[strings.ToLower(child.Name())] = child
		}
	}
	return children, nil
}

// refreshListing keeps clean, unreferenced files in the metadata store.
// Directories and previously opened or modified nodes retain their identities.
func (f *Filesystem) refreshListing(ctx context.Context, items []*graph.DriveItem) ([]*Inode, error) {
	const batchSize = 64
	rows := make([]*Inode, 0, len(items))
	for len(items) != 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		n := len(items)
		if n > batchSize {
			n = batchSize
		}
		batch := items[:n]
		items = items[n:]
		cold, err := f.saveListingBatch(ctx, batch)
		if err != nil {
			return nil, err
		}
		for i, item := range batch {
			if item == nil || strings.EqualFold(item.Name, xdgVolumeInfoName) {
				continue
			}
			child := cold[i]
			if child == nil {
				child = f.refreshRemoteChild(item)
			}
			if child != nil {
				rows = append(rows, child)
			}
		}
	}
	return rows, nil
}

// saveListingBatch serializes the check and commit with saves and with
// first lookup. No Graph calls run while either lock is held.
func (f *Filesystem) saveListingBatch(ctx context.Context, items []*graph.DriveItem) ([]*Inode, error) {
	nodes := make([]*Inode, len(items))
	store, ok := f.metadataStore.(*metadata.BoltStore)
	if !ok {
		return nodes, nil
	}
	f.saveMu.Lock()
	defer f.saveMu.Unlock()
	f.listingMu.Lock()
	defer f.listingMu.Unlock()
	entries := make([]*metadata.Entry, 0, len(items))
	now := time.Now().UTC()
	for i, item := range items {
		if item == nil || item.File == nil || item.IsDir() || isLocalID(item.ID) || strings.EqualFold(item.Name, xdgVolumeInfoName) {
			continue
		}
		if _, live := f.metadata.Load(item.ID); live || f.saveForRemote(item.ID) != nil || f.isChildPendingRemote(item.ID) || f.content.IsOpen(item.ID) {
			continue
		}
		node := NewInodeDriveItem(item)
		entries = append(entries, f.metadataEntryFromInode(item.ID, node, now))
		nodes[i] = node
	}
	return nodes, store.SaveBatch(ctx, entries)
}

// lookupPackedChild avoids decoding all siblings on every stat. Complete
// remote snapshots are packed in folded name order. Mutations unpack them.
// Fall back to the full listing on misses, stale data or save overlays.
func (f *Filesystem) lookupPackedChild(parentID, name string) *Inode {
	if f.metadataStore == nil {
		return nil
	}
	value, ok := f.metadata.Load(parentID)
	if !ok {
		return nil
	}
	parent := value.(*Inode)
	parent.mu.RLock()
	packed := parent.packedIDs
	parent.mu.RUnlock()
	if packed == "" || !f.isCacheFresh(parentID) {
		return nil
	}
	hasSave := false
	// An ordinary pending edit only overlays its own directory. A move
	// can also hide a source or replacement, so retain the full lookup.
	f.saveHeads.Range(func(_, value any) bool {
		r := value.(*saveRevision)
		hasSave = r.Move != nil || r.Entry.ParentID == parentID
		return !hasSave
	})
	if hasSave {
		return nil
	}
	ids := strings.Split(packed, "\x00")
	key := strings.ToLower(name)
	var node *Inode
	sort.Search(len(ids), func(i int) bool {
		child, err := f.listedChild(ids[i])
		if err != nil || child == nil {
			return true
		}
		folded := strings.ToLower(child.Name())
		if folded == key {
			node = child
		}
		return folded >= key
	})
	if node == nil || node.ParentID() != parentID || !strings.EqualFold(node.Name(), name) {
		return nil
	}
	parent.mu.RLock()
	unchanged := parent.packedIDs == packed
	parent.mu.RUnlock()
	if !unchanged {
		return nil
	}
	return node
}

func (f *Filesystem) allocateNodeIDLocked(id string) uint64 {
	f.lastNodeID++
	f.inodes = append(f.inodes, id)
	return f.lastNodeID
}

// lookupAttributes gives Linux a stable number for stat without keeping a
// full inode. InsertNodeID consumes the reservation on first real use.
func (f *Filesystem) lookupAttributes(parentID, name string) *Inode {
	child := f.lookupPackedChild(parentID, name)
	if child == nil || child.NodeID() != 0 {
		return child
	}
	id := child.ID()
	f.saveMu.Lock()
	defer f.saveMu.Unlock()
	f.listingMu.Lock()
	defer f.listingMu.Unlock()
	if _, live := f.metadata.Load(id); live || f.saveForRemote(id) != nil {
		return nil
	}
	entry, err := f.metadataStore.Get(context.Background(), id)
	if err != nil || entry.State != metadata.ItemStateGhost || entry.ParentID != parentID || !strings.EqualFold(entry.Name, name) {
		return nil
	}
	f.Lock()
	if f.lookupIDs == nil {
		f.lookupIDs = make(map[string]uint64)
	}
	nodeID := f.lookupIDs[id]
	if nodeID == 0 {
		nodeID = f.allocateNodeIDLocked(id)
		f.lookupIDs[id] = nodeID
	}
	f.Unlock()
	child = f.inodeFromMetadataEntry(entry)
	child.SetNodeID(nodeID)
	return child
}

// A repeated getattr after the kernel attribute timeout can also use the
// stored observation. Mutating operations always resolve the live inode.
func (f *Filesystem) attributeNode(nodeID uint64) *Inode {
	f.RLock()
	var id string
	if nodeID > 0 && nodeID <= uint64(len(f.inodes)) {
		candidate := f.inodes[nodeID-1]
		if f.lookupIDs[candidate] == nodeID {
			id = candidate
		}
	}
	f.RUnlock()
	if id != "" {
		child, err := f.listedChild(id)
		if err == nil && child != nil {
			child.SetNodeID(nodeID)
			return child
		}
	}
	return f.GetNodeID(nodeID)
}
