package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// The National Weather Service (NWS) is the backup when Open-Meteo fails.
const (
	sourceOpenMeteo = "Open-Meteo"
	sourceNWS       = "National Weather Service"
	nwsUserAgent    = "(chill-alert.onrender.com, github.com/edbucio24)"
	nwsChartHours   = 48
)

// withBackup tries the primary source first and uses the backup if it fails.
func withBackup[T any](primary, backup func(*Station) (T, error)) func(*Station) (T, error) {
	return func(station *Station) (T, error) {
		value, err := primary(station)
		if err == nil {
			return value, nil
		}
		log.Printf("%s: using backup weather source: %v", station.ID, err)

		value, backupErr := backup(station)
		if backupErr != nil {
			return value, fmt.Errorf("%w; backup also failed: %w", err, backupErr)
		}
		return value, nil
	}
}

// nwsHour is one hour of the NWS forecast. Temperature is in F, dew point in C.
type nwsHour struct {
	StartTime       string   `json:"startTime"`
	IsDaytime       bool     `json:"isDaytime"`
	Temperature     *float64 `json:"temperature"`
	TemperatureUnit string   `json:"temperatureUnit"`
	Dewpoint        struct {
		Value *float64 `json:"value"`
	} `json:"dewpoint"`
	WindSpeed     string `json:"windSpeed"`
	ShortForecast string `json:"shortForecast"`

	local time.Time
}

// A location's forecast address rarely changes, so it is kept for a day.
// The weather and chart requests share one copy of the hourly forecast.
var (
	nwsForecastURL = cached(24*time.Hour, fetchNWSForecastURL)
	nwsHours       = cached(weatherCacheTTL, fetchNWSHours)
)

