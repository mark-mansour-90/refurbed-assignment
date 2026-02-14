package cache

import (
	"sync/atomic"
	"time"
)

// Snapshot is a read-optimized cache.
// Reads never block. Refresh swaps the entire snapshot atomically.
type Snapshot[T any] struct {
	ttl        time.Duration
	value      atomic.Value // stores T
	lastUpdate atomic.Int64 // unix nanos
}

func NewSnapshot[T any](ttl time.Duration) *Snapshot[T] {
	return &Snapshot[T]{ttl: ttl}
}

func (s *Snapshot[T]) Store(v T) {
	s.value.Store(v)
	s.lastUpdate.Store(time.Now().UnixNano())
}

func (s *Snapshot[T]) Load() (T, bool) {
	raw := s.value.Load()
	if raw == nil {
		var zero T
		return zero, false
	}
	return raw.(T), true
}

func (s *Snapshot[T]) LastUpdated() time.Time {
	nanos := s.lastUpdate.Load()
	if nanos == 0 {
		return time.Time{}
	}
	return time.Unix(0, nanos)
}

// StartRefresh refreshes on a fixed interval in a background goroutine.
// If refresh fails, the previous snapshot remains served.
func (s *Snapshot[T]) StartRefresh(refresh func() (T, error), onError func(error)) {
	ticker := time.NewTicker(s.ttl)

	go func() {
		defer ticker.Stop()
		for range ticker.C {
			v, err := refresh()
			if err != nil {
				if onError != nil {
					onError(err)
				}
				continue
			}
			s.Store(v)
		}
	}()
}
