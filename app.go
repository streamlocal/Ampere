package main

import (
	"context"
	"fmt"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

// GetBatteryStats returns the current battery statistics
func (a *App) GetBatteryStats() BatteryStats {
	return GetBatteryInfo()
}

// GetSystemTemperatures returns thermal sensor temperatures mapped to components
func (a *App) GetSystemTemperatures() []TemperatureStat {
	return GetThermalInfo()
}

// GetProcessPowerStats returns top processes sorted by current power consumption
func (a *App) GetProcessPowerStats() []ProcessPowerStat {
	return GetProcessPowerInfo()
}
