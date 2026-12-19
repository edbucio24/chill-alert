package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

var httpClient = &http.Client{
	Timeout: 10 * time.Second,
}

// hourlyTemps holds the hourly forecast. Times are local, like "2026-12-19T19:00".
type hourlyTemps struct {
	DewPoint2m    []*float64 `json:"dew_point_2m"`
	WindSpeed10m  []*float64 `json:"wind_speed_10m"`
	CloudCover    []*float64 `json:"cloud_cover"`
	IsDay         []*float64 `json:"is_day"` // 1 in daylight, 0 at night
	Time          []string   `json:"time"`
	Temperature2m []*float64 `json:"temperature_2m"`
}

type openMeteoResponse struct {
	Source  string      `json:"-"`
	Hourly  hourlyTemps `json:"hourly"`
	Current struct {
		Time          string   `json:"time"`
		Temperature2m *float64 `json:"temperature_2m"`
		Precipitation float64  `json:"precipitation"`
		WindSpeed10m  float64  `json:"wind_speed_10m"`
		WeatherCode   int      `json:"weather_code"`
	} `json:"current"`
	Daily struct {
		Time             []string  `json:"time"`
		Temperature2mMax []float64 `json:"temperature_2m_max"`
		Temperature2mMin []float64 `json:"temperature_2m_min"`
		WeatherCode      []int     `json:"weather_code"`
	} `json:"daily"`
}

type ForecastDay struct {
	FrostStart string  `json:"-"`
	Day        string  `json:"day"`
	Condition  string  `json:"condition"`
	Low        float64 `json:"low"`
	High       float64 `json:"high"`
}

// FrostDay is a forecast day whose low reaches the frost threshold.
type FrostDay struct {
	StartsAt  string  `json:"startsAt"` // like "7 PM", or empty if unknown
	Day       string  `json:"day"`
	Low       float64 `json:"low"`
	RiskLevel string  `json:"riskLevel"`
}

// ForecastRisk holds the first and the coldest upcoming frost days.
// They are the same day when only one is expected, or when the first is the coldest.
type ForecastRisk struct {
	First   FrostDay `json:"first"`
	Coldest FrostDay `json:"coldest"`
}

type WeatherResponse struct {
	Source       string        `json:"source"`
	NightRisk    *NightRisk    `json:"nightRisk"`
	CropLabel    string        `json:"cropLabel"`
	ForecastRisk *ForecastRisk `json:"forecastRisk"`
	StationID    string        `json:"stationId"`
	CurrentTemp  float64       `json:"currentTemp"`
	Condition    string        `json:"condition"`
	Precip       *float64      `json:"precip"`
	Wind         float64       `json:"wind"`
	TodayLow     float64       `json:"todayLow"`
	TodayHigh    float64       `json:"todayHigh"`
	RiskLevel    string        `json:"riskLevel"`
	Threshold    float64       `json:"threshold"`
	Forecast     []ForecastDay `json:"forecast"`
}

func codeToCondition(code int) string {
	switch {
	case code == 0:
		return "Sunny"
	case code == 1 || code == 2:
		return "Partly Cloudy"
	case code == 3:
		return "Cloudy"
	case code == 45 || code == 48:
		return "Foggy"
	case (code >= 71 && code <= 77) || (code >= 85 && code <= 86):
		return "Snowy"
	case (code >= 51 && code <= 67) || (code >= 80 && code <= 82):
		return "Rainy"
	case code >= 95:
		return "Stormy"
	default:
		return "Cloudy"
	}
}

// outlook returns the low for one date and the hour its frost begins, using only
// hours later than after. frostStart is empty if there is no frost, or if it
// carries on from the hour before.
func (h hourlyTemps) outlook(date, after string, threshold float64) (low float64, frostStart string, ok bool) {
	wasFrost, found := false, false
	for i, hour := range h.Time {
		if i >= len(h.Temperature2m) || h.Temperature2m[i] == nil {
			wasFrost = false
			continue
		}
		temp := *h.Temperature2m[i]
		isFrost := temp <= threshold

		if strings.HasPrefix(hour, date) && hour > after {
			if !ok || temp < low {
				low = temp
			}
			ok = true
			if isFrost && !found {
				found = true
				if t, err := time.Parse("2006-01-02T15:04", hour); err == nil && !wasFrost {
					frostStart = t.Format("3 PM")
				}
			}
		}
		wasFrost = isFrost
	}
	return low, frostStart, ok
}

// forecastRisk returns nil when no forecast low reaches the frost threshold.
func forecastRisk(forecast []ForecastDay, limits Limits) *ForecastRisk {
	var risk *ForecastRisk
	for _, day := range forecast {
		if day.Low > limits.Warning {
			continue
		}
		frost := FrostDay{StartsAt: day.FrostStart, Day: day.Day, Low: day.Low, RiskLevel: limits.riskLevel(day.Low)}
		if risk == nil {
			risk = &ForecastRisk{First: frost, Coldest: frost}
		} else if frost.Low < risk.Coldest.Low {
			risk.Coldest = frost
		}
	}
	return risk
}

