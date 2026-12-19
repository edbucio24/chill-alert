package main

import (
	"testing"
	"time"
)

func TestParseISODateValid(t *testing.T) {
	got, err := parseISODate("2026-12-11")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	want := time.Date(2026, time.December, 11, 0, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
}

func TestParseISODateInvalid(t *testing.T) {
	invalidInputs := []string{
		"",
		"12-11-2026",
		"2026/12/11",
		"2026-13-01",
		"2026-02-30",
		"not-a-date",
	}

	for _, input := range invalidInputs {
		if _, err := parseISODate(input); err == nil {
			t.Errorf("expected error for invalid input %q, got nil", input)
		}
	}
}
