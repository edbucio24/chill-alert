package main

import "testing"

func TestCropData(t *testing.T) {
	for _, crop := range crops {
		if _, ok := findLimits(crop.ID, crop.DefaultStage); !ok {
			t.Errorf("%s: default stage %q does not exist", crop.ID, crop.DefaultStage)
		}
		for _, s := range crop.Stages {
			if s.Critical > s.Warning {
				t.Errorf("%s %s: critical %v is above warning %v", crop.ID, s.ID, s.Critical, s.Warning)
			}
		}
	}
}

func TestCropRiskLevel(t *testing.T) {
	tests := []struct {
		crop, stage string
		temp        float64
		want        string
	}{
		{"", "", 28, "critical"},
		{"apples", "silver-tip", 18, "watch"},
		{"apples", "full-bloom", 28, "warning"},
		{"apples", "full-bloom", 18, "critical"},
		{"pears", "bud-swell", 1, "warning"},
		{"pears", "bud-swell", 0, "critical"},
		{"wheat", "tillering", 20, "none"},
		{"wheat", "tillering", 5, "warning"},
		{"wheat", "flowering", 30, "critical"},
	}
	for _, tc := range tests {
		limits, ok := findLimits(tc.crop, tc.stage)
		if !ok {
			t.Fatalf("limits not found for %q %q", tc.crop, tc.stage)
		}
		if got := limits.riskLevel(tc.temp); got != tc.want {
			t.Errorf("%s %s at %v = %q, want %q", tc.crop, tc.stage, tc.temp, got, tc.want)
		}
	}

	if _, ok := findLimits("apples", "nope"); ok {
		t.Error("expected an unknown stage to be rejected")
	}
	if _, ok := findLimits("nope", ""); ok {
		t.Error("expected an unknown crop to be rejected")
	}
}
