package main

import (
	"context"
	"log"
	"sync"
	"time"
)

const (
	pollInterval = 5 * time.Minute
	stationDelay = 2 * time.Second
)

var pollMu sync.Mutex

func startPoller() {
	startPollerWithContext(context.Background())
}

func startPollerWithContext(ctx context.Context) {
	go func() {
		pollAllStationsWithContext(ctx)

		ticker := time.NewTicker(pollInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				log.Println("poller: stopped")
				return
			case <-ticker.C:
				pollAllStationsWithContext(ctx)
			}
		}
	}()
}

func pollAllStations() {
	pollAllStationsWithContext(context.Background())
}

func pollAllStationsWithContext(ctx context.Context) {
	if !pollMu.TryLock() {
		log.Println("poller: previous poll cycle still running, skipping tick")
		return
	}
	defer pollMu.Unlock()

	pollStationsWith(ctx, stations, fetchWeatherForStation, insertReading, sleepWithContext)
}

func pollStationsWith(
	ctx context.Context,
	stationList []Station,
	fetchFn func(*Station) (*WeatherResponse, error),
	insertFn func(*WeatherResponse) error,
	pauseFn func(context.Context, time.Duration) bool,
) {
	for i, station := range stationList {
		if ctx.Err() != nil {
			return
		}

		s := station
		weather, err := fetchFn(&s)
		if err != nil {
			log.Printf("poller: failed to fetch weather for %s: %v", s.ID, err)
		} else if err := insertFn(weather); err != nil {
			log.Printf("poller: failed to insert reading for %s: %v", s.ID, err)
		} else {
			log.Printf("poller: logged reading for %s (%.1f°F, %s)", s.ID, weather.CurrentTemp, weather.RiskLevel)
		}

		if i < len(stationList)-1 {
			if !pauseFn(ctx, stationDelay) {
				return
			}
		}
	}
}

func sleepWithContext(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}