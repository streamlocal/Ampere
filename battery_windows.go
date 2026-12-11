//go:build windows

package main

import (
	"sync"
	"syscall"
	"unsafe"

	"github.com/yusufpapurcu/wmi"
)

var (
	powrprof               = syscall.NewLazyDLL("powrprof.dll")
	callNtPowerInformation = powrprof.NewProc("CallNtPowerInformation")

	wmiBatteryOnce     sync.Once
	cachedDesignVoltV  float64
	cachedWmiFullCap   int
)

const (
	SystemBatteryState   = 5
	batteryUnknownRate   = -2147483648 // 0x80000000 as int32 (BATTERY_UNKNOWN_RATE)
)

type SYSTEM_BATTERY_STATE struct {
	AcOnLine          byte
	BatteryPresent    byte
	Charging          byte
	Discharging       byte
	Spare1            [3]byte
	Tag               byte
	MaxCapacity       uint32
	RemainingCapacity uint32
	Rate              int32
	EstimatedTime     uint32
	DefaultAlert1     uint32
	DefaultAlert2     uint32
}

type Win32_Battery struct {
	FullChargeCapacity uint32
	DesignVoltage      uint64
}

func loadStaticWMIBatteryInfo() {
	wmiBatteryOnce.Do(func() {
		var wmiStats []Win32_Battery
		err := wmi.Query("SELECT FullChargeCapacity, DesignVoltage FROM Win32_Battery", &wmiStats)
		if err == nil && len(wmiStats) > 0 {
			b := wmiStats[0]
			cachedWmiFullCap = int(b.FullChargeCapacity)
			cachedDesignVoltV = float64(b.DesignVoltage) / 1000.0
		}
	})
}

// GetBatteryInfo queries CallNtPowerInformation for real-time rates and caches static WMI design values.
func GetBatteryInfo() BatteryStats {
	stats := BatteryStats{
		IsBatteryPresent: false,
		PowerState:       "Unknown",
		TimeRemainingMin: -1,
	}

	var state SYSTEM_BATTERY_STATE
	ret, _, _ := callNtPowerInformation.Call(
		uintptr(SystemBatteryState),
		0,
		0,
		uintptr(unsafe.Pointer(&state)),
		uintptr(unsafe.Sizeof(state)),
	)

	if ret == 0 && state.BatteryPresent != 0 {
		stats.IsBatteryPresent = true
		if state.Rate != batteryUnknownRate {
			stats.ChargeRate = int(state.Rate)
		}
		stats.FullCapacity = int(state.MaxCapacity)

		if state.MaxCapacity > 0 {
			stats.CurrentLevel = int(float64(state.RemainingCapacity) / float64(state.MaxCapacity) * 100)
		}

		if state.Charging != 0 {
			stats.PowerState = "Charging"
			if stats.ChargeRate < 0 {
				stats.ChargeRate = -stats.ChargeRate
			}
		} else if state.Discharging != 0 {
			stats.PowerState = "Discharging"
			if stats.ChargeRate > 0 {
				stats.ChargeRate = -stats.ChargeRate
			}
		} else if state.AcOnLine != 0 {
			stats.PowerState = "AC Plugged In"
		}

		absRate := stats.ChargeRate
		if absRate < 0 {
			absRate = -absRate
		}
		if absRate > 0 {
			if state.Charging != 0 {
				remaining := int(state.MaxCapacity) - int(state.RemainingCapacity)
				if remaining > 0 {
					hours := float64(remaining) / float64(absRate)
					stats.TimeRemainingMin = int(hours * 60)
				} else {
					stats.TimeRemainingMin = 0
				}
			} else if state.Discharging != 0 && state.RemainingCapacity > 0 {
				hours := float64(state.RemainingCapacity) / float64(absRate)
				stats.TimeRemainingMin = int(hours * 60)
			}
		}
	}

	loadStaticWMIBatteryInfo()
	if stats.FullCapacity == 0 {
		stats.FullCapacity = cachedWmiFullCap
	}
	stats.Voltage = cachedDesignVoltV

	return stats
}
