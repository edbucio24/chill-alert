package main

import "testing"

func TestNightRisk(t *testing.T) {
	list := func(values ...float64) []*float64 {
		out := make([]*float64, len(values))
		for i := range values {
			out[i] = &values[i]
		}
		return out
	}
	night := func() hourlyTemps {
		return hourlyTemps{
			Time:          []string{"2026-12-19T01:00", "2026-12-19T02:00", "2026-12-19T03:00"},
			Temperature2m: list(38, 35, 34),
			WindSpeed10m:  list(2, 2, 3),
			CloudCover:    list(0, 10, 20),
			DewPoint2m:    list(20, 20, 20),
			IsDay:         list(0, 0, 0),
		}
	}

	got := night().nightRisk("", 32)
	if got == nil || *got != (NightRisk{When: "Sat around 2 AM", DryAir: true}) {
		t.Fatalf("clear calm night = %+v", got)
	}

	tests := []struct {
		name   string
		change func(*hourlyTemps)
	}{
		{"windy", func(h *hourlyTemps) { h.WindSpeed10m = list(9, 9, 9) }},
		{"cloudy", func(h *hourlyTemps) { h.CloudCover = list(90, 90, 90) }},
		{"too warm", func(h *hourlyTemps) { h.Temperature2m = list(45, 44, 43) }},
		{"daytime", func(h *hourlyTemps) { h.IsDay = list(1, 1, 1) }},
		{"only one hour", func(h *hourlyTemps) { h.WindSpeed10m = list(9, 2, 9) }},
		{"missing cloud data", func(h *hourlyTemps) { h.CloudCover = nil }},
	}
	for _, tc := range tests {
		h := night()
		tc.change(&h)
		if got := h.nightRisk("", 32); got != nil {
			t.Errorf("%s: expected no note, got %+v", tc.name, got)
		}
	}

	if got := night().nightRisk("2026-12-19T02:30", 32); got != nil {
		t.Errorf("hours already past should not count, got %+v", got)
	}
}
