import { AlertTriangle, AlertCircle, XCircle, CheckCircle } from 'lucide-react'
import type { ForecastRisk, LiveWeather } from '../lib/weatherAPI'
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

// Wording used when a crop is selected, since crop damage starts below freezing.
const cropText: Record<LiveWeather['riskLevel'], { label: string; message: string }> = {
  none: { label: 'No Risk', message: 'Temperature is well above the damage point.' },
  watch: { label: 'Cold Watch', message: 'Temperature is close to the damage point. Monitor conditions.' },
  warning: { label: 'Damage Warning', message: 'Cold enough for some damage. Take protective action.' },
  critical: { label: 'Heavy Damage Risk', message: 'Cold enough for heavy damage.' },
}

function ForecastWarning({ first, coldest, isCrop }: ForecastRisk & { isCrop: boolean }) {
  const starts = isCrop ? 'Damage risk' : 'Frost'
  const critical = isCrop ? 'Heavy damage risk' : 'Critical freeze expected'
  const single = first.day === coldest.day

  return (
    <div className="risk-banner-forecast">
      <div style={{ color: riskConfig[first.riskLevel].color }}>
        {first.riskLevel === 'critical'
          ? `${critical} ${first.day}: low of ${Math.round(first.low)}°F` +
            (first.startsAt && `, ${isCrop ? 'starting' : 'frost from'} around ${first.startsAt}`)
          : `${starts} starts ${first.day}${first.startsAt && ` around ${first.startsAt}`}: ` +
            `low of ${Math.round(first.low)}°F`}
      </div>
      {!single && (
        <div style={{ color: riskConfig[coldest.riskLevel].color }}>
          {coldest.riskLevel === first.riskLevel
            ? 'Coldest'
            : critical}{' '}
          {coldest.day}: low of {Math.round(coldest.low)}°F
        </div>
      )}
    </div>
  )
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
  const text = data.cropLabel ? cropText[data.riskLevel] : cfg

  return (
    <div className="risk-banner" style={{ background: cfg.bg, borderColor: `${cfg.color}33` }}>
      <Icon size={28} color={cfg.color} />
      <div style={{ textAlign: 'left' }}>
        <div className="risk-banner-label" style={{ color: cfg.color }}>
          {text.label}
          {data.cropLabel && `: ${data.cropLabel}`}
        </div>
        <div className="risk-banner-message">{text.message}</div>
        {data.forecastRisk && (
          <ForecastWarning {...data.forecastRisk} isCrop={data.cropLabel !== ''} />
        )}
        {data.nightRisk && (
          <div className="risk-banner-night">
            Clear and calm {data.nightRisk.when}: low spots could get colder than forecast.
            {data.nightRisk.dryAir && ' Dry air could make it cool faster.'}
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