package metrics

import (
	"testing"
)

func TestStore_RecordAndGetStats(t *testing.T) {
	s := NewStore()

	// Record some metrics for temperature "0.7"
	s.Record("0.7", 100.0, 500.0, 50.0, 10, 50, 0, true)
	s.Record("0.7", 120.0, 600.0, 45.0, 10, 55, 1, true)

	// Record some metrics for temperature "1.0"
	s.Record("1.0", 150.0, 800.0, 30.0, 12, 60, 2, false)

	stats := s.GetStats()

	// Check 0.7 stats
	s07, ok := stats["0.7"].(map[string]interface{})
	if !ok {
		t.Fatal("stats for 0.7 not found or invalid type")
	}

	if s07["count"] != 2 {
		t.Errorf("expected count 2, got %v", s07["count"])
	}
	if s07["avg_ttft_ms"] != 110.0 {
		t.Errorf("expected avg_ttft_ms 110.0, got %v", s07["avg_ttft_ms"])
	}
	if s07["retry_rate"] != 0.5 {
		t.Errorf("expected retry_rate 0.5, got %v", s07["retry_rate"])
	}
	if s07["failure_rate"] != 0.0 {
		t.Errorf("expected failure_rate 0.0, got %v", s07["failure_rate"])
	}

	// Check 1.0 stats
	s10, ok := stats["1.0"].(map[string]interface{})
	if !ok {
		t.Fatal("stats for 1.0 not found or invalid type")
	}

	if s10["count"] != 1 {
		t.Errorf("expected count 1, got %v", s10["count"])
	}
	if s10["failure_rate"] != 1.0 {
		t.Errorf("expected failure_rate 1.0, got %v", s10["failure_rate"])
	}
}

func TestStore_Concurrency(t *testing.T) {
	s := NewStore()
	const iterations = 100
	done := make(chan bool)

	for i := 0; i < iterations; i++ {
		go func() {
			s.Record("0.7", 100.0, 500.0, 50.0, 10, 50, 0, true)
			done <- true
		}()
	}

	for i := 0; i < iterations; i++ {
		<-done
	}

	stats := s.GetStats()
	s07 := stats["0.7"].(map[string]interface{})
	if s07["count"] != iterations {
		t.Errorf("expected count %d, got %v", iterations, s07["count"])
	}
}
