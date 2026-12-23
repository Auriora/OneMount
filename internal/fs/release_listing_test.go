package fs

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/auriora/onemount/internal/graph"
	"github.com/auriora/onemount/internal/testutil/helpers"
	"github.com/hanwen/go-fuse/v2/fuse"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

// Measure one root and ten subdirectories. Keep fixture construction out
// of the measured interval and validate every name before sampling latency.
func TestIT_FS_ReleaseListing(t *testing.T) {
	measureReleaseListing(t, true)
}

func TestIT_FS_OnDemandListing(t *testing.T) {
	measureReleaseListing(t, false)
}

func measureReleaseListing(t *testing.T, prefetch bool) {
	t.Helper()
	// Per-inode debug traces include stack walks. Measure at the normal
	// operational log level and restore the caller's setting afterwards.
	defer zerolog.SetGlobalLevel(zerolog.GlobalLevel())
	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	for _, total := range []int{100, 1000, 10000} {
		t.Run(fmt.Sprint(total), func(t *testing.T) {
			fixture := helpers.SetupMockFSTestFixture(t, "ReleaseListing", func(a *graph.Auth, path string, ttl int) (interface{}, error) { return NewFilesystem(a, path, ttl) })
			fixture.Use(t, func(t *testing.T, v interface{}) {
				data := getFSTestFixture(t, v)
				f := data.FS.(*Filesystem)
				m := data.MockClient
				waitForPrefetchIdle(t, f)
				var dirs []*graph.DriveItem
				for i := 0; i < 10; i++ {
					id := fmt.Sprintf("dir-%d", i)
					d := &graph.DriveItem{ID: id, Name: id, Folder: &graph.Folder{}, Parent: &graph.DriveItemParent{ID: f.root}}
					dirs = append(dirs, d)
					var entries []*graph.DriveItem
					for j := 0; j < total/10; j++ {
						name := fmt.Sprintf("item-%d-%d", i, j)
						entries = append(entries, &graph.DriveItem{ID: name, Name: name, File: &graph.File{}, Parent: &graph.DriveItemParent{ID: id}})
					}
					m.AddMockItems("/me/drive/items/"+id+"/children", entries)
				}
				m.AddMockItems("/me/drive/items/"+f.root+"/children", dirs)
				heap := func() uint64 {
					runtime.GC()
					var stats runtime.MemStats
					runtime.ReadMemStats(&stats)
					return stats.HeapAlloc
				}
				calls := func() int { return len(m.GetRecorder().GetCalls()) }
				before := heap()
				startCalls := calls()
				start := time.Now()
				if prefetch {
					f.runPrefetch(context.Background())
				} else {
					// The initial fixture root can contain unrelated cached entries.
					// Clear just that listing before first foreground access.
					f.GetID(f.root).SetChildren(nil)
					root, err := f.GetChildrenID(f.root, f.auth)
					require.NoError(t, err)
					for _, dir := range dirs {
						require.Contains(t, root, dir.Name)
						entries, err := f.GetChildrenID(dir.ID, f.auth)
						require.NoError(t, err)
						require.Len(t, entries, total/10)
					}
				}
				elapsed := time.Since(start)
				after := heap()
				requests := calls() - startCalls
				var timings []time.Duration
				for i := 0; i < 100; i++ {
					id := dirs[i%10].ID
					start = time.Now()
					entries, err := f.GetChildrenID(id, f.auth)
					timings = append(timings, time.Since(start))
					require.NoError(t, err)
					require.Len(t, entries, total/10)
					if i < 10 {
						for j := 0; j < total/10; j++ {
							name := fmt.Sprintf("item-%d-%d", i, j)
							require.Contains(t, entries, name)
							require.False(t, f.content.HasContent(name))
						}
					}
				}
				warm := heap()
				sort.Slice(timings, func(i, j int) bool { return timings[i] < timings[j] })
				t.Logf("listing files=%d heap=%d->%d warm=%d requests=%d extra=%d elapsed=%v p99=%v", total, before, after, warm, requests, calls()-startCalls-requests, elapsed, timings[98])
				require.Equal(t, 11, requests)
				for _, dir := range dirs {
					for _, id := range f.GetID(dir.ID).GetChildren() {
						_, resident := f.metadata.Load(id)
						require.False(t, resident, "listing retained %s", id)
					}
				}
				require.Equal(t, startCalls+requests, calls())
				require.Less(t, after*100, before*120, "retained heap growth after traversal")
				require.Less(t, warm*100, before*120, "retained heap growth after warm reads")
				require.Less(t, timings[98], 50*time.Millisecond)
			})
		})
	}
}

