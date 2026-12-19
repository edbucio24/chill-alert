import { useCallback, useEffect, useState } from 'react'
import { measurementOptions } from './types'
import type { Crop, Measurement, Station } from './types'
import { fetchCrops, fetchLiveWeather, fetchStations } from './lib/weatherAPI'
import { useStationData } from './lib/useStationData'
import { WeatherCard } from './components/WeatherCard'
import { TempChart } from './components/TempChart'
import { RiskBanner } from './components/RiskBanner'
import './App.css'

function Dashboard({ stations, crops }: { stations: Station[]; crops: Crop[] }) {
  const [station, setStation] = useState(stations[0])
  const [measurement, setMeasurement] = useState<Measurement>('Temperature')
  const [cropId, setCropId] = useState('')
  const [stageId, setStageId] = useState('')

  const crop = crops.find((c) => c.id === cropId)
  const stage = crop?.stages.find((s) => s.id === stageId)

  const loadWeather = useCallback(
    (id: string) => fetchLiveWeather(id, cropId, stageId),
    [cropId, stageId],
  )
  const weather = useStationData(station.id, loadWeather)

  const selectCrop = (id: string) => {
    setCropId(id)
    setStageId(crops.find((c) => c.id === id)?.defaultStage ?? '')
  }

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

        <select
          className="app-select"
          aria-label="Crop"
          value={cropId}
          onChange={(e) => selectCrop(e.target.value)}
        >
          <option value="">General frost</option>
          {crops.map((c) => (
            <option key={c.id} value={c.id}>
              {c.name}
            </option>
          ))}
        </select>

        {crop && (
          <select
            className="app-select"
            aria-label="Growth stage"
            value={stageId}
            onChange={(e) => setStageId(e.target.value)}
          >
            {crop.stages.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name}
              </option>
            ))}
          </select>
        )}
      </div>

      {crop && stage && (
        <p className="app-crop-note">
          {stage.detail} {crop.note} Use this as a guide alongside your own thermometer and local
          advice.
        </p>
      )}

      <RiskBanner data={weather.data} error={weather.error} />

      <div className="app-panels">
        <WeatherCard stationName={station.name} data={weather.data} error={weather.error} />
        <TempChart stationId={station.id} measurement={measurement} threshold={weather.data?.threshold} cropLabel={weather.data?.cropLabel} />
      </div>

      <footer className="app-footer">
        {weather.data && weather.data.source !== 'Open-Meteo' ? (
          <>
            Open-Meteo is unavailable, so this is the hourly forecast from the{' '}
            <a href="https://www.weather.gov/">National Weather Service</a>.
          </>
        ) : (
          <>
            Weather data by <a href="https://open-meteo.com/">Open-Meteo</a> (CC BY 4.0)
          </>
        )}
      </footer>
    </div>
  )
}

function App() {
  const [options, setOptions] = useState<{ stations: Station[]; crops: Crop[] } | null>(null)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    Promise.all([fetchStations(), fetchCrops()])
      .then(([stations, crops]) => setOptions({ stations, crops }))
      .catch((e) => setError(e.message))
  }, [])

  if (options?.stations.length) return <Dashboard {...options} />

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
