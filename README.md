# Chill Alert

A full-stack frost-warning dashboard for Washington State growers. It shows current conditions, when frost is expected, and whether it will be cold enough to damage a specific crop at its current growth stage.

**Built with:** Go, Gin, SQLite, React, TypeScript, Vite, Recharts, GitHub Actions


## Features

- **Current frost risk** for five stations: Pullman, Prosser, Wenatchee, Mount Vernon and Walla Walla
- **Forecast warnings** with the day and hour frost is expected to start, plus the coldest day ahead
- **Crop thresholds** for apples, sweet cherries, pears and wheat by growth stage, based on university extension data
- **Clear, calm night notes** for conditions when low spots can get colder than the forecast
- **Interactive chart** of temperature, dew point, wind and precipitation, past and forecast
- **Background logging** of every station to SQLite every 5 minutes

## Architecture

~~~
React + TypeScript  -->  Go + Gin API  -->  Open-Meteo API
                              |
                              +-- 2-minute cache per station
                              +-- background poller --> SQLite
~~~

The frontend only talks to the Go API. The backend fetches the forecast, checks it, works out the risk for the selected crop, and returns one response for the page to display.

## Engineering notes

- **Missing data never looks like a freeze.** Go decodes a missing number as 0, so a gap in the weather data would have read as 0°F and shown a false "Critical Freeze". Temperatures are now checked for missing values, and incomplete responses return an error.
- **Switching crops doesn't cost extra API calls.** The forecast is cached per station, and crop risk is calculated from the cached copy.
- **One bad station doesn't stop the rest.** The poller handles each station's errors separately, skips a cycle if the last one is still running, and can be cancelled.
- **Failures are visible.** If the forecast can't be loaded, the banner says so instead of disappearing.

## Getting started

You need [Go](https://go.dev/) 1.27+ and [Node.js](https://nodejs.org/) 22.13+. No API key is required.

~~~bash
git clone https://github.com/edbucio24/chill-alert.git
cd chill-alert/backend
go run .
~~~

In a second terminal:

~~~bash
cd chill-alert/frontend
npm install
npm run dev
~~~

Open http://localhost:5173. The dev server forwards `/api` requests to the backend on port 8080.

## Tests

~~~bash
cd backend && go test ./...
cd frontend && npm run lint && npm run build
~~~

GitHub Actions runs all of these on every push and pull request to `main`. The Go tests cover risk levels, crop data, frost timing, caching, polling and incomplete weather data.

## API

| Endpoint | Returns |
|---|---|
| `GET /api/ping` | Health check |
| `GET /api/stations` | All stations |
| `GET /api/crops` | Crops and growth stages |
| `GET /api/stations/:id/weather` | Conditions, risk and forecast. Optional: `?crop=apples&stage=full-bloom` |
| `GET /api/stations/:id/hourly` | Hourly chart data |
| `GET /api/stations/:id/history?hours=24` | Logged readings |

## How risk is calculated

| Level | General frost | Tree fruit | Wheat |
|---|---|---|---|
| Watch | Within 4°F above Warning | Within 4°F above Warning | Within 4°F above the injury temperature |
| Warning | 32°F or below | 10% bud kill temperature | Injury temperature, slight to moderate yield loss |
| Critical | 28°F or below | 90% bud kill temperature | Injury temperature, when yield loss can be severe |

**Sources**

- Tree fruit: [Michigan State University Extension](https://www.canr.msu.edu/uploads/396/36740/TreeFruitCriticalTemperatures.pdf), compiled from Washington State University bulletins
- Wheat: [Virginia Cooperative Extension SPES-840](https://www.pubs.ext.vt.edu/SPES/spes-840-spring-freeze-in-virginia-wheat.html)
- Weather: [Open-Meteo](https://open-meteo.com/)

**Limits:** the crop numbers cover spring growth, not winter dormancy. Forecasts are estimates for an area, not a field. Use this as a guide alongside your own thermometer and local advice.

## Possible next steps

- Email or text alerts
- A chart of the logged history
- An overview of all stations at once