// TestIT_FS_ListingIdentity covers first promotion, repeated lookup and the
// case where an editor modifies a file while a listing refresh is in flight.
func TestIT_FS_ListingIdentity(t *testing.T) {
	withSaveFS(t, func(f *Filesystem, env *helpers.FSTestFixture) {
		var items []*graph.DriveItem
		for i := 0; i < 80; i++ {
			id := fmt.Sprintf("cold-%d", i)
			items = append(items, &graph.DriveItem{
				ID: id, Name: id, ETag: "revision", File: &graph.File{Hashes: graph.Hashes{QuickXorHash: "fixture", SHA1Hash: "sha"}},
				Parent: &graph.DriveItemParent{ID: f.root, Path: "/drive/root:", DriveID: "drive", DriveType: "personal"},
			})
		}
		env.MockClient.AddMockItems("/me/drive/items/"+f.root+"/children", items)
		_, err := f.getChildrenID(f.root, f.auth, true)
		require.NoError(t, err)
		root := f.GetID(f.root)
		f.SetOfflineMode(OfflineModeReadWrite)
		header := fuse.InHeader{NodeId: root.NodeID()}
		require.Equal(t, fuse.OK, f.OpenDir(nil, &fuse.OpenIn{InHeader: header}, &fuse.OpenOut{}))
		require.Equal(t, fuse.OK, f.ReadDir(nil, &fuse.ReadIn{InHeader: header, Offset: 2}, fuse.NewDirEntryList(make([]byte, 4096), 2)))
		for _, item := range items {
			_, live := f.metadata.Load(item.ID)
			require.False(t, live)
		}
		f.ReleaseDir(&fuse.ReleaseIn{InHeader: header})
		const readers = 8
		results := make(chan *Inode, readers)
		for j := 0; j < readers; j++ {
			go func() { results <- f.GetID(items[0].ID) }()
		}
		first := <-results
		require.NotNil(t, first)
		for j := 1; j < readers; j++ {
			require.Same(t, first, <-results)
		}
		require.Same(t, first, f.GetNodeID(first.NodeID()))
		require.Equal(t, items[0].Parent, first.DriveItem.Parent)
		require.Equal(t, items[0].File, first.DriveItem.File)
		selected, err := f.GetChild(f.root, items[0].Name, f.auth)
		require.NoError(t, err)
		require.Same(t, first, selected)
		writeEdit(t, f, first, "unsaved draft")
		fresh := *items[0]
		fresh.ETag = "newer"
		_, err = f.refreshListing(context.Background(), []*graph.DriveItem{&fresh})
		require.NoError(t, err)
		require.Same(t, first, f.GetID(first.ID()))
		require.Equal(t, "revision", first.DriveItem.ETag)
		require.True(t, first.HasChanges())
		f.detachName(f.root, items[1].ID)
		require.NotContains(t, root.GetChildren(), items[1].ID)
		require.Contains(t, root.GetChildren(), items[2].ID)
	})
}

// TestIT_FS_ListingMount exercises Linux FUSE, including the first subsequent
// lookup. All data is synthetic and there is no network access.
func TestIT_FS_ListingMount(t *testing.T) {
	withSaveFS(t, func(f *Filesystem, env *helpers.FSTestFixture) {
		const count = 128
		var items []*graph.DriveItem
		for i := 0; i < count; i++ {
			id := fmt.Sprintf("listed-%03d", i)
			items = append(items, &graph.DriveItem{ID: id, Name: id, Size: 42, File: &graph.File{}, Parent: &graph.DriveItemParent{ID: f.root}})
		}
		env.MockClient.AddMockItems("/me/drive/items/"+f.root+"/children", items)
		_, err := f.getChildrenID(f.root, f.auth, true)
		require.NoError(t, err)
		f.SetOfflineMode(OfflineModeReadWrite)
		mount := t.TempDir()
		server, err := fuse.NewServer(f, mount, NewMountOptions("onemount"))
		require.NoError(t, err)
		go server.Serve()
		defer func() { require.NoError(t, server.Unmount()) }()
		require.NoError(t, server.WaitMount())
		entries, err := os.ReadDir(mount)
		require.NoError(t, err)
		var seen, resident int
		for _, file := range entries {
			if strings.HasPrefix(file.Name(), "listed-") {
				seen++
				if _, ok := f.metadata.Load(file.Name()); ok {
					resident++
				}
			}
		}
		require.Equal(t, count, seen)
		require.Zero(t, resident, "plain mounted listing retained kernel nodes")
		var first uint64
		for i, item := range items {
			info, err := os.Stat(filepath.Join(mount, item.Name))
			require.NoError(t, err)
			require.Equal(t, int64(42), info.Size())
			nodeID := info.Sys().(*syscall.Stat_t).Ino
			require.NotZero(t, nodeID)
			if i == 0 {
				first = nodeID
			}
			var attr fuse.AttrOut
			require.Equal(t, fuse.OK, f.GetAttr(nil, &fuse.GetAttrIn{InHeader: fuse.InHeader{NodeId: nodeID}}, &attr))
			require.Equal(t, nodeID, attr.Ino)
			_, live := f.metadata.Load(item.ID)
			require.False(t, live, "stat retained %s", item.ID)
		}
		expected := []byte(strings.Repeat("x", 42))
		require.NoError(t, f.content.Insert(items[0].ID, expected))
		got, err := os.ReadFile(filepath.Join(mount, items[0].Name))
		require.NoError(t, err)
		require.Equal(t, expected, got)
		selected := f.GetNodeID(first)
		require.NotNil(t, selected)
		require.Equal(t, items[0].ID, selected.ID())
		require.Equal(t, first, selected.NodeID())
		require.Same(t, selected, f.GetID(items[0].ID))
	})
}

