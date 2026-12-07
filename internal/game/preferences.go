package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"

	"moortuzick/internal/storage"
)

type preferences struct {
	SoundEnabled  bool `json:"sound_enabled"`
	EffectsVolume int  `json:"effects_volume"`
	MusicVolume   int  `json:"music_volume"`
	RedBlood      bool `json:"red_blood"`
}

func loadPreferences() (preferences, error) {
	// Unspecified channel levels in older files retain their original volume.
	defaults := preferences{SoundEnabled: true, EffectsVolume: 100, MusicVolume: 100}
	encoded, err := storage.Read("settings.json")
	if errors.Is(err, fs.ErrNotExist) {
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

func (options preferences) save() error {
	encoded, err := json.MarshalIndent(options, "", "  ")
	if err != nil {
		return err
	}
	if err := storage.Write("settings.json", append(encoded, '\n')); err != nil {
		return fmt.Errorf("сохранение настроек: %w", err)
	}
	return nil
}
