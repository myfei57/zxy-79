package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

var (
	ErrNotFound   = errors.New("record not found")
	ErrInvalidKey = errors.New("invalid record key")
)

type Store struct {
	dir string
	mu  sync.Mutex
}

func New(dir string) (*Store, error) {
	if dir == "" {
		dir = filepath.Join(os.TempDir(), "biogas-store")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Store{dir: dir}, nil
}

func (s *Store) Dir() string {
	return s.dir
}

func (s *Store) keyPath(key string) (string, error) {
	if key == "" || strings.Contains(key, "..") || strings.Contains(key, "\\") {
		return "", ErrInvalidKey
	}
	return filepath.Join(s.dir, filepath.FromSlash(key)+".json"), nil
}

func (s *Store) Put(key string, value any) error {
	path, err := s.keyPath(key)
	if err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func (s *Store) PutSeq(prefix string, value any) (string, error) {
	stamp := time.Now().UTC().UnixNano()
	key := fmt.Sprintf("%s/%020d", strings.TrimSuffix(prefix, "/"), stamp)
	if err := s.Put(key, value); err != nil {
		return "", err
	}
	return key, nil
}

func (s *Store) Get(key string, out any) (bool, error) {
	path, err := s.keyPath(key)
	if err != nil {
		return false, err
	}
	s.mu.Lock()
	data, err := os.ReadFile(path)
	s.mu.Unlock()
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	if err := json.Unmarshal(data, out); err != nil {
		return false, err
	}
	return true, nil
}

func (s *Store) List(prefix string) ([]string, error) {
	prefix = strings.TrimSuffix(prefix, "/")
	keys := make([]string, 0)
	s.mu.Lock()
	defer s.mu.Unlock()
	err := filepath.WalkDir(s.dir, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		if !strings.HasSuffix(entry.Name(), ".json") {
			return nil
		}
		rel, err := filepath.Rel(s.dir, path)
		if err != nil {
			return err
		}
		key := strings.TrimSuffix(filepath.ToSlash(rel), ".json")
		if prefix == "" || strings.HasPrefix(key, prefix+"/") {
			keys = append(keys, key)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(keys)
	return keys, nil
}

func (s *Store) Latest(prefix string, out any) (bool, error) {
	keys, err := s.List(prefix)
	if err != nil {
		return false, err
	}
	if len(keys) == 0 {
		return false, nil
	}
	found, err := s.Get(keys[len(keys)-1], out)
	if err != nil {
		return false, err
	}
	return found, nil
}
