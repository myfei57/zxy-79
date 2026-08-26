package audit

import "sort"

type TopicStat struct {
	Topic string `json:"topic"`
	Count int    `json:"count"`
}

func (s *Service) TopicStats() ([]TopicStat, error) {
	entries, err := s.Entries(0)
	if err != nil {
		return nil, err
	}
	counts := make(map[string]int)
	for _, entry := range entries {
		counts[entry.Topic]++
	}
	stats := make([]TopicStat, 0, len(counts))
	for topic, count := range counts {
		stats = append(stats, TopicStat{Topic: topic, Count: count})
	}
	sort.Slice(stats, func(i, j int) bool {
		if stats[i].Count == stats[j].Count {
			return stats[i].Topic < stats[j].Topic
		}
		return stats[i].Count > stats[j].Count
	})
	return stats, nil
}
