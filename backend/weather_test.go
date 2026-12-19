package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCodeToCondition(t *testing.T) {
	tests := []struct {
		code int
		want string
	}{
		{code: 0, want: "Sunny"},
		{code: 1, want: "Partly Cloudy"},
		{code: 2, want: "Partly Cloudy"},
		{code: 3, want: "Cloudy"},
		{code: 45, want: "Foggy"},
		{code: 48, want: "Foggy"},
		{code: 51, want: "Rainy"},
		{code: 65, want: "Rainy"},
		{code: 82, want: "Rainy"},
		{code: 71, want: "Snowy"},
		{code: 85, want: "Snowy"},
		{code: 95, want: "Stormy"},
		{code: 999, want: "Stormy"},
		{code: -1, want: "Cloudy"},
	}

	for _, tc := range tests {
		if got := codeToCondition(tc.code); got != tc.want {
			t.Errorf("codeToCondition(%d) = %q, want %q", tc.code, got, tc.want)
		}
	}
}

func TestRiskLevel(t *testing.T) {
	tests := []struct {
		temp float64
		want string
	}{
		{temp: 20.0, want: "critical"},
		{temp: 28.0, want: "critical"},
		{temp: 28.1, want: "warning"},
		{temp: 32.0, want: "warning"},
		{temp: 32.1, want: "watch"},
		{temp: 36.0, want: "watch"},
		{temp: 36.1, want: "none"},
		{temp: 55.0, want: "none"},
	}

	for _, tc := range tests {
		if got := generalFrost.riskLevel(tc.temp); got != tc.want {
			t.Errorf("riskLevel(%.1f) = %q, want %q", tc.temp, got, tc.want)
		}
	}
}

func TestFetchWeatherForStation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		payload := openMeteoResponse{}
		temp := 30.0
		payload.Current.Temperature2m = &temp
		payload.Current.Precipitation = 0.05
		payload.Current.WindSpeed10m = 8.5
		payload.Current.WeatherCode = 0
		payload.Daily.Time = []string{"2026-12-12", "2026-12-13", "2026-12-14", "2026-12-15"}
		payload.Daily.Temperature2mMin = []float64{25.0, 27.0, 29.0, 31.0}
		payload.Daily.Temperature2mMax = []float64{38.0, 40.0, 41.0, 42.0}
		payload.Daily.WeatherCode = []int{1, 2, 3, 61}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload)
	}))
	defer server.Close()

	origClient := httpClient
	httpClient = server.Client()
	httpClient.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		rewritten := req.Clone(req.Context())
		rewritten.URL.Scheme = "http"
		rewritten.URL.Host = strings.TrimPrefix(server.URL, "http://")
		return http.DefaultTransport.RoundTrip(rewritten)
	})
	defer func() { httpClient = origClient }()

	station := &Station{
		ID:        "pullman-1",
		Latitude:  46.7298,
		Longitude: -117.1817,
	}

	got, err := fetchWeatherForStation(station)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.StationID != "pullman-1" {
		t.Errorf("StationID = %q, want %q", got.StationID, "pullman-1")
	}
	if got.RiskLevel != "warning" {
		t.Errorf("RiskLevel = %q, want %q", got.RiskLevel, "warning")
	}
	if len(got.Forecast) != 3 {
		t.Fatalf("len(Forecast) = %d, want 3", len(got.Forecast))
	}
	if got.Forecast[0].Day != "Sun" || got.Forecast[0].Condition != "Partly Cloudy" {
		t.Errorf("unexpected first forecast day: %+v", got.Forecast[0])
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}
func TestForecastRisk(t *testing.T) {
	if got := forecastRisk([]ForecastDay{{Day: "Sat", Low: 32.1}, {Day: "Sun", Low: 40}}, generalFrost); got != nil {
		t.Errorf("expected nil when every low is above the threshold, got %+v", got)
	}

	got := forecastRisk([]ForecastDay{{Day: "Sat", Low: 31}, {Day: "Sun", Low: 18}, {Day: "Mon", Low: 29}}, generalFrost)
	want := ForecastRisk{
		First:   FrostDay{Day: "Sat", Low: 31, RiskLevel: "warning"},
		Coldest: FrostDay{Day: "Sun", Low: 18, RiskLevel: "critical"},
	}
	if got == nil || *got != want {
		t.Errorf("forecastRisk() = %+v, want %+v", got, want)
	}

	got = forecastRisk([]ForecastDay{{Day: "Sat", Low: 32}}, generalFrost)
	if got == nil || got.First.RiskLevel != "warning" || got.First != got.Coldest {
		t.Errorf("a low of exactly 32 should be a warning, got %+v", got)
	}
}

func TestHourlyOutlook(t *testing.T) {
	temp := func(v float64) *float64 { return &v }
	h := hourlyTemps{
		Time: []string{
			"2026-12-18T16:00", "2026-12-18T22:00", "2026-12-18T23:00",
			"2026-12-19T00:00", "2026-12-19T12:00", "2026-12-19T19:00",
			"2026-12-20T18:00", "2026-12-20T19:00", "2026-12-20T20:00",
		},
		Temperature2m: []*float64{
			temp(30), temp(36), temp(31),
			temp(29), temp(40), temp(28),
			nil, temp(32), temp(27),
		},
	}

	tests := []struct {
		name, date, after string
		low               float64
		start             string
		ok                bool
	}{
		{"ignores hours already past", "2026-12-18", "2026-12-18T17:15", 31, "11 PM", true},
		{"frost carried over from the night before has no start", "2026-12-19", "", 28, "", true},
		{"a missing hour is not treated as 0 degrees", "2026-12-20", "", 27, "7 PM", true},
		{"no data for the date", "2026-12-25", "", 0, "", false},
	}
	for _, tc := range tests {
		low, start, ok := h.outlook(tc.date, tc.after, 32)
		if low != tc.low || start != tc.start || ok != tc.ok {
			t.Errorf("%s: got %v, %q, %v", tc.name, low, start, ok)
		}
	}
}
