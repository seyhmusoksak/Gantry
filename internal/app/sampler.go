package app

import (
	"sync"
	"time"
)

// cpuSampler converts growing CPU times into percentages from the difference between two samples.
type cpuSampler struct {
	mu   sync.Mutex
	last map[string]cpuSample
}

type cpuSample struct {
	at      time.Time
	seconds map[string]float64
}

// percent stores the new sample for key; it returns nil for entries missing from the previous sample.
func (s *cpuSampler) percent(key string, now time.Time, seconds map[string]float64) func(id string) *float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	prev := s.last[key]
	if s.last == nil {
		s.last = map[string]cpuSample{}
	}
	s.last[key] = cpuSample{now, seconds}
	elapsed := now.Sub(prev.at).Seconds()
	return func(id string) *float64 {
		before, ok := prev.seconds[id]
		if !ok || elapsed <= 0 || seconds[id] < before {
			return nil
		}
		p := (seconds[id] - before) / elapsed * 100
		return &p
	}
}
