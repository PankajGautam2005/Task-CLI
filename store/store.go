// Package store loads and saves tasks as JSON on disk.
package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"taskcli/task"
)

// DefaultPath returns ~/.taskcli.json.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".taskcli.json"), nil
}

// Load reads tasks from path. A missing file means no tasks yet.
func Load(path string) ([]task.Task, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, nil
	}

	var tasks []task.Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

// Save writes tasks to path as indented JSON.
func Save(path string, tasks []task.Task) error {
	if tasks == nil {
		tasks = []task.Task{} // write [] instead of null
	}
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