// getOpenMeteo requests a forecast for the station and decodes the JSON into out.
func getOpenMeteo(station *Station, params string, out any) error {
	url := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast?latitude=%f&longitude=%f&temperature_unit=fahrenheit&wind_speed_unit=mph&precipitation_unit=inch&timezone=auto&%s",
		station.Latitude, station.Longitude, params,
	)

	resp, err := httpClient.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// Open-Meteo explains errors in a "reason" field, such as which limit was hit.
		var problem struct {
			Reason string `json:"reason"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&problem)
		return fmt.Errorf("open-meteo returned status %d: %s", resp.StatusCode, problem.Reason)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// fetchWeatherForStation returns current weather using the general frost limits.
func fetchWeatherForStation(station *Station) (*WeatherResponse, error) {
	raw, err := fetchForecast(station)
	if err != nil {
		return nil, err
	}
	return buildWeather(station, raw, generalFrost), nil
}

// fetchForecast gets a station's forecast and checks that it is complete.
func fetchForecast(station *Station) (*openMeteoResponse, error) {
	var raw openMeteoResponse
	if err := getOpenMeteo(station, "current=temperature_2m,precipitation,wind_speed_10m,weather_code&daily=temperature_2m_max,temperature_2m_min,weather_code&hourly=temperature_2m,dew_point_2m,wind_speed_10m,cloud_cover,is_day&forecast_days=4", &raw); err != nil {
		return nil, err
	}

	if raw.Current.Temperature2m == nil {
		return nil, fmt.Errorf("open-meteo response is missing the current temperature")
	}
	days := len(raw.Daily.Time)
	if days == 0 ||
		len(raw.Daily.Temperature2mMin) != days ||
		len(raw.Daily.Temperature2mMax) != days ||
		len(raw.Daily.WeatherCode) != days {
		return nil, fmt.Errorf("open-meteo response has incomplete daily data")
	}
	raw.Source = sourceOpenMeteo
	return &raw, nil
}

// buildWeather turns a checked forecast into a response for the given limits.
func buildWeather(station *Station, raw *openMeteoResponse, limits Limits) *WeatherResponse {
	currentTemp := *raw.Current.Temperature2m

	weekdayNames := []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}

	var forecast []ForecastDay
	for i := 1; i < len(raw.Daily.Time) && i <= 3; i++ {
		dateStr := raw.Daily.Time[i]
		label := dateStr
		if t, err := parseISODate(dateStr); err == nil {
			label = weekdayNames[int(t.Weekday())]
		}
		_, frostStart, _ := raw.Hourly.outlook(dateStr, "", limits.Warning)
		forecast = append(forecast, ForecastDay{
			FrostStart: frostStart,
			Day:        label,
			Condition:  codeToCondition(raw.Daily.WeatherCode[i]),
			Low:        raw.Daily.Temperature2mMin[i],
			High:       raw.Daily.Temperature2mMax[i],
		})
	}

	// Include the rest of today, so frost later tonight isn't missed.
	// If it's already freezing, the current risk level covers it.
	upcoming := forecast
	if low, frostStart, ok := raw.Hourly.outlook(raw.Daily.Time[0], raw.Current.Time, limits.Warning); ok && currentTemp > limits.Warning {
		today := ForecastDay{Day: "today", Low: low, FrostStart: frostStart}
		upcoming = append([]ForecastDay{today}, forecast...)
	}

	precip := &raw.Current.Precipitation
	if raw.Source == sourceNWS {
		precip = nil // not available from the backup
	}

	return &WeatherResponse{
		Source:       raw.Source,
		NightRisk:    raw.Hourly.nightRisk(raw.Current.Time, limits.Warning),
		ForecastRisk: forecastRisk(upcoming, limits),
		CropLabel:    limits.Label,
		StationID:    station.ID,
		CurrentTemp:  currentTemp,
		Condition:    codeToCondition(raw.Current.WeatherCode),
		Precip:       precip,
		Wind:         raw.Current.WindSpeed10m,
		TodayLow:     raw.Daily.Temperature2mMin[0],
		TodayHigh:    raw.Daily.Temperature2mMax[0],
		RiskLevel:    limits.riskLevel(currentTemp),
		Threshold:    limits.Warning,
		Forecast:     forecast,
	}
}

type openMeteoHourlyResponse struct {
	Hourly struct {
		Time          []string  `json:"time"`
		Temperature2m []float64 `json:"temperature_2m"`
		DewPoint2m    []float64 `json:"dew_point_2m"`
		WindSpeed10m  []float64 `json:"wind_speed_10m"`
		Precipitation []float64 `json:"precipitation"`
	} `json:"hourly"`
}

type HourlyPoint struct {
	Time          string   `json:"time"`
	Temperature   float64  `json:"temperature"`
	DewPoint      *float64 `json:"dewPoint"`
	WindSpeed     float64  `json:"windSpeed"`
	Precipitation *float64 `json:"precipitation"`
}

func fetchHourlyForStation(station *Station) ([]HourlyPoint, error) {
	var raw openMeteoHourlyResponse
	if err := getOpenMeteo(station, "hourly=temperature_2m,dew_point_2m,wind_speed_10m,precipitation&past_hours=24&forecast_hours=48", &raw); err != nil {
		return nil, err
	}

	hours := len(raw.Hourly.Time)
	if len(raw.Hourly.Temperature2m) != hours ||
		len(raw.Hourly.DewPoint2m) != hours ||
		len(raw.Hourly.WindSpeed10m) != hours ||
		len(raw.Hourly.Precipitation) != hours {
		return nil, fmt.Errorf("open-meteo response has incomplete hourly data")
	}

	points := make([]HourlyPoint, hours)
	for i, t := range raw.Hourly.Time {
		points[i] = HourlyPoint{
			Time:          t,
			Temperature:   raw.Hourly.Temperature2m[i],
			DewPoint:      &raw.Hourly.DewPoint2m[i],
			WindSpeed:     raw.Hourly.WindSpeed10m[i],
			Precipitation: &raw.Hourly.Precipitation[i],
		}
	}

	return points, nil
}
