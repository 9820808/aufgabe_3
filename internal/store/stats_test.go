package store

import (
	"sync"
	"testing"
	"time"
)

func TestStatsStore_Record_S_A5(t *testing.T) {
	s := NewStatsStore()
	s.Record("norvig", 1000, 2*time.Millisecond)
	s.Record("norvig", 3000, 6*time.Millisecond)

	st := s.Snapshot()["norvig"]
	if st.Requests != 2 || st.Iterations != 4000 || st.TotalDuration != 8*time.Millisecond {
		t.Errorf("unexpected stats: %+v", st)
	}
	if st.NsPerIteration != 2000 {
		t.Errorf("NsPerIteration = %v, want 2000", st.NsPerIteration)
	}
}

func TestStatsStore_SnapshotIsCopy(t *testing.T) {
	s := NewStatsStore()
	s.Record("2darray", 10, time.Microsecond)
	snap := s.Snapshot()
	s.Record("2darray", 10, time.Microsecond)
	if snap["2darray"].Requests != 1 {
		t.Error("snapshot changed after later Record")
	}
}

// S-L7: thread-sicher bei parallelen Zugriffen.
func TestStatsStore_Concurrent_S_L7(t *testing.T) {
	s := NewStatsStore()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); s.Record("norvig", 10, time.Microsecond) }()
		go func() { defer wg.Done(); _ = s.Snapshot() }()
	}
	wg.Wait()
	if got := s.Snapshot()["norvig"].Requests; got != 50 {
		t.Errorf("requests = %d, want 50", got)
	}
}
