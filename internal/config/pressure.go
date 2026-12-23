package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Pressure limits are read before opening a writable cache. The process
// cap is shared by mounts, even when each has a smaller local allowance.
type Pressure struct {
	MountBytes, ProcessBytes, ReserveBytes uint64
	Workers                                int
	Shutdown                               time.Duration
}

func PressureFromEnv() (Pressure, error) {
	p := Pressure{}
	for _, v := range []struct {
		name     string
		target   *uint64
		fallback uint64
	}{
		{"ONEMOUNT_TRANSFER_MIB", &p.MountBytes, 64},
		{"ONEMOUNT_PROCESS_TRANSFER_MIB", &p.ProcessBytes, 128},
		{"ONEMOUNT_RESERVE_MIB", &p.ReserveBytes, 64},
	} {
		n := v.fallback
		if raw, ok := os.LookupEnv(v.name); ok {
			var err error
			n, err = strconv.ParseUint(raw, 10, 40)
			if err != nil || n == 0 {
				return p, fmt.Errorf("invalid %s", v.name)
			}
		}
		*v.target = n << 20
	}
	if p.MountBytes < 24<<20 || p.MountBytes > p.ProcessBytes {
		return p, fmt.Errorf("transfer budget must be at least 24 MiB and fit the process ceiling")
	}
	p.Workers = 2
	if raw, ok := os.LookupEnv("ONEMOUNT_MUTATION_WORKERS"); ok {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 64 {
			return p, fmt.Errorf("invalid mutation worker count")
		}
		p.Workers = n
	}
	if raw, ok := os.LookupEnv("ONEMOUNT_WORKER_SHUTDOWN"); ok {
		d, err := time.ParseDuration(raw)
		if err != nil || d <= 0 {
			return p, fmt.Errorf("invalid worker shutdown timeout")
		}
		p.Shutdown = d
	}
	return p, nil
}
