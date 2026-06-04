package monitoring

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/Xlussov/ossp-exam-golang/internal/models"
	"golang.org/x/sys/windows"
)

type Monitor struct {
	Interval time.Duration
}

func New() *Monitor {
	return &Monitor{Interval: time.Second}
}

func (m *Monitor) Run(ctx context.Context, control <-chan models.Control, metrics chan<- models.Metrics) error {
	interval := m.Interval
	if interval <= 0 {
		interval = time.Second
	}

	cpuCh := make(chan float64, 1)
	ramCh := make(chan ramData, 1)
	errCh := make(chan error, 1)

	var paused int32

	go cpuLoop(ctx, interval, &paused, cpuCh, errCh)
	go ramLoop(ctx, interval, &paused, ramCh, errCh)

	current := models.Metrics{HasSystem: true}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case ctrl := <-control:
			if ctrl.Paused {
				atomic.StoreInt32(&paused, 1)
			} else {
				atomic.StoreInt32(&paused, 0)
			}
		case cpu := <-cpuCh:
			current.CPUPercent = cpu
			sendMetrics(metrics, current)
		case ram := <-ramCh:
			current.RAMUsedBytes = ram.used
			current.RAMPercent = float64(ram.load)
			sendMetrics(metrics, current)
		case err := <-errCh:
			return err
		}
	}
}

func sendMetrics(metrics chan<- models.Metrics, data models.Metrics) {
	select {
	case metrics <- data:
	default:
	}
}

func cpuLoop(ctx context.Context, interval time.Duration, paused *int32, cpuCh chan<- float64, errCh chan<- error) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	var prev cpuTimes
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if atomic.LoadInt32(paused) == 1 {
				continue
			}
			usage, err := readCPUUsage(&prev)
			if err != nil {
				sendErr(errCh, fmt.Errorf("cpu usage: %w", err))
				return
			}
			select {
			case cpuCh <- usage:
			default:
			}
		}
	}
}

type ramData struct {
	used uint64
	load uint32
}

func ramLoop(ctx context.Context, interval time.Duration, paused *int32, ramCh chan<- ramData, errCh chan<- error) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if atomic.LoadInt32(paused) == 1 {
				continue
			}
			used, load, err := readRAMUsage()
			if err != nil {
				sendErr(errCh, fmt.Errorf("ram usage: %w", err))
				return
			}
			select {
			case ramCh <- ramData{used: used, load: load}:
			default:
			}
		}
	}
}

func sendErr(errCh chan<- error, err error) {
	select {
	case errCh <- err:
	default:
	}
}

type FILETIME struct {
	dwLowDateTime  uint32
	dwHighDateTime uint32
}

type cpuTimes struct {
	idle        uint64
	kernel      uint64
	user        uint64
	initialized bool
}

type MEMORYSTATUSEX struct {
	dwLength                uint32
	dwMemoryLoad            uint32
	ullTotalPhys            uint64
	ullAvailPhys            uint64
	ullTotalPageFile        uint64
	ullAvailPageFile        uint64
	ullTotalVirtual         uint64
	ullAvailVirtual         uint64
	ullAvailExtendedVirtual uint64
}

var (
	kernel32                 = windows.NewLazySystemDLL("kernel32.dll")
	procGetSystemTimes       = kernel32.NewProc("GetSystemTimes")
	procGlobalMemoryStatusEx = kernel32.NewProc("GlobalMemoryStatusEx")
)

func readCPUUsage(prev *cpuTimes) (float64, error) {
	current, err := getCPUTimes()
	if err != nil {
		return 0, err
	}
	if !prev.initialized {
		*prev = current
		return 0, nil
	}

	idle := current.idle - prev.idle
	kernel := current.kernel - prev.kernel
	user := current.user - prev.user
	total := kernel + user
	if total == 0 {
		*prev = current
		return 0, nil
	}
	usage := float64(total-idle) / float64(total) * 100
	*prev = current
	return usage, nil
}

func getCPUTimes() (cpuTimes, error) {
	var idleTime FILETIME
	var kernelTime FILETIME
	var userTime FILETIME

	ret, _, err := procGetSystemTimes.Call(
		uintptr(unsafe.Pointer(&idleTime)),
		uintptr(unsafe.Pointer(&kernelTime)),
		uintptr(unsafe.Pointer(&userTime)),
	)
	if ret == 0 {
		return cpuTimes{}, fmt.Errorf("GetSystemTimes: %w", err)
	}

	return cpuTimes{
		idle:        fileTimeToUint64(idleTime),
		kernel:      fileTimeToUint64(kernelTime),
		user:        fileTimeToUint64(userTime),
		initialized: true,
	}, nil
}

func fileTimeToUint64(ft FILETIME) uint64 {
	return uint64(ft.dwHighDateTime)<<32 | uint64(ft.dwLowDateTime)
}

func readRAMUsage() (uint64, uint32, error) {
	mem := MEMORYSTATUSEX{
		dwLength: uint32(unsafe.Sizeof(MEMORYSTATUSEX{})),
	}

	ret, _, err := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&mem)))
	if ret == 0 {
		return 0, 0, fmt.Errorf("GlobalMemoryStatusEx: %w", err)
	}
	if mem.ullTotalPhys == 0 {
		return 0, 0, fmt.Errorf("total physical memory is zero")
	}
	return mem.ullTotalPhys - mem.ullAvailPhys, mem.dwMemoryLoad, nil
}
