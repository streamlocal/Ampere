//go:build windows

package main

import (
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	kernel32                 = syscall.NewLazyDLL("kernel32.dll")
	psapi                    = syscall.NewLazyDLL("psapi.dll")
	createToolhelp32Snapshot = kernel32.NewProc("CreateToolhelp32Snapshot")
	process32FirstW          = kernel32.NewProc("Process32FirstW")
	process32NextW           = kernel32.NewProc("Process32NextW")
	openProcess              = kernel32.NewProc("OpenProcess")
	closeHandle              = kernel32.NewProc("CloseHandle")
	getProcessTimes          = kernel32.NewProc("GetProcessTimes")
	getProcessMemoryInfo     = psapi.NewProc("GetProcessMemoryInfo")
)

const (
	th32csSnapProcess              = 0x00000002
	processQueryLimitedInformation = 0x1000
	processVMRead                  = 0x0010
)

type processEntry32W struct {
	Size              uint32
	CntUsage          uint32
	ProcessID         uint32
	DefaultHeapID     uintptr
	ModuleID          uint32
	CntThreads        uint32
	ParentProcessID   uint32
	PriClassBase      int32
	Flags             uint32
	ExeFile           [260]uint16
}

type fileTime struct {
	LowDateTime  uint32
	HighDateTime uint32
}

func (ft fileTime) to100ns() uint64 {
	return (uint64(ft.HighDateTime) << 32) | uint64(ft.LowDateTime)
}

type processMemoryCountersEx struct {
	CB                         uint32
	PageFaultCount             uint32
	PeakWorkingSetSize         uintptr
	WorkingSetSize             uintptr
	QuotaPeakPagedPoolUsage    uintptr
	QuotaPagedPoolUsage        uintptr
	QuotaPeakNonPagedPoolUsage uintptr
	QuotaNonPagedPoolUsage     uintptr
	PagefileUsage              uintptr
	PeakPagefileUsage          uintptr
	PrivateUsage               uintptr
}

type winProcSample struct {
	pid      int
	name     string
	cpu100ns uint64
	memoryMB float64
}

var (
	winProcMu       sync.Mutex
	prevWinProcs    map[int]uint64
	prevWinSampleAt time.Time
)

func sampleWindowsProcesses() (map[int]uint64, []winProcSample, time.Time) {
	now := time.Now()
	snap, _, _ := createToolhelp32Snapshot.Call(th32csSnapProcess, 0)
	if snap == uintptr(syscall.InvalidHandle) {
		return map[int]uint64{}, nil, now
	}
	defer closeHandle.Call(snap)

	var pe processEntry32W
	pe.Size = uint32(unsafe.Sizeof(pe))
	ret, _, _ := process32FirstW.Call(snap, uintptr(unsafe.Pointer(&pe)))
	if ret == 0 {
		return map[int]uint64{}, nil, now
	}

	cpuMap := make(map[int]uint64)
	samples := make([]winProcSample, 0, 128)

	for {
		pid := int(pe.ProcessID)
		if pid > 0 {
			h, _, _ := openProcess.Call(processQueryLimitedInformation|processVMRead, 0, uintptr(pid))
			if h == 0 {
				h, _, _ = openProcess.Call(processQueryLimitedInformation, 0, uintptr(pid))
			}
			if h != 0 {
				var createT, exitT, kernelT, userT fileTime
				var cpu100ns uint64
				if ok, _, _ := getProcessTimes.Call(
					h,
					uintptr(unsafe.Pointer(&createT)),
					uintptr(unsafe.Pointer(&exitT)),
					uintptr(unsafe.Pointer(&kernelT)),
					uintptr(unsafe.Pointer(&userT)),
				); ok != 0 {
					cpu100ns = kernelT.to100ns() + userT.to100ns()
				}

				var mem processMemoryCountersEx
				mem.CB = uint32(unsafe.Sizeof(mem))
				var memMB float64
				if ok, _, _ := getProcessMemoryInfo.Call(h, uintptr(unsafe.Pointer(&mem)), uintptr(mem.CB)); ok != 0 {
					bytes := mem.PrivateUsage
					if bytes == 0 {
						bytes = mem.WorkingSetSize
					}
					memMB = float64(bytes) / (1024.0 * 1024.0)
				}
				closeHandle.Call(h)

				name := syscall.UTF16ToString(pe.ExeFile[:])
				cpuMap[pid] = cpu100ns
				samples = append(samples, winProcSample{
					pid:      pid,
					name:     name,
					cpu100ns: cpu100ns,
					memoryMB: memMB,
				})
			}
		}

		pe.Size = uint32(unsafe.Sizeof(pe))
		next, _, _ := process32NextW.Call(snap, uintptr(unsafe.Pointer(&pe)))
		if next == 0 {
			break
		}
	}

	return cpuMap, samples, now
}

// GetProcessPowerInfo queries per-process CPU usage and memory on Windows without admin privileges,
// apportioning active power draw proportionally across processes.
func GetProcessPowerInfo() []ProcessPowerStat {
	winProcMu.Lock()
	defer winProcMu.Unlock()

	if prevWinProcs == nil {
		cpuMap, _, ts := sampleWindowsProcesses()
		prevWinProcs = cpuMap
		prevWinSampleAt = ts
		time.Sleep(200 * time.Millisecond)
	}

	curMap, samples, now := sampleWindowsProcesses()
	dt100ns := now.Sub(prevWinSampleAt).Seconds() * 1e7
	if dt100ns <= 1e5 {
		dt100ns = 1e5
	}

	type rawProc struct {
		pid    int
		name   string
		cpuPct float64
		memMB  float64
	}
	raw := make([]rawProc, 0, len(samples))
	totalCPUPct := 0.0

	for _, s := range samples {
		prevCPU, ok := prevWinProcs[s.pid]
		if !ok {
			continue
		}
		var delta uint64
		if s.cpu100ns > prevCPU {
			delta = s.cpu100ns - prevCPU
		}
		cpuPct := (float64(delta) / dt100ns) * 100.0
		totalCPUPct += cpuPct
		if cpuPct < 0.1 && s.memoryMB < 25.0 {
			continue
		}
		raw = append(raw, rawProc{
			pid:    s.pid,
			name:   s.name,
			cpuPct: cpuPct,
			memMB:  s.memoryMB,
		})
	}

	// Estimate system active compute power in mW using battery discharge rate when available.
	battery := GetBatteryInfo()
	systemActiveMW := float64(battery.ChargeRate)
	if systemActiveMW < 0 {
		systemActiveMW = -systemActiveMW
	}
	if systemActiveMW <= 0 && totalCPUPct > 0 {
		systemActiveMW = totalCPUPct * 150.0
	}

	stats := make([]ProcessPowerStat, 0, len(raw))
	for _, r := range raw {
		share := 0.0
		powerMW := 0.0
		if totalCPUPct > 0 && r.cpuPct > 0 {
			share = (r.cpuPct / totalCPUPct) * 100.0
			powerMW = systemActiveMW * (r.cpuPct / totalCPUPct)
		}
		stats = append(stats, ProcessPowerStat{
			PID:         r.pid,
			Name:        r.name,
			PowerMW:     powerMW,
			EnergyShare: share,
			CPUPercent:  r.cpuPct,
			MemoryMB:    r.memMB,
		})
	}

	prevWinProcs = curMap
	prevWinSampleAt = now

	return sortAndCapProcesses(stats, 25)
}
