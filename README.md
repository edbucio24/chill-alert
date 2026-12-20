# Chill Alert

A full-stack frost-warning dashboard for Washington State growers. It shows current conditions, when frost is expected, and whether it will be cold enough to damage a specific crop at its current growth stage.

<img width="1153" height="856" alt="image" src="https://github.com/user-attachments/assets/bb6be4b1-9ab9-4ca6-aed6-477ad65cd9ee" />


**Live demo:** https://chill-alert.onrender.com (on a free plan, so the first load can take about a minute)

**Built with:** Go, Gin, SQLite, React, TypeScript, Vite, Recharts, Docker, GitHub Actions, Render

## Features

- **Current frost risk** for five stations: Pullman, Prosser, Wenatchee, Mount Vernon and Walla Walla
- **Forecast warnings** with the day and hour frost is expected to start, plus the coldest day ahead
- **Crop thresholds** for apples, sweet cherries, pears and wheat by growth stage, based on university extension data
- **Clear, calm night notes** for conditions when low spots can get colder than the forecast
- **Interactive chart** of temperature, dew point, wind and precipitation
- **Automatic backup weather source** if the main one is unavailable
- **Background logging** of every station to SQLite every 5 minutes

## Architecture

~~~
React + TypeScript  -->  Go + Gin API  -->  Open-Meteo
                              |                 |
                              |                 +-- if it fails: National Weather Service
                              |
                              +-- 2-minute cache per station
                              +-- background poller --> SQLite
~~~

The frontend only talks to the Go API. The backend fetches the forecast, checks it, works out the risk for the selected crop, and returns one response for the page to display. In production, the Go server also serves the built React page, so the whole app runs as one container.

## Engineering notes

- **One weather provider failing doesn't take the app down.** After the first deploy, Open-Meteo returned 429 errors because a daily request limit had been reached, most likely by other apps sharing the host's IP address. The backend now falls back to the National Weather Service, converts its data to the same format, and tells the user which source they're seeing.
- **Missing data never looks like a freeze.** Go decodes a missing number as 0, so a gap in the weather data would have read as 0°F and shown a false "Critical Freeze". Temperatures are checked for missing values, and incomplete responses count as errors.
- **Switching crops doesn't cost extra API calls.** The forecast is cached per station, and crop risk is calculated from the cached copy.
- **One bad station doesn't stop the rest.** The poller handles each station's errors separately and skips a cycle if the last one is still running.
- **Failures are visible.** If no forecast can be loaded, the banner says so instead of disappearing.

## Run it with Docker

~~~bash
git clone https://github.com/edbucio24/chill-alert.git
cd chill-alert
docker build -t chill-alert .
docker run --rm -p 8080:8080 chill-alert
~~~

Open http://localhost:8080. No API keys are needed.

The multi-stage build compiles the React page and the Go server separately, then copies only the results into a small Alpine image that runs as a non-root user.

## Run it for development

You need [Go](https://go.dev/) 1.27+ and [Node.js](https://nodejs.org/) 22.13+.

~~~bash
cd backend
go run .
~~~

In a second terminal:

~~~bash
cd frontend
npm install
npm run dev
~~~

Open http://localhost:5173. The dev server forwards `/api` requests to the backend on port 8080.

### Settings

| Variable | Default | Purpose |
|---|---|---|
| `PORT` | `8080` | Port the server listens on |
| `DB_PATH` | `chillalert.db` | Where the SQLite database is stored |
| `STATIC_DIR` | not set | Folder with the built React page. Set automatically in Docker |

## Tests and deployment

~~~bash
(cd backend && go test ./...)
(cd frontend && npm run lint && npm run build)
~~~

GitHub Actions runs all of these on every push and pull request to `main`. When they pass on `main`, Render builds the Docker image and deploys it, using `/api/ping` as the health check.

The Go tests cover risk levels, crop data, frost timing, caching, polling, incomplete weather data and the backup weather source.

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
- Weather: [Open-Meteo](https://open-meteo.com/) (CC BY 4.0) and the [National Weather Service](https://www.weather.gov/)

## Limits

- The crop numbers cover spring growth, not winter dormancy.
- Forecasts are estimates for an area, not a field. Use this as a guide alongside your own thermometer and local advice.
- The backup source has no past hours or precipitation amounts, so the chart only looks ahead while it's in use.
- The live demo has no permanent disk, so logged readings are lost when it restarts. A persistent volume or a hosted database would fix this.

## Possible next steps

- Email or text alerts
- A chart of the logged history
- An overview of all stations at once
