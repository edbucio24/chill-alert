import { AlertTriangle, AlertCircle, XCircle, CheckCircle } from 'lucide-react'
import type { LiveWeather } from '../lib/weatherAPI'
import './RiskBanner.css'

interface Props {
  data: LiveWeather | null
  error: string | null
}

const riskConfig: Record<LiveWeather['riskLevel'], { label: string; color: string; bg: string; Icon: typeof CheckCircle; message: string }> = {
  none: {
    label: 'No Risk',
    color: '#1a7f4e',
    bg: '#e6f7ee',
    Icon: CheckCircle,
    message: 'Temperature is well above the frost threshold.',
  },
  watch: {
    label: 'Frost Watch',
    color: '#9a6b00',
    bg: '#fff6e0',
    Icon: AlertCircle,
    message: 'Temperature is approaching the frost threshold. Monitor conditions.',
  },
  warning: {
    label: 'Frost Warning',
    color: '#b45309',
    bg: '#fff0e0',
    Icon: AlertTriangle,
    message: 'Temperature is at or below the frost threshold. Take protective action.',
  },
  critical: {
    label: 'Critical Freeze',
    color: '#b91c1c',
    bg: '#fde8e8',
    Icon: XCircle,
    message: 'Temperature is well below the frost threshold. Crop damage likely.',
  },
}

export function RiskBanner({ data, error }: Props) {
  if (error) {
    return (
      <div className="risk-banner" role="alert">
        Couldn't check frost risk: {error}
      </div>
    )
  }
  if (!data) return <div className="risk-banner">Checking frost risk…</div>

  const cfg = riskConfig[data.riskLevel]
  const Icon = cfg.Icon
  const upcoming = data.forecastRisk

  return (
    <div className="risk-banner" style={{ background: cfg.bg, borderColor: `${cfg.color}33` }}>
      <Icon size={28} color={cfg.color} />
      <div style={{ textAlign: 'left' }}>
        <div className="risk-banner-label" style={{ color: cfg.color }}>
          {cfg.label}
        </div>
        <div className="risk-banner-message">{cfg.message}</div>
        {upcoming && (
          <div
            className="risk-banner-forecast"
            style={{ color: riskConfig[upcoming.riskLevel].color }}
          >
            {upcoming.riskLevel === 'critical' ? 'Critical freeze' : 'Frost'} expected{' '}
            {upcoming.day}: low of {Math.round(upcoming.low)}°F
          </div>
        )}
      </div>
      <div className="risk-banner-stats">
        <div>
          <div className="risk-banner-value">{Math.round(data.currentTemp)}°F</div>
          <div className="risk-banner-sublabel">Current</div>
        </div>
        <div>
          <div className="risk-banner-value">{data.threshold}°F</div>
          <div className="risk-banner-sublabel">Threshold</div>
        </div>
      </div>
    </div>
  )
}