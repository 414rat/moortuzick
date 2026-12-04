package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type preferences struct {
	SoundEnabled  bool `json:"sound_enabled"`
	EffectsVolume int  `json:"effects_volume"`
	MusicVolume   int  `json:"music_volume"`
	RedBlood      bool `json:"red_blood"`
}

func preferencesPath() (string, error) {
	directory, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("папка настроек пользователя: %w", err)
	}
	return filepath.Join(directory, "Moortuzick", "settings.json"), nil
}

func loadPreferences() (preferences, error) {
	// Unspecified channel levels in older files retain their original volume.
	defaults := preferences{SoundEnabled: true, EffectsVolume: 100, MusicVolume: 100}
	path, err := preferencesPath()
	if err != nil {
		return defaults, err
	}
	encoded, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return defaults, nil
	}
	if err != nil {
		return defaults, fmt.Errorf("чтение настроек: %w", err)
	}
	options := defaults
	if err := json.Unmarshal(encoded, &options); err != nil {
		return defaults, fmt.Errorf("формат настроек: %w", err)
	}
	options.EffectsVolume = max(0, min(100, options.EffectsVolume))
	options.MusicVolume = max(0, min(100, options.MusicVolume))
	return options, nil
}

// Replace the settings file only after the new contents are fully written.
func (options preferences) save() error {
	path, err := preferencesPath()
	if err != nil {
		return err
	}
	encoded, err := json.MarshalIndent(options, "", "  ")
	if err != nil {
		return err
	}
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0700); err != nil {
		return fmt.Errorf("создание папки настроек: %w", err)
	}
	file, err := os.CreateTemp(directory, "settings-*.tmp")
	if err != nil {
		return fmt.Errorf("создание файла настроек: %w", err)
	}
	defer os.Remove(file.Name())
	if _, err = file.Write(append(encoded, '\n')); err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("запись настроек: %w", err)
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("сохранение настроек: %w", err)
	}
	return nil
}
