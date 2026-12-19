package main

import "time"

const (
	calmWindMPH   = 5.0  // stronger wind mixes in enough heat to offset much of the loss
	clearCloudPct = 25.0 // our own cutoff for a mostly clear sky
	dryDewPointF  = 25.0 // a low dew point lets the air cool faster
	nearLimitF    = 4.0  // only warn when the forecast is already close to the limit
)

// NightRisk warns about a clear, calm night, when low spots can get colder than
// the forecast. It is a note only and does not change the risk level.
type NightRisk struct {
	When   string `json:"when"` // like "Sat around 3 AM"
	DryAir bool   `json:"dryAir"`
}

// nightRisk finds the first two clear, calm, dark hours in a row that are near
// or below the warning limit. Hours with missing data never count.
func (h hourlyTemps) nightRisk(after string, warning float64) *NightRisk {
	at := func(values []*float64, i int) (float64, bool) {
		if i >= len(values) || values[i] == nil {
			return 0, false
		}
		return *values[i], true
	}
	matches := func(i int) bool {
		temp, ok1 := at(h.Temperature2m, i)
		wind, ok2 := at(h.WindSpeed10m, i)
		cloud, ok3 := at(h.CloudCover, i)
		isDay, ok4 := at(h.IsDay, i)
		return ok1 && ok2 && ok3 && ok4 &&
			isDay == 0 && wind < calmWindMPH && cloud <= clearCloudPct && temp <= warning+nearLimitF
	}

	for i := 0; i+1 < len(h.Time); i++ {
		if h.Time[i] <= after || !matches(i) || !matches(i+1) {
			continue
		}
		t, err := time.Parse("2006-01-02T15:04", h.Time[i])
		if err != nil {
			continue
		}
		dew, ok := at(h.DewPoint2m, i)
		return &NightRisk{When: t.Format("Mon around 3 PM"), DryAir: ok && dew <= dryDewPointF}
	}
	return nil
}
