//go:build darwin

package main

import (
	"encoding/json"
	"os"
	"testing"
	"time"
)

func TestMacBatteryAndThermalInfo(t *testing.T) {
	batt := GetBatteryInfo()
	bJSON, err := json.MarshalIndent(batt, "", "  ")
	if err != nil {
		t.Fatalf("failed to marshal BatteryStats: %v", err)
	}
	t.Logf("BatteryStats:\n%s", string(bJSON))

	if batt.IsBatteryPresent {
		if batt.CurrentLevel < 0 || batt.CurrentLevel > 100 {
			t.Errorf("CurrentLevel out of range: %d", batt.CurrentLevel)
		}
		if batt.Voltage <= 0 {
			t.Errorf("expected positive Voltage, got %v", batt.Voltage)
		}
		if batt.FullCapacity <= 0 {
			t.Errorf("expected positive FullCapacity (mWh), got %d", batt.FullCapacity)
		}
		if batt.PowerState == "Unknown" {
			t.Errorf("expected known PowerState, got Unknown")
		}
	}

	temps := GetThermalInfo()
	tJSON, err := json.MarshalIndent(temps, "", "  ")
	if err != nil {
		t.Fatalf("failed to marshal TemperatureStat: %v", err)
	}
	t.Logf("TemperatureStats (%d sensors):\n%s", len(temps), string(tJSON))

	if len(temps) == 0 {
		if os.Getenv("CI") != "" {
			t.Logf("skipping thermal sensor count assertion in CI VM")
		} else {
			t.Errorf("expected at least one thermal sensor reading")
		}
	}
	for i := 1; i < len(temps); i++ {
		if temps[i].TempCelsius > temps[i-1].TempCelsius {
			t.Errorf("temps not sorted descending at index %d: %v > %v", i, temps[i].TempCelsius, temps[i-1].TempCelsius)
		}
	}
}

func TestLiveOneSecondPowerUpdates(t *testing.T) {
	seen := map[int]bool{}
	for i := 0; i < 4; i++ {
		b := GetBatteryInfo()
		t.Logf("t=%ds: state=%s rate=%dmW voltage=%.3fV time=%dmin", i, b.PowerState, b.ChargeRate, b.Voltage, b.TimeRemainingMin)
		seen[b.ChargeRate] = true
		if i < 3 {
			time.Sleep(1 * time.Second)
		}
	}
	if len(seen) < 2 {
		t.Logf("warning: chargeRate did not change across 4s (unique=%d)", len(seen))
	}
}

func TestMacProcessPowerInfo(t *testing.T) {
	procs := GetProcessPowerInfo()
	if len(procs) == 0 {
		t.Fatalf("expected at least one process power entry")
	}
	pJSON, err := json.MarshalIndent(procs[:minInt(5, len(procs))], "", "  ")
	if err != nil {
		t.Fatalf("failed to marshal ProcessPowerStat: %v", err)
	}
	t.Logf("Top ProcessPowerStats (%d total):\n%s", len(procs), string(pJSON))
	for i := 1; i < len(procs); i++ {
		if procs[i].PowerMW > procs[i-1].PowerMW {
			t.Errorf("processes not sorted descending by PowerMW at index %d: %v > %v", i, procs[i].PowerMW, procs[i-1].PowerMW)
		}
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
