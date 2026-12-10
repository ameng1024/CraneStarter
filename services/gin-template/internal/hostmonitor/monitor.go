package hostmonitor

import (
	"context"
	"os"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
)

const (
	sampleInterval = 15 * time.Second
	historySize    = 60
)

type Usage struct {
	UsedBytes  uint64  `json:"used_bytes"`
	TotalBytes uint64  `json:"total_bytes"`
	Percent    float64 `json:"percent"`
}

type Point struct {
	At            time.Time `json:"at"`
	CPUPercent    *float64  `json:"cpu_percent"`
	MemoryPercent *float64  `json:"memory_percent"`
}

type Overview struct {
	Hostname       string  `json:"hostname"`
	OS             string  `json:"os"`
	Arch           string  `json:"arch"`
	LogicalCPUs    int     `json:"logical_cpus"`
	UptimeSeconds  *uint64 `json:"uptime_seconds"`
	SampleInterval int     `json:"sample_interval_seconds"`
	Memory         *Usage  `json:"memory"`
	Disk           *Usage  `json:"disk"`
	History        []Point `json:"history"`
}

type Monitor struct {
	mu       sync.RWMutex
	overview Overview
}

// Start collects a short, in-memory history for this server until ctx is canceled.
func Start(ctx context.Context) *Monitor {
	hostname, _ := os.Hostname()
	cores, _ := cpu.CountsWithContext(ctx, true)
	m := &Monitor{overview: Overview{
		Hostname:       hostname,
		OS:             runtime.GOOS,
		Arch:           runtime.GOARCH,
		LogicalCPUs:    cores,
		SampleInterval: int(sampleInterval / time.Second),
		History:        make([]Point, 0, historySize),
	}}
	m.collect(ctx)
	go func() {
		ticker := time.NewTicker(sampleInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				m.collect(ctx)
			}
		}
	}()
	return m
}

func (m *Monitor) Overview() Overview {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := m.overview
	result.History = slices.Clone(result.History)
	return result
}

func (m *Monitor) collect(ctx context.Context) {
	point := Point{At: time.Now().UTC()}
	if percent, err := cpu.PercentWithContext(ctx, 0, false); err == nil && len(percent) == 1 {
		point.CPUPercent = &percent[0]
	}
	var memory, filesystem *Usage
	if stat, err := mem.VirtualMemoryWithContext(ctx); err == nil && stat.Total > 0 && stat.Available <= stat.Total {
		used := stat.Total - stat.Available
		memory = &Usage{UsedBytes: used, TotalBytes: stat.Total, Percent: 100 * float64(used) / float64(stat.Total)}
		point.MemoryPercent = &memory.Percent
	}
	// Query the service's root filesystem, including when it runs inside a container.
	if stat, err := disk.UsageWithContext(ctx, "/"); err == nil && stat.Total > 0 {
		filesystem = &Usage{UsedBytes: stat.Used, TotalBytes: stat.Total, Percent: stat.UsedPercent}
	}
	var uptime *uint64
	if seconds, err := host.UptimeWithContext(ctx); err == nil {
		uptime = &seconds
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.overview.UptimeSeconds = uptime
	m.overview.Memory = memory
	m.overview.Disk = filesystem
	if len(m.overview.History) == historySize {
		copy(m.overview.History, m.overview.History[1:])
		m.overview.History = m.overview.History[:historySize-1]
	}
	m.overview.History = append(m.overview.History, point)
}
