package main

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestPollStationsWith_SuccessAndSpacing(t *testing.T) {
	inputStations := []Station{
		{ID: "station-1"},
		{ID: "station-2"},
		{ID: "station-3"},
	}

	var fetchedIDs []string
	var insertedIDs []string
	var pauses []time.Duration

	fetchFn := func(s *Station) (*WeatherResponse, error) {
		fetchedIDs = append(fetchedIDs, s.ID)
		return &WeatherResponse{
			StationID:   s.ID,
			CurrentTemp: 30.0,
			RiskLevel:   "warning",
		}, nil
	}

	insertFn := func(w *WeatherResponse) error {
		insertedIDs = append(insertedIDs, w.StationID)
		return nil
	}

	pauseFn := func(_ context.Context, d time.Duration) bool {
		pauses = append(pauses, d)
		return true
	}

	pollStationsWith(context.Background(), inputStations, fetchFn, insertFn, pauseFn)

	wantIDs := []string{"station-1", "station-2", "station-3"}
	if !reflect.DeepEqual(fetchedIDs, wantIDs) {
		t.Fatalf("fetchedIDs = %v, want %v", fetchedIDs, wantIDs)
	}
	if !reflect.DeepEqual(insertedIDs, wantIDs) {
		t.Fatalf("insertedIDs = %v, want %v", insertedIDs, wantIDs)
	}
	wantPauses := []time.Duration{stationDelay, stationDelay}
	if !reflect.DeepEqual(pauses, wantPauses) {
		t.Fatalf("pauses = %v, want %v", pauses, wantPauses)
	}
}

func TestPollStationsWith_ErrorIsolation(t *testing.T) {
	inputStations := []Station{
		{ID: "fetch-fail"},
		{ID: "insert-fail"},
		{ID: "ok"},
	}

	var insertedIDs []string
	pauseCount := 0

	fetchFn := func(s *Station) (*WeatherResponse, error) {
		if s.ID == "fetch-fail" {
			return nil, errors.New("upstream timeout")
		}
		return &WeatherResponse{StationID: s.ID, CurrentTemp: 34.0, RiskLevel: "watch"}, nil
	}

	insertFn := func(w *WeatherResponse) error {
		if w.StationID == "insert-fail" {
			return errors.New("db write error")
		}
		insertedIDs = append(insertedIDs, w.StationID)
		return nil
	}

	pauseFn := func(_ context.Context, _ time.Duration) bool {
		pauseCount++
		return true
	}

	pollStationsWith(context.Background(), inputStations, fetchFn, insertFn, pauseFn)

	wantInserted := []string{"ok"}
	if !reflect.DeepEqual(insertedIDs, wantInserted) {
		t.Fatalf("insertedIDs = %v, want %v", insertedIDs, wantInserted)
	}
	if pauseCount != 2 {
		t.Fatalf("pauseCount = %d, want 2", pauseCount)
	}
}

func TestPollStationsWith_StopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	inputStations := []Station{
		{ID: "station-1"},
		{ID: "station-2"},
	}

	var fetchedIDs []string
	fetchFn := func(s *Station) (*WeatherResponse, error) {
		fetchedIDs = append(fetchedIDs, s.ID)
		return &WeatherResponse{StationID: s.ID}, nil
	}
	insertFn := func(*WeatherResponse) error { return nil }
	pauseFn := func(_ context.Context, _ time.Duration) bool {
		cancel()
		return false
	}

	pollStationsWith(ctx, inputStations, fetchFn, insertFn, pauseFn)

	wantIDs := []string{"station-1"}
	if !reflect.DeepEqual(fetchedIDs, wantIDs) {
		t.Fatalf("fetchedIDs = %v, want %v", fetchedIDs, wantIDs)
	}
}

func TestSleepWithContext(t *testing.T) {
	if !sleepWithContext(context.Background(), 5*time.Millisecond) {
		t.Fatal("expected sleepWithContext to return true after timer completes")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if sleepWithContext(ctx, 5*time.Second) {
		t.Fatal("expected sleepWithContext to return false when context is canceled")
	}
}
