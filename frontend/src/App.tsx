import { useEffect, useState } from 'react'
import { measurementOptions } from './types'
import type { Measurement, Station } from './types'
import { fetchLiveWeather, fetchStations } from './lib/weatherAPI'
import { useStationData } from './lib/useStationData'
import { WeatherCard } from './components/WeatherCard'
import { TempChart } from './components/TempChart'
import { RiskBanner } from './components/RiskBanner'
import './App.css'

function Dashboard({ stations }: { stations: Station[] }) {
  const [station, setStation] = useState(stations[0])
  const [measurement, setMeasurement] = useState<Measurement>('Temperature')
  const weather = useStationData(station.id, fetchLiveWeather)

  return (
    <div className="app">
      <h1>Chill Alert</h1>

      <div className="app-controls">
        <select
          className="app-select"
          aria-label="Station"
          value={station.id}
          onChange={(e) =>
            setStation(stations.find((s) => s.id === e.target.value) ?? stations[0])
          }
        >
          {stations.map((s) => (
            <option key={s.id} value={s.id}>
              {s.name} — {s.county} County
            </option>
          ))}
        </select>

        <select
          className="app-select"
          aria-label="Measurement"
          value={measurement}
          onChange={(e) => setMeasurement(e.target.value as Measurement)}
        >
          {measurementOptions.map((m) => (
            <option key={m.value} value={m.value}>
              {m.label}
            </option>
          ))}
        </select>
      </div>

      <RiskBanner data={weather.data} error={weather.error} />

      <div className="app-panels">
        <WeatherCard stationName={station.name} data={weather.data} error={weather.error} />
        <TempChart stationId={station.id} measurement={measurement} threshold={weather.data?.threshold} />
      </div>
    </div>
  )
}

function App() {
  const [stations, setStations] = useState<Station[] | null>(null)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    fetchStations()
      .then(setStations)
      .catch((e) => setError(e.message))
  }, [])

  if (stations?.length) return <Dashboard stations={stations} />

  return (
    <div className="app">
      <h1>Chill Alert</h1>
      <p role="status">
        {error
          ? `Couldn't load stations: ${error}. Check that the backend is running, then refresh.`
          : 'Loading stations…'}
      </p>
    </div>
  )
}

export default App
