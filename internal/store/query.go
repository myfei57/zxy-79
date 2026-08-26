package store

func (s *Store) Count(prefix string) (int, error) {
	keys, err := s.List(prefix)
	if err != nil {
		return 0, err
	}
	return len(keys), nil
}
