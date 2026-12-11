//go:build windows

package main

import (
	"sort"
	"strings"

	"github.com/yusufpapurcu/wmi"
)

type ThermalZone struct {
	Name        string
	Temperature uint32
}

// GetThermalInfo returns Windows WMI thermal zone temperatures mapped to components.
func GetThermalInfo() []TemperatureStat {
	var thermalZones []ThermalZone
	err := wmi.Query("SELECT Name, Temperature FROM Win32_PerfFormattedData_Counters_ThermalZoneInformation", &thermalZones)

	stats := []TemperatureStat{}
	if err != nil || len(thermalZones) == 0 {
		return stats
	}

	for _, tz := range thermalZones {
		celsius := float64(tz.Temperature) - 273.15

		friendlyName := tz.Name
		if strings.Contains(tz.Name, "TZ0") {
			friendlyName = "Ambient / Battery"
		} else if strings.Contains(tz.Name, "TZS1") {
			friendlyName = "System / Memory"
		} else if strings.Contains(tz.Name, "TZS0") {
			friendlyName = "CPU / GPU"
		}

		stats = append(stats, TemperatureStat{
			Name:        friendlyName,
			TempCelsius: celsius,
			State:       classifyTempState(celsius),
		})
	}

	sort.Slice(stats, func(i, j int) bool {
		return stats[i].TempCelsius > stats[j].TempCelsius
	})

	return stats
}
