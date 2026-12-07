//go:build !js

// Package storage persists application data using files or browser storage.
package storage

import (
	"fmt"
	"os"
	"path/filepath"
)

func dataPath(name string) (string, error) {
	directory, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("папка настроек пользователя: %w", err)
	}
	return filepath.Join(directory, "Moortuzick", name), nil
}

// Read returns the saved contents, or an error matching fs.ErrNotExist.
func Read(name string) ([]byte, error) {
	path, err := dataPath(name)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

// Write replaces the destination only after all new contents reach disk.
func Write(name string, data []byte) error {
	path, err := dataPath(name)
	if err != nil {
		return err
	}
	return writeFile(path, data)
}

func writeFile(path string, data []byte) error {
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(directory, filepath.Base(path)+"-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err = file.Write(data); err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
