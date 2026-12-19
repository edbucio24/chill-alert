package main

import (
	"sync"
	"time"
)

// cached wraps a fetch function so each station is fetched at most once per ttl.
// Errors are not cached, so a failed request is retried on the next call.
func cached[T any](ttl time.Duration, fetch func(*Station) (T, error)) func(*Station) (T, error) {
	type entry struct {
		value   T
		expires time.Time
	}

	var mu sync.Mutex
	entries := map[string]entry{}

	return func(station *Station) (T, error) {
		mu.Lock()
		saved, ok := entries[station.ID]
		mu.Unlock()
		if ok && time.Now().Before(saved.expires) {
			return saved.value, nil
		}

		value, err := fetch(station)
		if err != nil {
			return value, err
		}

		mu.Lock()
		entries[station.ID] = entry{value: value, expires: time.Now().Add(ttl)}
		mu.Unlock()
		return value, nil
	}
}
