import { useEffect, useState } from 'react'

const REFRESH_MS = 5 * 60 * 1000

interface Result<T> {
  stationId: string
  data: T | null
  error: string | null
}

// Loads data for a station, then reloads it every 5 minutes.
// Pass a fetcher defined outside the component so it stays the same between renders.
export function useStationData<T>(
  stationId: string,
  fetcher: (stationId: string) => Promise<T>,
) {
  const [result, setResult] = useState<Result<T> | null>(null)

  useEffect(() => {
    let cancelled = false

    const load = async () => {
      try {
        const data = await fetcher(stationId)
        if (!cancelled) setResult({ stationId, data, error: null })
      } catch (e) {
        const error = e instanceof Error ? e.message : 'Unknown error'
        if (!cancelled) setResult({ stationId, data: null, error })
      }
    }

    load()
    const timer = setInterval(load, REFRESH_MS)

    return () => {
      cancelled = true
      clearInterval(timer)
    }
  }, [stationId, fetcher])

  // Ignore a result that belongs to the previously selected station.
  const current = result?.stationId === stationId ? result : null
  return { data: current?.data ?? null, error: current?.error ?? null }
}
