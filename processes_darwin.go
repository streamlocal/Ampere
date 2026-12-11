//go:build darwin

package main

/*
#include <libproc.h>
#include <mach/mach_time.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <sys/resource.h>

typedef struct {
    int pid;
    uint64_t energyNJ;
    uint64_t cpuNs;
    uint64_t physFootprint;
    char name[256];
} MacProcSample;

static int readMacProcSamples(MacProcSample *out, int maxCount) {
    int pids[4096];
    int bytes = proc_listallpids(pids, (int)sizeof(pids));
    if (bytes <= 0) {
        return 0;
    }
    int total = bytes / (int)sizeof(int);
    mach_timebase_info_data_t tb;
    mach_timebase_info(&tb);
    if (tb.denom == 0) {
        tb.numer = 1;
        tb.denom = 1;
    }

    int written = 0;
    for (int i = 0; i < total && written < maxCount; i++) {
        int pid = pids[i];
        if (pid <= 0) {
            continue;
        }
        struct rusage_info_v6 ru;
        if (proc_pid_rusage(pid, RUSAGE_INFO_V6, (rusage_info_t *)&ru) != 0) {
            continue;
        }

        char pathBuf[PROC_PIDPATHINFO_MAXSIZE];
        pathBuf[0] = '\0';
        const char *base = NULL;
        if (proc_pidpath(pid, pathBuf, (uint32_t)sizeof(pathBuf)) > 0) {
            const char *slash = strrchr(pathBuf, '/');
            base = slash ? slash + 1 : pathBuf;
        }

        char fallbackName[256];
        if (base == NULL || base[0] == '\0') {
            fallbackName[0] = '\0';
            proc_name(pid, fallbackName, (uint32_t)sizeof(fallbackName));
            base = fallbackName;
        }
        if (base[0] == '\0') {
            continue;
        }

        MacProcSample *s = &out[written++];
        s->pid = pid;
        s->energyNJ = ru.ri_energy_nj;
        uint64_t cpuTicks = ru.ri_user_time + ru.ri_system_time;
        s->cpuNs = (uint64_t)(((__uint128_t)cpuTicks * tb.numer) / tb.denom);
        s->physFootprint = ru.ri_phys_footprint;
        strncpy(s->name, base, sizeof(s->name) - 1);
        s->name[sizeof(s->name) - 1] = '\0';
    }
    return written;
}
*/
import "C"

import (
	"sync"
	"time"
)

type macProcSnapshot struct {
	energyNJ uint64
	cpuNs    uint64
}

var (
	macProcMu       sync.Mutex
	prevMacProcs    map[int]macProcSnapshot
	prevMacSampleAt time.Time
)

func sampleMacProcesses() (map[int]macProcSnapshot, []C.MacProcSample, time.Time) {
	const maxSamples = 2048
	buf := make([]C.MacProcSample, maxSamples)
	n := int(C.readMacProcSamples(&buf[0], C.int(maxSamples)))
	now := time.Now()
	snaps := make(map[int]macProcSnapshot, n)
	for i := 0; i < n; i++ {
		pid := int(buf[i].pid)
		snaps[pid] = macProcSnapshot{
			energyNJ: uint64(buf[i].energyNJ),
			cpuNs:    uint64(buf[i].cpuNs),
		}
	}
	return snaps, buf[:n], now
}

// GetProcessPowerInfo queries per-process energy (nJ), CPU time, and physical footprint on macOS without sudo.
func GetProcessPowerInfo() []ProcessPowerStat {
	macProcMu.Lock()
	defer macProcMu.Unlock()

	if prevMacProcs == nil {
		snaps, _, ts := sampleMacProcesses()
		prevMacProcs = snaps
		prevMacSampleAt = ts
		time.Sleep(200 * time.Millisecond)
	}

	curSnaps, curSamples, now := sampleMacProcesses()
	dtSec := now.Sub(prevMacSampleAt).Seconds()
	if dtSec <= 0.01 {
		dtSec = 0.01
	}
	dtNs := dtSec * 1e9

	stats := make([]ProcessPowerStat, 0, len(curSamples))
	totalMW := 0.0

	for _, s := range curSamples {
		pid := int(s.pid)
		prev, ok := prevMacProcs[pid]
		if !ok {
			continue
		}

		var deltaEnergyNJ uint64
		if uint64(s.energyNJ) > prev.energyNJ {
			deltaEnergyNJ = uint64(s.energyNJ) - prev.energyNJ
		}
		var deltaCPUNs uint64
		if uint64(s.cpuNs) > prev.cpuNs {
			deltaCPUNs = uint64(s.cpuNs) - prev.cpuNs
		}

		powerMW := (float64(deltaEnergyNJ) / dtSec) / 1e6
		cpuPct := (float64(deltaCPUNs) / dtNs) * 100.0
		memMB := float64(s.physFootprint) / (1024.0 * 1024.0)

		totalMW += powerMW

		if powerMW < 0.05 && cpuPct < 0.1 && memMB < 25.0 {
			continue
		}

		stats = append(stats, ProcessPowerStat{
			PID:        pid,
			Name:       C.GoString(&s.name[0]),
			PowerMW:    powerMW,
			CPUPercent: cpuPct,
			MemoryMB:   memMB,
		})
	}

	if totalMW > 0 {
		for i := range stats {
			stats[i].EnergyShare = (stats[i].PowerMW / totalMW) * 100.0
		}
	}

	prevMacProcs = curSnaps
	prevMacSampleAt = now

	return sortAndCapProcesses(stats, 25)
}
