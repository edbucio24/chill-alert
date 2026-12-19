package main

import (
	"errors"
	"testing"
	"time"
)

func TestCached(t *testing.T) {
	calls := 0
	fail := true
	get := cached(50*time.Millisecond, func(s *Station) (string, error) {
		calls++
		if fail {
			return "", errors.New("upstream down")
		}
		return s.ID, nil
	})
	a, b := &Station{ID: "a"}, &Station{ID: "b"}

	if _, err := get(a); err == nil {
		t.Fatal("expected the fetch error to be returned")
	}

	fail = false
	for range 3 {
		if got, err := get(a); err != nil || got != "a" {
			t.Fatalf("get(a) = %q, %v", got, err)
		}
	}
	if calls != 2 {
		t.Fatalf("calls = %d, want 2 (one failure, one success, then cached)", calls)
	}

	if got, _ := get(b); got != "b" {
		t.Fatalf("get(b) = %q, stations must not share a cache entry", got)
	}

	time.Sleep(60 * time.Millisecond)
	get(a)
	if calls != 4 {
		t.Fatalf("calls = %d, want 4 (a should be fetched again after the ttl)", calls)
	}
}
