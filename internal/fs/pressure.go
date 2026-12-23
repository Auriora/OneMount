package fs

import (
	"context"
	"fmt"
	"sync"
	"syscall"

	"github.com/auriora/onemount/internal/config"
)

// A single lock admits both shares atomically. No worker holds a process
// credit while waiting for mount capacity or vice versa.
type transferPool struct {
	sync.Mutex
	used, peak, limit uint64
	mounts            int
	changed           chan struct{}
}

var processTransfers = transferPool{changed: make(chan struct{})}

const foregroundBytes = 10 << 20

type pressureBudget struct {
	config.Pressure
	pool       *transferPool
	used, peak uint64 // guarded by pool
}

func (pool *transferPool) register(cfg config.Pressure) (*pressureBudget, error) {
	pool.Lock()
	defer pool.Unlock()
	if (pool.mounts > 0 || pool.used > 0) && pool.limit != cfg.ProcessBytes {
		return nil, fmt.Errorf("mounts must agree on process transfer budget")
	}
	pool.mounts++
	pool.limit = cfg.ProcessBytes
	return &pressureBudget{Pressure: cfg, pool: pool}, nil
}

func (b *pressureBudget) close() {
	if b == nil {
		return
	}
	b.pool.Lock()
	b.pool.mounts--
	b.pool.Unlock()
}

func noReservation() {}

func (b *pressureBudget) acquire(ctx context.Context, n uint64, foreground bool) (func(), error) {
	if b == nil {
		return noReservation, nil
	}
	p := b.pool
	limit, total := b.MountBytes, b.ProcessBytes
	if foreground && n == 256<<10 {
		// A download can wait for saveMu. Leave room for the snapshot writer holding it.
		limit -= 64 << 10
		total -= 64 << 10
	} else if !foreground {
		limit -= foregroundBytes
		total -= foregroundBytes
	}
	if n > limit || n > total {
		return nil, fmt.Errorf("transfer exceeds buffer budget")
	}
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		p.Lock()
		if b.used+n <= limit && p.used+n <= total {
			b.used += n
			p.used += n
			if b.used > b.peak {
				b.peak = b.used
			}
			if p.used > p.peak {
				p.peak = p.used
			}
			p.Unlock()
			return sync.OnceFunc(func() {
				p.Lock()
				b.used -= n
				p.used -= n
				close(p.changed)
				p.changed = make(chan struct{})
				p.Unlock()
			}), nil
		}
		wait := p.changed
		p.Unlock()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-wait:
		}
	}
}

// Reserve against the backing device, not the mount name. Recheck actual
// free space on every admission because unrelated writers share the disk.
var diskClaims = struct {
	sync.Mutex
	bytes map[uint64]uint64
}{bytes: make(map[uint64]uint64)}

func (f *Filesystem) reserveDisk(n uint64) (func(), error) {
	if f.pressure == nil || n == 0 {
		return noReservation, nil
	}
	dir := f.content.directory
	var stat syscall.Stat_t
	if err := syscall.Stat(dir, &stat); err != nil {
		return nil, err
	}
	diskClaims.Lock()
	defer diskClaims.Unlock()
	var space syscall.Statfs_t
	if err := syscall.Statfs(dir, &space); err != nil {
		return nil, err
	}
	available := uint64(space.Bavail) * uint64(space.Bsize)
	held := diskClaims.bytes[stat.Dev]
	floor := f.pressure.ReserveBytes
	if available < floor || held > available-floor || n > available-floor-held {
		return nil, syscall.ENOSPC
	}
	diskClaims.bytes[stat.Dev] += n
	return sync.OnceFunc(func() { diskClaims.Lock(); diskClaims.bytes[stat.Dev] -= n; diskClaims.Unlock() }), nil
}

func uploadWeight(size uint64) uint64 {
	if size > uploadChunkSize {
		size = uploadChunkSize
	}
	return size + (2 << 20)
}
