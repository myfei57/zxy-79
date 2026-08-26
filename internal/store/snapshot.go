package store

import (
	"encoding/json"
	"os"
)

func (s *Store) Snapshot() (map[string][]byte, error) {
	keys, err := s.List("")
	if err != nil {
		return nil, err
	}
	snap := make(map[string][]byte, len(keys))
	for _, key := range keys {
		path, err := s.keyPath(key)
		if err != nil {
			return nil, err
		}
		s.mu.Lock()
		data, err := os.ReadFile(path)
		s.mu.Unlock()
		if err != nil {
			return nil, err
		}
		snap[key] = data
	}
	return snap, nil
}

func (s *Store) Restore(snap map[string][]byte) error {
	for key, data := range snap {
		if err := s.Put(key, json.RawMessage(data)); err != nil {
			return err
		}
	}
	return nil
}
