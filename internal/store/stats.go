package store

import (
	"sync"
	"time"
)

// StatsStore hält die Laufzeitstatistik je Verfahren, thread-sicher (S-L7).
type StatsStore struct {
	mu    sync.Mutex
	stats map[string]*MethodStats
}

func NewStatsStore() *StatsStore {
	return &StatsStore{stats: make(map[string]*MethodStats)}
}

// Record fügt eine gemessene Berechnung hinzu.
func (s *StatsStore) Record(method string, iterations int, d time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.stats[method]
	if !ok {
		st = &MethodStats{}
		s.stats[method] = st
	}
	st.Requests++
	st.Iterations += int64(iterations)
	st.TotalDuration += d
	st.NsPerIteration = float64(st.TotalDuration.Nanoseconds()) / float64(st.Iterations)
}

// Snapshot liefert eine Kopie aller Statistiken.
func (s *StatsStore) Snapshot() map[string]MethodStats {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]MethodStats, len(s.stats))
	for k, v := range s.stats {
		out[k] = *v
	}
	return out
}
