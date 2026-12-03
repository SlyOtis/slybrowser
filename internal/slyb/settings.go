package slyb

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Idle struct {
	UnloadAfterMinutes           int `json:"unload_after_minutes"`
	BackgroundUnloadAfterMinutes int `json:"background_unload_after_minutes"`
	UnloadEveryMinutes           int `json:"unload_every_minutes"`
	AwayAfterMinutes             int `json:"away_after_minutes"`
	BackgroundAfterSeconds       int `json:"background_after_seconds"`
	HeldPauseAfterMinutes        int `json:"held_pause_after_minutes"`
	MemoryPressureAfterMinutes   int `json:"memory_pressure_after_minutes"`
	TabMemoryLimitMB             int `json:"tab_memory_limit_mb"`
	MemoryPressureFreePercent    int `json:"memory_pressure_free_percent"`
}

type Settings struct {
	Slyb   string `json:"slyb"`
	Claude string `json:"claude"`
	Idle   Idle   `json:"idle"`
}

func (idle Idle) filled() Idle {
	for field, value := range map[*int]int{
		&idle.UnloadAfterMinutes:           60,
		&idle.BackgroundUnloadAfterMinutes: 10,
		&idle.UnloadEveryMinutes:           5,
		&idle.AwayAfterMinutes:             5,
		&idle.BackgroundAfterSeconds:       30,
		&idle.HeldPauseAfterMinutes:        15,
		&idle.MemoryPressureAfterMinutes:   10,
		&idle.TabMemoryLimitMB:             1024,
		&idle.MemoryPressureFreePercent:    15,
	} {
		if *field == 0 {
			*field = value
		}
	}
	return idle
}

func settingsPath() (string, error) {
	home, err := Home()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "settings.json"), nil
}

func GetSettings() (Settings, error) {
	path, err := settingsPath()
	if err != nil {
		return Settings{}, err
	}
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return Settings{Idle: Idle{}.filled()}, nil
	}
	if err != nil {
		return Settings{}, err
	}
	var settings Settings
	err = json.Unmarshal(raw, &settings)
	settings.Idle = settings.Idle.filled()
	return settings, err
}

func PutSettings(settings Settings) error {
	path, err := settingsPath()
	if err != nil {
		return err
	}
	raw, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o600)
}

func readJSONFile(path string, out any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}

func writeJSONFile(path string, value any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o600)
}
