package fs

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/auriora/onemount/internal/graph"
	"github.com/auriora/onemount/internal/testutil/helpers"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

// Keep the swap fixture outside the measured mount process. Page out only
// private anonymous pages belonging to this disposable cgroup.
func TestIT_FS_HostLoadChild(t *testing.T) {
	ready := os.Getenv("OM_HOST_LOAD_READY")
	if ready == "" {
		t.Skip("started by the host profile only")
	}
	require.EqualValues(t, 1536<<20, cgroupNumber(t, "memory.max"))
	data, err := syscall.Mmap(-1, 0, 320<<20, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
	require.NoError(t, err)
	defer syscall.Munmap(data)
	for i := 0; i < len(data); i += os.Getpagesize() {
		data[i] = 1
	}
	if os.Getenv("ONEMOUNT_PRESSURE_CASE") == "host-swap" {
		const madvPageout = 21
		require.NoError(t, syscall.Madvise(data[:64<<20], madvPageout))
	}
	require.NoError(t, os.WriteFile(ready, nil, 0600))
	var stop [1]byte
	_, _ = os.Stdin.Read(stop[:])
}

type heldStreams struct {
	streamSink
	fallback http.RoundTripper
	release  chan struct{}
	arrived  chan struct{}
}

func (s *heldStreams) RoundTrip(req *http.Request) (*http.Response, error) {
	if !strings.Contains(req.URL.Path, "/stream") {
		return s.fallback.RoundTrip(req)
	}
	if req.Method == "PUT" && strings.HasPrefix(req.Header.Get("Content-Range"), "bytes 0-") {
		s.arrived <- struct{}{}
		select {
		case <-s.release:
		case <-req.Context().Done():
			return nil, req.Context().Err()
		}
	}
	return s.streamSink.RoundTrip(req)
}

type hostProfile struct {
	f          *Filesystem
	details    string
	streams    *heldStreams
	results    chan error
	ctx        context.Context
	cancel     context.CancelFunc
	mock       http.RoundTripper
	stopSample chan struct{}
	peak       chan uint64
}

func startHostProfile(t *testing.T, f *Filesystem, env *helpers.FSTestFixture, mount string) *hostProfile {
	scenario := os.Getenv("ONEMOUNT_PRESSURE_CASE")
	if scenario != "host-swap" && scenario != "host-noswap" {
		return nil
	}
	level := zerolog.GlobalLevel()
	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	t.Cleanup(func() { zerolog.SetGlobalLevel(level) })
	require.EqualValues(t, 1536<<20, cgroupNumber(t, "memory.max"))
	wantSwap := uint64(0)
	if scenario == "host-swap" {
		wantSwap = 256 << 20
	}
	require.Equal(t, wantSwap, cgroupNumber(t, "memory.swap.max"))
	require.EqualValues(t, 64<<20, f.pressure.MountBytes)
	require.EqualValues(t, 128<<20, f.pressure.ProcessBytes)
	dir := t.TempDir()
	ready := filepath.Join(dir, "ready")
	child := exec.Command(os.Args[0], "-test.run=^TestIT_FS_HostLoadChild$", "-test.timeout=47s")
	child.Env = append(os.Environ(), "OM_HOST_LOAD_READY="+ready)
	pipe, err := child.StdinPipe()
	require.NoError(t, err)
	require.NoError(t, child.Start())
	t.Cleanup(func() { _ = pipe.Close(); require.NoError(t, child.Wait()) })
	require.Eventually(t, func() bool { _, err := os.Stat(ready); return err == nil }, 5*time.Second, 25*time.Millisecond)
	if wantSwap > 0 {
		require.Eventually(t, func() bool { return cgroupNumber(t, "memory.swap.current") > 0 }, 3*time.Second, 100*time.Millisecond)
	}
	folder := NewInodeDriveItem(&graph.DriveItem{ID: "details", Name: "details", Folder: &graph.Folder{}, Parent: &graph.DriveItemParent{ID: f.root}})
	f.InsertChild(f.root, folder)
	items := make([]*graph.DriveItem, 1000)
	for i := range items {
		id := fmt.Sprintf("detail-%025d", i)
		items[i] = &graph.DriveItem{ID: id, Name: id, File: &graph.File{}, Size: 42, Parent: &graph.DriveItemParent{ID: folder.ID()}}
	}
	env.MockClient.AddMockItems("/me/drive/items/details/children", items)
	_, err = f.getChildrenID(folder.ID(), f.auth, true)
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(f.ctx)
	profile := &hostProfile{f: f, details: filepath.Join(mount, "details"), ctx: ctx, cancel: cancel, mock: env.MockClient}
	t.Cleanup(cancel)
	profile.sample(t, "idle")
	return profile
}

func (p *hostProfile) sample(t *testing.T, phase string) {
	low, high := ^uint64(0), uint64(0)
	for i := 0; i < 20; i++ {
		time.Sleep(100 * time.Millisecond)
		rss := pressureRSS()
		require.Positive(t, rss)
		if rss < low {
			low = rss
		}
		high = max(high, rss)
	}
	t.Logf("host phase=%s minKiB=%d maxKiB=%d swapKiB=%d cgroupKiB=%d", phase, low>>10, high>>10, cgroupNumber(t, "memory.swap.current")>>10, cgroupNumber(t, "memory.current")>>10)
}

func (p *hostProfile) saturate(t *testing.T) uint64 {
	sessions := map[string]*UploadSession{}
	dir := t.TempDir()
	for i := 0; i < 5; i++ {
		id := fmt.Sprintf("stream%d", i)
		file, err := os.CreateTemp(dir, "sparse")
		require.NoError(t, err)
		require.NoError(t, file.Truncate(100<<20))
		require.NoError(t, file.Close())
		node := NewInodeDriveItem(&graph.DriveItem{ID: id, Name: id, Parent: &graph.DriveItemParent{ID: "root"}, File: &graph.File{}})
		session, err := NewUploadSessionWithPath(node, file.Name())
		require.NoError(t, err)
		session.Generation = uint64(i + 1)
		session.BaseETag = "base"
		session.budget = p.f.pressure
		sessions[id] = session
	}
	p.streams = &heldStreams{streamSink{sessions}, p.mock, make(chan struct{}), make(chan struct{}, 5)}
	graph.SetHTTPClient(&http.Client{Transport: p.streams})
	streams := p.streams
	p.stopSample = make(chan struct{})
	p.peak = make(chan uint64, 1)
	go func(stop chan struct{}, peak chan uint64) {
		timer := time.NewTicker(100 * time.Millisecond)
		defer timer.Stop()
		high := pressureRSS()
		for {
			select {
			case <-p.ctx.Done():
				return
			case <-timer.C:
				high = max(high, pressureRSS())
			case <-stop:
				peak <- max(high, pressureRSS())
				return
			}
		}
	}(p.stopSample, p.peak)
	p.results = make(chan error, len(sessions))
	results := p.results
	for _, s := range sessions {
		go func() { results <- s.UploadWithContext(p.ctx, p.f.auth, nil) }()
	}
	for i := 0; i < 4; i++ {
		select {
		case <-streams.arrived:
		case err := <-results:
			t.Fatalf("premature transfer completion: %v", err)
		case <-time.After(3 * time.Second):
			t.Fatal("transfer saturation timeout")
		}
	}
	b := p.f.pressure
	b.pool.Lock()
	used := b.used
	b.pool.Unlock()
	require.EqualValues(t, 48<<20, used)
	return uint64(used)
}

func (p *hostProfile) begin(t *testing.T) {
	used := p.saturate(t)
	start := time.Now()
	entries, err := os.ReadDir(p.details)
	require.NoError(t, err)
	require.Len(t, entries, 1000)
	for _, file := range entries {
		info, err := file.Info()
		require.NoError(t, err)
		require.EqualValues(t, 42, info.Size())
	}

	t.Logf("host saturatedKiB=%d details=%d duration=%v rssKiB=%d", used>>10, len(entries), time.Since(start), pressureRSS()>>10)
}

func (p *hostProfile) drain(t *testing.T) {
	start := time.Now()
	close(p.streams.release)
	for range p.streams.sessions {
		select {
		case err := <-p.results:
			require.NoError(t, err)
		case <-time.After(3 * time.Second):
			t.Fatal("drain timeout")
		}
	}
	for _, s := range p.streams.sessions {
		require.Equal(t, s.Size, s.BytesUploaded)
	}
	b := p.f.pressure
	b.pool.Lock()
	used, peak := b.used, b.peak
	b.pool.Unlock()
	require.Zero(t, used)
	require.LessOrEqual(t, peak, b.MountBytes)
	graph.SetHTTPClient(&http.Client{Transport: p.mock})
	close(p.stopSample)
	t.Logf("host drain=%v peakCreditsKiB=%d peakRSSKiB=%d", time.Since(start), peak>>10, (<-p.peak)>>10)
}

func (p *hostProfile) finish(t *testing.T) {
	p.sample(t, "drain1")
	p.f.SetOfflineMode(OfflineModeReadWrite)
	for cycle := 2; cycle <= 3; cycle++ {
		p.begin(t)
		p.drain(t)
		p.sample(t, fmt.Sprintf("drain%d", cycle))
	}
	events, err := os.ReadFile("/sys/fs/cgroup/memory.events")
	require.NoError(t, err)
	require.Contains(t, string(events), "oom_kill 0\n")
	t.Logf("host peakCgroupKiB=%d events=%s", cgroupNumber(t, "memory.peak")>>10, strings.Join(strings.Fields(string(events)), " "))
}