// Compare the same mounted tree before and during transfer saturation.
// The editor's file is separate so details scans never require payloads.
func TestIT_FS_ListingPressure(t *testing.T) {
	if scenario := os.Getenv("ONEMOUNT_PRESSURE_CASE"); scenario != "host-swap" && scenario != "host-noswap" {
		t.Skip("requires isolated desktop profile")
	}
	withSaveFS(t, func(f *Filesystem, env *helpers.FSTestFixture) {
		mount := t.TempDir()
		f.SetOfflineMode(OfflineModeReadWrite)
		p := startHostProfile(t, f, env, mount)
		draft := saveFile(t, f, "draft", "draft.txt", "initial")
		require.Equal(t, fuse.OK, syncEdit(f, draft))
		parent, path := f.root, mount
		for i := 0; i < 4; i++ {
			id := fmt.Sprintf("folder-%025d", i)
			dir := NewInodeDriveItem(&graph.DriveItem{ID: id, Name: id, Folder: &graph.Folder{}, Parent: &graph.DriveItemParent{ID: parent}})
			f.InsertChild(parent, dir)
			env.MockClient.AppendMockChildren(parent, &graph.DriveItem{ID: id, Name: id, Folder: &graph.Folder{}, Parent: &graph.DriveItemParent{ID: parent}})
			parent, path = id, filepath.Join(path, id)
		}
		const count = 1000
		items := make([]*graph.DriveItem, count)
		for i := range items {
			id := fmt.Sprintf("record-%025d", i)
			items[i] = &graph.DriveItem{ID: id, Name: id, File: &graph.File{}, Size: uint64(i + 1), Parent: &graph.DriveItemParent{ID: parent}}
		}
		env.MockClient.AddMockItems("/me/drive/items/"+parent+"/children", items)
		heap := func() uint64 {
			// Drop short-lived request buffers from the sync.Pool victim cache.
			runtime.GC()
			runtime.GC()
			var stats runtime.MemStats
			runtime.ReadMemStats(&stats)
			return stats.HeapAlloc
		}
		server, err := fuse.NewServer(f, mount, NewMountOptions("onemount"))
		require.NoError(t, err)
		go server.Serve()
		defer func() { require.NoError(t, server.Unmount()) }()
		require.NoError(t, server.WaitMount())
		// Include the mounted server and its request buffers in the baseline.
		warm, err := os.ReadDir(p.details)
		require.NoError(t, err)
		for _, e := range warm {
			_, err = e.Info()
			require.NoError(t, err)
		}
		name := filepath.Join(mount, "draft.txt")
		before := heap()
		_, err = f.getChildrenID(parent, f.auth, true)
		require.NoError(t, err)
		f.SetOfflineMode(OfflineModeReadWrite)
		for _, phase := range []string{"control", "contended", "repeat"} {
			if phase != "control" {
				p.saturate(t)
			}
			start := time.Now()
			entries, err := os.ReadDir(path)
			require.NoError(t, err)
			require.Len(t, entries, count)
			for i, e := range entries {
				require.Equal(t, items[i].Name, e.Name())
				info, err := e.Info()
				require.NoError(t, err)
				require.EqualValues(t, i+1, info.Size())
				require.False(t, f.content.HasContent(items[i].ID))
				_, live := f.metadata.Load(items[i].ID)
				require.False(t, live, "stat retained %s", items[i].ID)
			}
			details := time.Since(start)
			var times []time.Duration
			for i := 0; i < 100; i++ {
				start = time.Now()
				list, err := f.GetChildrenID(parent, f.auth)
				times = append(times, time.Since(start))
				require.NoError(t, err)
				require.Len(t, list, count)
			}
			sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
			require.NoError(t, os.WriteFile(name, []byte(phase), 0600))
			got, err := os.ReadFile(name)
			require.NoError(t, err)
			require.Equal(t, phase, string(got))
			t.Logf("browse phase=%s details=%s cachedP99=%s rssKiB=%d", phase, details, times[98], pressureRSS()>>10)
			if phase != "control" {
				p.drain(t)
			}
			p.sample(t, phase)
			retained := heap()
			t.Logf("browse phase=%s heap=%d->%d", phase, before, retained)
			require.Less(t, times[98], 50*time.Millisecond)
			if retained*100 >= before*120 {
				t.Errorf("%s retained heap grew by at least 20%%", phase)
			}
		}
	})
}
