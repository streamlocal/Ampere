package main

import "sort"

// BatteryStats represents the battery metrics sent to the frontend.
type BatteryStats struct {
	ChargeRate       int     `json:"chargeRate"`       // mW (positive when charging, negative when discharging)
	Voltage          float64 `json:"voltage"`          // V
	PowerState       string  `json:"powerState"`       // "Charging", "Discharging", "AC Plugged In", "Unknown"
	CurrentLevel     int     `json:"currentLevel"`     // %
	FullCapacity     int     `json:"fullCapacity"`     // mWh
	TimeRemainingMin int     `json:"timeRemainingMin"` // minutes of battery life remaining (-1 if N/A)
	IsBatteryPresent bool    `json:"isBatteryPresent"` // boolean
}

// TemperatureStat represents a single thermal sensor reading sent to the frontend.
type TemperatureStat struct {
	Name        string  `json:"name"`
	TempCelsius float64 `json:"tempCelsius"`
	State       string  `json:"state"`
}

// ProcessPowerStat represents per-process power, CPU, and memory usage.
type ProcessPowerStat struct {
	PID         int     `json:"pid"`
	Name        string  `json:"name"`
	PowerMW     float64 `json:"powerMW"`
	EnergyShare float64 `json:"energyShare"`
	CPUPercent  float64 `json:"cpuPercent"`
	MemoryMB    float64 `json:"memoryMB"`
}

func classifyTempState(celsius float64) string {
	switch {
	case celsius < 10:
		return "Cold"
	case celsius < 25:
		return "Cool"
	case celsius < 55:
		return "Normal"
	case celsius < 75:
		return "Warm"
	case celsius < 90:
		return "Hot"
	default:
		return "Extremely Hot"
	}
}

func sortAndCapProcesses(stats []ProcessPowerStat, limit int) []ProcessPowerStat {
	sort.Slice(stats, func(i, j int) bool {
		if stats[i].PowerMW != stats[j].PowerMW {
			return stats[i].PowerMW > stats[j].PowerMW
		}
		if stats[i].CPUPercent != stats[j].CPUPercent {
			return stats[i].CPUPercent > stats[j].CPUPercent
		}
		return stats[i].MemoryMB > stats[j].MemoryMB
	})
	if limit > 0 && len(stats) > limit {
		return stats[:limit]
	}
	return stats
}
