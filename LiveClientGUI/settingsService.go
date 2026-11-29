package main

import (
	"encoding/json"
	"os"
)

type SettingsService struct{}

func NewSettingsService() *SettingsService {
	return &SettingsService{}
}

func (g *SettingsService) InitializeSettings() error {
	// only run if SETTINGSPATH doesn't exist
	if _, err := os.Stat(SETTINGSPATH); err != nil {
		f, err := os.Create(SETTINGSPATH)

		if err != nil {
			return err
		}

		defer f.Close()

		defaultSettings := map[string]any{
			"username":           "",
			"tagline":            "",
			"vodFolderSizeLimit": 50,
			"puuid":              "",
		}

		settingsJSON, err := json.Marshal(defaultSettings)

		if err != nil {
			return err
		}

		_, err = f.Write(settingsJSON)

		if err != nil {
			return err
		}
	}

	return nil
}

func (g *SettingsService) ReadSettings() (map[string]any, error) {
	contents, err := os.ReadFile(SETTINGSPATH)

	if err != nil {
		return nil, err
	}

	settingsJSON := map[string]any{}

	err = json.Unmarshal(contents, &settingsJSON)

	if err != nil {
		return nil, err
	}

	return settingsJSON, nil
}

func (g *SettingsService) UpdateSettings(newSettings map[string]any) error {
	f, err := os.OpenFile(SETTINGSPATH, os.O_WRONLY, 0644)

	if err != nil {
		return err
	}

	defer f.Close()

	settingsJSON, err := json.Marshal(newSettings)

	if err != nil {
		return err
	}

	_, err = f.Write(settingsJSON)

	if err != nil {
		return err
	}

	return nil
}
