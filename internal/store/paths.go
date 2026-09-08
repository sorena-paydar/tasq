package store

import (
	"os"
	"path/filepath"
)

// DataDir resolves the directory tasq stores its data files in, in order of
// precedence:
//  1. $TASQ_DATA_DIR, if set
//  2. $XDG_CONFIG_HOME/tasq, if XDG_CONFIG_HOME is set
//  3. os.UserConfigDir()/tasq
//  4. ~/.tasq, as a last resort
func DataDir() (string, error) {
	if v := os.Getenv("TASQ_DATA_DIR"); v != "" {
		return v, nil
	}
	if v := os.Getenv("XDG_CONFIG_HOME"); v != "" {
		return filepath.Join(v, "tasq"), nil
	}
	if dir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(dir, "tasq"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".tasq"), nil
}

// TasksFile returns the path to tasq's task data file, under DataDir().
func TasksFile() (string, error) {
	dir, err := DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "tasks.json"), nil
}
