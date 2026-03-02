package metrics

import (
	"sync"
)

type TokenMetrics struct {
	TTFTSum            float64
	LatencySum         float64
	TPSSum             float64
	InputTokensSum     int
	OutputTokensSum    int
	RetryCount         int
	Count              int
	ValidationFailures int
}

type Store struct {
	mu      sync.RWMutex
	metrics map[string]*TokenMetrics // key can be temperature
}

func NewStore() *Store {
	return &Store{
		metrics: make(map[string]*TokenMetrics),
	}
}

func (s *Store) Record(temp string, ttft, latency, tps float64, input, output, retry int, passed bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	m, ok := s.metrics[temp]
	if !ok {
		m = &TokenMetrics{}
		s.metrics[temp] = m
	}

	m.TTFTSum += ttft
	m.LatencySum += latency
	m.TPSSum += tps
	m.InputTokensSum += input
	m.OutputTokensSum += output
	m.RetryCount += retry
	m.Count++
	if !passed {
		m.ValidationFailures++
	}
}

func (s *Store) GetStats() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	stats := make(map[string]interface{})
	for temp, m := range s.metrics {
		if m.Count == 0 {
			continue
		}
		stats[temp] = map[string]interface{}{
			"avg_ttft_ms":         m.TTFTSum / float64(m.Count),
			"avg_latency_ms":      m.LatencySum / float64(m.Count),
			"avg_tokens_per_sec":  m.TPSSum / float64(m.Count),
			"total_input_tokens":  m.InputTokensSum,
			"total_output_tokens": m.OutputTokensSum,
			"retry_rate":          float64(m.RetryCount) / float64(m.Count),
			"failure_rate":        float64(m.ValidationFailures) / float64(m.Count),
			"count":               m.Count,
		}
	}
	return stats
}
