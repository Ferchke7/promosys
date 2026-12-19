package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// DiskStore provides thread-safe atomic file persistence (write-temp + fsync + rename)
// so production state survives container restarts without corrupting JSON files.
type DiskStore struct {
	dir string
	mu  sync.Mutex
}

func NewDiskStore(dir string) *DiskStore {
	if dir != "" {
		_ = os.MkdirAll(dir, 0o755)
	}
	return &DiskStore{dir: dir}
}

func (s *DiskStore) SaveJSON(filename string, v any) error {
	if s.dir == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return err
	}

	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}

	finalPath := filepath.Join(s.dir, filename)
	tmpPath := finalPath + ".tmp"

	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(raw); err != nil {
		_ = f.Close()
		return err
	}
	_ = f.Sync()
	if err := f.Close(); err != nil {
		return err
	}

	return os.Rename(tmpPath, finalPath)
}

func (s *DiskStore) LoadJSON(filename string, dst any) (bool, error) {
	if s.dir == "" {
		return false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	finalPath := filepath.Join(s.dir, filename)
	raw, err := os.ReadFile(finalPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return false, err
	}
	return true, nil
}

func (s *DiskStore) Delete(filename string) error {
	if s.dir == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	err := os.Remove(filepath.Join(s.dir, filename))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
