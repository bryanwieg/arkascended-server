package cliupdate

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/goccy/go-yaml"
)

const (
	settingsFile  = "config.yaml"
	autoUpdateKey = "auto_update"
)

// LoadAutoUpdate reads the project's saved auto-update choice; a missing file or key is off without an error.
// An unreadable or invalid file is off with a one-line error naming it.
func LoadAutoUpdate(stateDir string) (bool, error) {
	path := filepath.Join(stateDir, settingsFile)
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("unreadable settings file: %w", err)
	}
	var settings map[string]any
	if err := yaml.Unmarshal(data, &settings); err != nil {
		return false, fmt.Errorf("invalid settings file %s: %s", path, yaml.FormatError(err, false, false))
	}
	if settings == nil {
		return false, fmt.Errorf("invalid settings file %s: not a YAML mapping", path)
	}
	value, present := settings[autoUpdateKey]
	if !present {
		return false, nil
	}
	enabled, ok := value.(bool)
	if !ok {
		return false, fmt.Errorf("invalid settings file %s: %s must be true or false", path, autoUpdateKey)
	}
	return enabled, nil
}

// SaveAutoUpdate replaces the settings file with one holding only this choice, so other keys and comments are lost.
// The file is world-readable, as the scheduler may run as another user.
func SaveAutoUpdate(stateDir string, enabled bool) error {
	data, err := yaml.Marshal(map[string]bool{autoUpdateKey: enabled})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(stateDir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(stateDir, settingsFile+".*.tmp")
	if err != nil {
		return err
	}
	_, writeErr := tmp.Write(data)
	// CreateTemp makes the file 0600; Chmod also overrides the umask.
	err = errors.Join(writeErr, tmp.Chmod(0o644), tmp.Close())
	if err == nil {
		err = os.Rename(tmp.Name(), filepath.Join(stateDir, settingsFile))
	}
	if err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	return nil
}
