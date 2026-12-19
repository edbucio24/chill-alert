import type { Crop, Station } from '../types'

export async function fetchCrops(): Promise<Crop[]> {
  const res = await fetch('/api/crops')
  if (!res.ok) {
    throw new Error(`Crops API error: ${res.status}`)
  }
  return res.json()
}

export async function fetchStations(): Promise<Station[]> {
  const res = await fetch('/api/stations')
  if (!res.ok) {
    throw new Error(`Stations API error: ${res.status}`)
  }
  return res.json()
}

export interface ForecastDay {
  day: string
  condition: string
  low: number
  high: number
}

export interface FrostDay {
  startsAt: string
  day: string
  low: number
  riskLevel: 'warning' | 'critical'
}

export interface ForecastRisk {
  first: FrostDay
  coldest: FrostDay
}

export interface NightRisk {
  when: string
  dryAir: boolean
}

export interface LiveWeather {
  source: string
  nightRisk: NightRisk | null
  cropLabel: string
  forecastRisk: ForecastRisk | null
  stationId: string
  currentTemp: number
  condition: string
  precip: number | null
  wind: number
  todayLow: number
  todayHigh: number
  riskLevel: 'none' | 'watch' | 'warning' | 'critical'
  threshold: number
  forecast: ForecastDay[]
}

export async function fetchLiveWeather(
  stationId: string,
  cropId: string,
  stageId: string,
): Promise<LiveWeather> {
  const query = cropId ? `?${new URLSearchParams({ crop: cropId, stage: stageId })}` : ''
  const res = await fetch(`/api/stations/${stationId}/weather${query}`)
  if (!res.ok) {
    throw new Error(`Weather API Error: ${res.status}`)
  }
  return res.json()
}

export interface HourlyPoint {
  time: string
  temperature: number
  dewPoint: number | null
  windSpeed: number
  precipitation: number | null
}

export async function fetchHourlyData(stationId: string): Promise<HourlyPoint[]> {
  const res = await fetch(`/api/stations/${stationId}/hourly`)
  if (!res.ok) {
    throw new Error(`Hourly weather API error: ${res.status}`)
  }
  return res.json()
}
