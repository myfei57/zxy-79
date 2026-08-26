package audit

func (s *Service) Entries(limit int) ([]Entry, error) {
	keys, err := s.store.List("audit")
	if err != nil {
		return nil, err
	}
	if limit > 0 && len(keys) > limit {
		keys = keys[len(keys)-limit:]
	}
	entries := make([]Entry, 0, len(keys))
	for _, key := range keys {
		var entry Entry
		ok, err := s.store.Get(key, &entry)
		if err != nil {
			return nil, err
		}
		if ok {
			entries = append(entries, entry)
		}
	}
	return entries, nil
}