func getNWS(url string, out any) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", nwsUserAgent)
	req.Header.Set("Accept", "application/geo+json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("weather.gov returned status %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func fetchNWSForecastURL(station *Station) (string, error) {
	var point struct {
		Properties struct {
			ForecastHourly string `json:"forecastHourly"`
		} `json:"properties"`
	}
	// NWS wants at most 4 decimals and no trailing zeros.
	lat := strconv.FormatFloat(station.Latitude, 'f', -1, 64)
	lon := strconv.FormatFloat(station.Longitude, 'f', -1, 64)
	if err := getNWS("https://api.weather.gov/points/"+lat+","+lon, &point); err != nil {
		return "", err
	}
	if point.Properties.ForecastHourly == "" {
		return "", fmt.Errorf("weather.gov has no hourly forecast for %s", station.ID)
	}
	return point.Properties.ForecastHourly, nil
}

// fetchNWSHours returns the hourly forecast, starting with the current hour.
func fetchNWSHours(station *Station) ([]nwsHour, error) {
	url, err := nwsForecastURL(station)
	if err != nil {
		return nil, err
	}
	var forecast struct {
		Properties struct {
			Periods []nwsHour `json:"periods"`
		} `json:"properties"`
	}
	if err := getNWS(url, &forecast); err != nil {
		return nil, err
	}

	var hours []nwsHour
	for _, hour := range forecast.Properties.Periods {
		// RFC 3339 times keep the station's own UTC offset.
		hour.local, err = time.Parse(time.RFC3339, hour.StartTime)
		if err != nil {
			return nil, fmt.Errorf("weather.gov sent an unreadable time: %w", err)
		}
		if time.Since(hour.local) >= time.Hour {
			continue
		}
		if hour.Temperature == nil || hour.TemperatureUnit != "F" {
			return nil, fmt.Errorf("weather.gov response is missing a temperature in F")
		}
		hours = append(hours, hour)
	}
	if len(hours) == 0 {
		return nil, fmt.Errorf("weather.gov returned no upcoming hours")
	}
	return hours, nil
}

// fetchNWSForecast puts the NWS forecast in the same shape as Open-Meteo's, so
// the risk calculations work the same for both.
func fetchNWSForecast(station *Station) (*openMeteoResponse, error) {
	hours, err := nwsHours(station)
	if err != nil {
		return nil, err
	}

	raw := &openMeteoResponse{Source: sourceNWS}
	now := hours[0]
	raw.Current.Time = now.local.Format("2006-01-02T15:04")
	raw.Current.Temperature2m = now.Temperature
	raw.Current.WindSpeed10m = now.windMPH()
	raw.Current.WeatherCode = nwsWeatherCode(now.ShortForecast)

	for _, hour := range hours {
		wind, cloud, isDay := hour.windMPH(), nwsCloudCover(hour.ShortForecast), 0.0
		if hour.IsDaytime {
			isDay = 1
		}
		h := &raw.Hourly
		h.Time = append(h.Time, hour.local.Format("2006-01-02T15:04"))
		h.Temperature2m = append(h.Temperature2m, hour.Temperature)
		h.DewPoint2m = append(h.DewPoint2m, hour.dewPointF())
		h.WindSpeed10m = append(h.WindSpeed10m, &wind)
		h.CloudCover = append(h.CloudCover, &cloud)
		h.IsDay = append(h.IsDay, &isDay)

		// Daily low, high and most severe conditions, like Open-Meteo reports.
		d, date := &raw.Daily, hour.local.Format("2006-01-02")
		temp, code := *hour.Temperature, nwsWeatherCode(hour.ShortForecast)
		last := len(d.Time) - 1
		if last < 0 || d.Time[last] != date {
			d.Time = append(d.Time, date)
			d.Temperature2mMin = append(d.Temperature2mMin, temp)
			d.Temperature2mMax = append(d.Temperature2mMax, temp)
			d.WeatherCode = append(d.WeatherCode, code)
			continue
		}
		d.Temperature2mMin[last] = min(d.Temperature2mMin[last], temp)
		d.Temperature2mMax[last] = max(d.Temperature2mMax[last], temp)
		d.WeatherCode[last] = max(d.WeatherCode[last], code)
	}
	return raw, nil
}

// fetchNWSHourly returns chart points. NWS has no past hours or rain amounts here.
func fetchNWSHourly(station *Station) ([]HourlyPoint, error) {
	hours, err := nwsHours(station)
	if err != nil {
		return nil, err
	}
	points := []HourlyPoint{}
	for _, hour := range hours[:min(len(hours), nwsChartHours)] {
		points = append(points, HourlyPoint{
			Time:        hour.local.Format("2006-01-02T15:04"),
			Temperature: *hour.Temperature,
			DewPoint:    hour.dewPointF(),
			WindSpeed:   hour.windMPH(),
		})
	}
	return points, nil
}

func (h nwsHour) dewPointF() *float64 {
	if h.Dewpoint.Value == nil {
		return nil
	}
	f := *h.Dewpoint.Value*9/5 + 32
	return &f
}

// windMPH reads text like "5 mph" or "5 to 10 mph", using the higher number.
func (h nwsHour) windMPH() float64 {
	highest := 0.0
	for _, word := range strings.Fields(h.WindSpeed) {
		if n, err := strconv.ParseFloat(word, 64); err == nil {
			highest = max(highest, n)
		}
	}
	return highest
}

// nwsWeatherCode turns a short forecast like "Light Snow" into a weather code.
func nwsWeatherCode(text string) int {
	text = strings.ToLower(text)
	has := func(words ...string) bool {
		for _, word := range words {
			if strings.Contains(text, word) {
				return true
			}
		}
		return false
	}
	switch {
	case has("slight chance"):
		return 3
	case has("thunder"):
		return 95
	case has("snow", "flurries", "sleet", "wintry", "ice"):
		return 71
	case has("rain", "showers", "drizzle"):
		return 61
	case has("fog"):
		return 45
	case has("partly", "mostly clear", "mostly sunny"):
		return 2
	case has("clear", "sunny"):
		return 0
	default:
		return 3
	}
}

// nwsCloudCover estimates cloud cover, since NWS only describes it in words.
func nwsCloudCover(text string) float64 {
	switch text {
	case "Clear", "Sunny":
		return 10
	case "Mostly Clear", "Mostly Sunny":
		return 25
	default:
		return 75
	}
}
