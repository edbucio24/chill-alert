package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestWithBackup(t *testing.T) {
	ok := func(value string) func(*Station) (string, error) {
		return func(*Station) (string, error) { return value, nil }
	}
	fail := func(message string) func(*Station) (string, error) {
		return func(*Station) (string, error) { return "", errors.New(message) }
	}
	s := &Station{ID: "test"}

	if got, err := withBackup(ok("main"), fail("unused"))(s); got != "main" || err != nil {
		t.Errorf("working primary: got %q, %v", got, err)
	}
	if got, err := withBackup(fail("limit"), ok("backup"))(s); got != "backup" || err != nil {
		t.Errorf("failed primary: got %q, %v", got, err)
	}
	_, err := withBackup(fail("limit"), fail("down"))(s)
	if err == nil || !strings.Contains(err.Error(), "limit") || !strings.Contains(err.Error(), "down") {
		t.Errorf("both failed: error should mention both, got %v", err)
	}
}

func TestNWSWeatherCode(t *testing.T) {
	tests := map[string]string{
		"Sunny": "Sunny", "Clear": "Sunny", "Mostly Clear": "Partly Cloudy", "Mostly Cloudy": "Cloudy",
		"Patchy Fog": "Foggy", "Rain Likely": "Rainy", "Chance Snow Showers": "Snowy",
		"Slight Chance Light Rain": "Cloudy", "Showers And Thunderstorms": "Stormy",
	}
	for text, want := range tests {
		if got := codeToCondition(nwsWeatherCode(text)); got != want {
			t.Errorf("%q = %q, want %q", text, got, want)
		}
	}
}

func TestNWSForecast(t *testing.T) {
	zone := time.FixedZone("PST", -8*60*60)
	start := time.Now().In(zone).Truncate(time.Hour)
	var periods []map[string]any
	// One hour already past, then 4 days that cool by half a degree an hour.
	for i := -1; i < 96; i++ {
		periods = append(periods, map[string]any{
			"startTime": start.Add(time.Duration(i) * time.Hour).Format(time.RFC3339), "isDaytime": false,
			"temperature": 60 - i/2, "temperatureUnit": "F",
			"dewpoint":  map[string]any{"unitCode": "wmoUnit:degC", "value": -5},
			"windSpeed": "5 to 10 mph", "shortForecast": "Mostly Clear",
		})
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != nwsUserAgent {
			t.Errorf("missing User-Agent on %s", r.URL.Path)
		}
		body := map[string]any{"periods": periods}
		if strings.HasPrefix(r.URL.Path, "/points/") {
			if r.URL.Path != "/points/46.5,-118.343" {
				t.Errorf("unexpected path %s", r.URL.Path)
			}
			body = map[string]any{"forecastHourly": "https://api.weather.gov/hourly"}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"properties": body})
	}))
	defer server.Close()

	original := httpClient
	defer func() { httpClient = original }()
	httpClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		r = r.Clone(r.Context())
		r.URL.Scheme, r.URL.Host = "http", strings.TrimPrefix(server.URL, "http://")
		return http.DefaultTransport.RoundTrip(r)
	})}

	station := &Station{ID: "nws-test", Latitude: 46.5, Longitude: -118.3430}
	raw, err := fetchNWSForecast(station)
	if err != nil {
		t.Fatal(err)
	}
	got := buildWeather(station, raw, generalFrost)
	if got.CurrentTemp != 60 || got.Wind != 10 || got.Source != sourceNWS || len(got.Forecast) != 3 {
		t.Errorf("unexpected weather: %+v", got)
	}
	if got.Precip != nil {
		t.Error("precipitation should be missing, not 0")
	}
	if got.ForecastRisk == nil || got.ForecastRisk.First.StartsAt == "" {
		t.Errorf("expected a frost warning with a start time, got %+v", got.ForecastRisk)
	}

	points, err := fetchNWSHourly(station)
	if err != nil || len(points) != nwsChartHours {
		t.Fatalf("got %d chart points, %v", len(points), err)
	}
	if points[0].Precipitation != nil || points[0].DewPoint == nil || *points[0].DewPoint != 23 {
		t.Errorf("unexpected chart point: %+v", points[0])
	}
}
