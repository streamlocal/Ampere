import { useState, useEffect, useRef } from 'react';
import { GetBatteryStats, GetSystemTemperatures } from '../wailsjs/go/main/App';
import { AreaChart, Area, XAxis, YAxis, Tooltip, ResponsiveContainer, ReferenceLine } from 'recharts';

interface BatteryStats {
  chargeRate: number;
  voltage: number;
  powerState: string;
  currentLevel: number;
  fullCapacity: number;
  timeRemainingMin: number;
  isBatteryPresent: boolean;
}

interface HistoryPoint {
  time: string;
  rate: number;
  level: number;
}

const MAX_HISTORY = 120;

// Inline SVG icons — minimal, 1px stroke, system-tool style
const IconBattery = ({ size = 14 }: { size?: number }) => (
  <svg width={size} height={size} viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.2" strokeLinecap="round" strokeLinejoin="round">
    <rect x="1" y="4.5" width="12" height="7" rx="1.5" />
    <path d="M13 6.5h1.5a.5.5 0 0 1 .5.5v2a.5.5 0 0 1-.5.5H13" />
  </svg>
);

const IconZap = ({ size = 14 }: { size?: number }) => (
  <svg width={size} height={size} viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.2" strokeLinecap="round" strokeLinejoin="round">
    <path d="M8.5 1.5L3.5 9h4l-1 5.5 6-8h-4.5l.5-5z" />
  </svg>
);

const IconActivity = ({ size = 14 }: { size?: number }) => (
  <svg width={size} height={size} viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.2" strokeLinecap="round" strokeLinejoin="round">
    <path d="M1 8h3l2-4 2.5 8 2-4h3.5" />
  </svg>
);

const IconThermometer = ({ size = 14 }: { size?: number }) => (
  <svg width={size} height={size} viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.2" strokeLinecap="round" strokeLinejoin="round">
    <path d="M9.5 10.2V3a1.5 1.5 0 1 0-3 0v7.2a3 3 0 1 0 3 0z" />
  </svg>
);

const IconPlug = ({ size = 14 }: { size?: number }) => (
  <svg width={size} height={size} viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.2" strokeLinecap="round" strokeLinejoin="round">
    <path d="M5 1v4M11 1v4M4 5h8v2a4 4 0 0 1-4 4 4 4 0 0 1-4-4V5zM8 11v3" />
  </svg>
);

const IconClock = ({ size = 14 }: { size?: number }) => (
  <svg width={size} height={size} viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.2" strokeLinecap="round" strokeLinejoin="round">
    <circle cx="8" cy="8" r="6" />
    <path d="M8 4.5V8l2.5 1.5" />
  </svg>
);

const IconChevron = ({ size = 10 }: { size?: number }) => (
  <svg width={size} height={size} viewBox="0 0 10 10" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
    <path d="M3 4l2 2 2-2" />
  </svg>
);


export default function App() {
  const [stats, setStats] = useState<BatteryStats | null>(null);
  const [temps, setTemps] = useState<any[]>([]);
  const [page, setPage] = useState<'battery' | 'temps'>('battery');
  const [history, setHistory] = useState<HistoryPoint[]>([]);
  const tickRef = useRef(0);
  const chartWrapperRef = useRef<HTMLDivElement>(null);
  const lastMousePos = useRef<{ clientX: number; clientY: number } | null>(null);

  // Re-dispatch mouse position on chart data update for tooltip sync
  useEffect(() => {
    if (chartWrapperRef.current && lastMousePos.current) {
      const { clientX, clientY } = lastMousePos.current;
      const event = new MouseEvent('mousemove', {
        view: window,
        bubbles: true,
        cancelable: true,
        clientX,
        clientY,
      });
      const target = chartWrapperRef.current.querySelector('.recharts-wrapper') || chartWrapperRef.current;
      target.dispatchEvent(event);
    }
  }, [history]);

  useEffect(() => {
    const fetchStats = async () => {
      try {
        const [batteryData, tempsData] = await Promise.all([
          GetBatteryStats(),
          GetSystemTemperatures()
        ]);

        const batteryStats = batteryData as BatteryStats;
        setStats(batteryStats);
        setTemps(tempsData || []);

        tickRef.current += 1;
        const seconds = tickRef.current;
        const label = seconds >= 60 ? `${Math.floor(seconds / 60)}m${seconds % 60}s` : `${seconds}s`;

        setHistory(prev => {
          const next = [...prev, {
            time: label,
            rate: batteryStats.chargeRate,
            level: batteryStats.currentLevel,
          }];
          if (next.length > MAX_HISTORY) next.shift();
          return next;
        });
      } catch (err) {
        console.error("Failed to fetch battery stats:", err);
      }
    };

    fetchStats();
    const interval = setInterval(fetchStats, 1000);
    return () => clearInterval(interval);
  }, []);

  if (!stats) {
    return (
      <div className="mica-surface" style={{ height: '100vh', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
        <span style={{ color: 'var(--text-tertiary)', fontSize: 13 }}>Loading…</span>
      </div>
    );
  }

  if (!stats.isBatteryPresent) {
    return (
      <div className="mica-surface" style={{ height: '100vh', display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', gap: 12 }}>
        <span style={{ color: '#e2b93b', fontSize: 28 }}>⚠</span>
        <span style={{ color: 'var(--text-primary)', fontWeight: 600, fontSize: 15 }}>No Battery Detected</span>
        <span style={{ color: 'var(--text-tertiary)', fontSize: 12 }}>This system does not appear to have a battery.</span>
      </div>
    );
  }

  const isCharging = stats.powerState === "Charging";
  const isDischarging = stats.powerState === "Discharging";
  const isAcPlugged = stats.powerState === "AC Plugged In";

  // Determine accent based on state
  const absRate = Math.abs(stats.chargeRate);
  const isIdle = !isCharging && !isDischarging || (absRate === 0);

  let stateColor = 'var(--idle-color)';
  let stateClass = 'idle';
  
  if (isCharging && absRate > 0) {
    stateColor = 'var(--charge-color)';
    stateClass = 'charging';
  } else if (isDischarging && absRate > 0) {
    stateColor = 'var(--discharge-color)';
    stateClass = 'discharging';
  } else if (isAcPlugged || isIdle) {
    stateColor = 'var(--idle-color)';
    stateClass = 'idle';
  }

  // Rate formatting
  const rateDisplay = absRate >= 1000
    ? (absRate / 1000).toFixed(1)
    : absRate.toString();
  const rateUnit = absRate >= 1000 ? 'W' : 'mW';

  // Time remaining
  const hasTime = stats.timeRemainingMin > 0;
  const timeH = Math.floor(stats.timeRemainingMin / 60);
  const timeM = stats.timeRemainingMin % 60;

  // Rate sparkline (last 30 points)
  const sparkData = history.slice(-30);
  const sparkMax = Math.max(1, ...sparkData.map(d => Math.abs(d.rate)));

  return (
    <div className="mica-surface" style={{
      height: '100vh',
      display: 'flex',
      flexDirection: 'column',
      padding: '12px 16px 14px',
      gap: 0,
      overflow: 'hidden',
    }}>
      {/* ── Header ── */}
      <header style={{
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between',
        marginBottom: 14,
        // @ts-ignore
        '--wails-draggable': 'drag',
      } as any}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 14 }}>
          {/* App title */}
          <div style={{ display: 'flex', alignItems: 'center', gap: 7 }}>
            <IconZap size={15} />
            <span style={{
              fontFamily: 'var(--font-display)',
              fontSize: 14,
              fontWeight: 700,
              color: 'var(--text-primary)',
              letterSpacing: '-0.01em',
            }}>Ampere</span>
          </div>

          {/* Pivot tabs */}
          <div className="pivot-control" style={{ '--wails-draggable': 'no-drag' } as any}>
            <button
              className={`pivot-tab ${page === 'battery' ? 'active' : ''}`}
              onClick={() => setPage('battery')}
            >
              <IconBattery size={12} />
              Battery
            </button>
            <button
              className={`pivot-tab ${page === 'temps' ? 'active' : ''}`}
              onClick={() => setPage('temps')}
            >
              <IconThermometer size={12} />
              Temps
            </button>
          </div>
        </div>

        {/* Status badge */}
        <div className={`status-badge ${stateClass}`}>
          {isCharging && <IconZap size={10} />}
          {isAcPlugged && <IconPlug size={10} />}
          {isDischarging && <IconBattery size={10} />}
          {stats.powerState}
        </div>
      </header>

      {/* ── Content ── */}
      {page === 'battery' ? (
        <div style={{ display: 'flex', flexDirection: 'column', flex: 1, gap: 10, minHeight: 0 }}>

          {/* Top row: two columns */}
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10 }}>

            {/* Left column: Power Rate (hero metric) */}
            <div className="acrylic-card" style={{ padding: '14px 16px' }}>
              <div className="section-header" style={{ display: 'flex', alignItems: 'center', gap: 5, marginBottom: 10 }}>
                <IconActivity size={11} />
                {isCharging ? 'Charge Rate' : isDischarging ? 'Discharge Rate' : 'Power Rate'}
              </div>

              {/* Hero number */}
              <div style={{ display: 'flex', alignItems: 'baseline', gap: 4 }}>
                <span style={{
                  fontFamily: 'var(--font-display)',
                  fontSize: 36,
                  fontWeight: 700,
                  lineHeight: 1,
                  color: stateColor,
                  fontVariantNumeric: 'tabular-nums',
                  letterSpacing: '-0.02em',
                }}>
                  {rateDisplay}
                </span>
                <span style={{
                  fontSize: 14,
                  fontWeight: 400,
                  color: 'var(--text-dimmed)',
                }}>
                  {rateUnit}
                </span>
              </div>

              {/* Mini sparkline bar */}
              <div style={{ marginTop: 12 }}>
                <div className="progress-track">
                  <div
                    className="progress-fill"
                    style={{
                      width: `${Math.min(100, (absRate / sparkMax) * 100)}%`,
                      background: stateColor,
                    }}
                  />
                </div>
              </div>
            </div>

            {/* Right column: Level + Voltage stacked */}
            <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>

              {/* Battery Level */}
              <div className="acrylic-card" style={{ padding: '12px 16px', flex: 1 }}>
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                  <span className="metric-label">
                    <IconBattery size={12} />
                    Level
                  </span>
                  <span className="metric-value" style={{ fontSize: 20, fontWeight: 600 }}>
                    {stats.currentLevel}<span className="unit">%</span>
                  </span>
                </div>
                <div className="progress-track" style={{ marginTop: 8 }}>
                  <div
                    className="progress-fill"
                    style={{
                      width: `${stats.currentLevel}%`,
                      background: !isIdle ? (stats.currentLevel > 20 ? 'var(--charge-color)' : 'var(--discharge-color)') : 'var(--idle-color)',
                    }}
                  />
                </div>
              </div>

              {/* Voltage */}
              <div className="acrylic-card" style={{ padding: '12px 16px', flex: 1 }}>
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                  <span className="metric-label">
                    <IconZap size={12} />
                    Voltage
                  </span>
                  <span className="metric-value" style={{ fontSize: 20, fontWeight: 600 }}>
                    {stats.voltage > 0 ? stats.voltage.toFixed(2) : '—'}<span className="unit">V</span>
                  </span>
                </div>
              </div>
            </div>
          </div>

          {/* Detail rows card */}
          <div className="acrylic-card" style={{ padding: '10px 16px' }}>
            <div className="metric-row">
              <span className="metric-label">
                <IconBattery size={12} />
                Full Capacity
              </span>
              <span className="metric-value" style={{ fontSize: 14, fontWeight: 600 }}>
                {stats.fullCapacity.toLocaleString()}<span className="unit">mWh</span>
              </span>
            </div>
            <div className="metric-row" style={{ padding: '8px 0' }}>
              <span className="metric-label" style={{ fontSize: 13 }}>
                <IconClock size={13} />
                {isCharging ? 'Time to Charged' : 'Battery Life Remaining'}
              </span>
              <span className="metric-value" style={{ fontSize: 20, fontWeight: 700 }}>
                {hasTime ? (
                  <>{timeH}<span className="unit">h</span> {timeM}<span className="unit">m</span></>
                ) : (
                  <span style={{ color: 'var(--text-dimmed)' }}>—</span>
                )}
              </span>
            </div>
          </div>

          {/* Power Activity Chart */}
          <div className="acrylic-card" style={{ flex: 1, minHeight: 0, padding: '10px 14px 8px', display: 'flex', flexDirection: 'column' }}>
            <div className="section-header" style={{ display: 'flex', alignItems: 'center', gap: 5, marginBottom: 4 }}>
              <IconActivity size={11} />
              Power Activity
            </div>
            <div
              ref={chartWrapperRef}
              style={{ flex: 1, minHeight: 0 }}
              onMouseMove={(e) => {
                lastMousePos.current = { clientX: e.clientX, clientY: e.clientY };
              }}
              onMouseLeave={() => {
                lastMousePos.current = null;
              }}
            >
              <ResponsiveContainer width="100%" height="100%">
                <AreaChart data={history} margin={{ top: 6, right: 6, left: 6, bottom: 0 }}>
                  <defs>
                    <linearGradient id="chargeGrad" x1="0" y1="0" x2="0" y2="1">
                      <stop offset="0%" stopColor="#4ecca3" stopOpacity={0.2} />
                      <stop offset="100%" stopColor="#4ecca3" stopOpacity={0.02} />
                    </linearGradient>
                    <linearGradient id="dischargeGrad" x1="0" y1="1" x2="0" y2="0">
                      <stop offset="0%" stopColor="#e8786a" stopOpacity={0.2} />
                      <stop offset="100%" stopColor="#e8786a" stopOpacity={0.02} />
                    </linearGradient>
                  </defs>
                  <XAxis
                    dataKey="time"
                    tick={{ fill: '#50536a', fontSize: 9, fontFamily: 'var(--font-body)' }}
                    tickLine={false}
                    axisLine={{ stroke: 'rgba(255,255,255,0.04)' }}
                    interval="preserveStartEnd"
                    minTickGap={40}
                  />
                  <YAxis
                    tick={{ fill: '#50536a', fontSize: 9, fontFamily: 'var(--font-body)' }}
                    tickLine={false}
                    axisLine={false}
                    domain={[(dataMin: number) => Math.min(-22000, dataMin), (dataMax: number) => Math.max(35000, dataMax)]}
                    tickFormatter={(v: number) => {
                      if (v === 0) return '0';
                      const abs = Math.abs(v) >= 1000 ? `${(Math.abs(v) / 1000).toFixed(0)}W` : `${Math.abs(v)}`;
                      return v > 0 ? `+${abs}` : `-${abs}`;
                    }}
                    width={40}
                  />
                  <Tooltip
                    isAnimationActive={false}
                    contentStyle={{
                      background: 'rgba(30, 30, 36, 0.95)',
                      border: '1px solid rgba(255,255,255,0.06)',
                      borderRadius: 5,
                      fontSize: 11,
                      fontFamily: 'var(--font-body)',
                      color: 'var(--text-secondary)',
                      padding: '6px 10px',
                      boxShadow: '0 4px 16px rgba(0,0,0,0.3)',
                    }}
                    labelStyle={{ color: 'var(--text-dimmed)', fontSize: 10 }}
                    formatter={(value: any) => [
                      `${Math.abs(value).toLocaleString()} mW`,
                      value > 0 ? 'Charging' : value < 0 ? 'Discharging' : 'Idle'
                    ]}
                  />
                  <Area
                    type="monotone"
                    dataKey={(d: HistoryPoint) => (d.rate > 0 ? d.rate : 0)}
                    name="Charging"
                    stroke="#4ecca3"
                    strokeWidth={1.5}
                    fill="url(#chargeGrad)"
                    baseValue={0}
                    dot={false}
                    isAnimationActive={false}
                  />
                  <Area
                    type="monotone"
                    dataKey={(d: HistoryPoint) => (d.rate < 0 ? d.rate : 0)}
                    name="Discharging"
                    stroke="#e8786a"
                    strokeWidth={1.5}
                    fill="url(#dischargeGrad)"
                    baseValue={0}
                    dot={false}
                    isAnimationActive={false}
                  />
                  <ReferenceLine
                    y={0}
                    stroke="var(--idle-color)"
                    strokeWidth={2}
                    strokeOpacity={0.8}
                  />
                </AreaChart>
              </ResponsiveContainer>
            </div>
          </div>
        </div>
      ) : (
        /* ── Temperatures Page ── */
        <div style={{ flex: 1, overflow: 'auto', minHeight: 0 }} className="custom-scrollbar">
          {temps.length === 0 ? (
            <div className="acrylic-card" style={{
              padding: '32px 16px',
              textAlign: 'center',
              color: 'var(--text-tertiary)',
              fontSize: 12,
            }}>
              No temperature sensors accessible.
            </div>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
              {temps.map((t, i) => {
                const tempState = (t.state || '').toLowerCase();
                let stateClassName = '';
                if (tempState.includes('extreme')) stateClassName = 'temp-extreme';
                else if (tempState.includes('hot')) stateClassName = 'temp-hot';
                else if (tempState.includes('warm')) stateClassName = 'temp-warm';
                else if (tempState.includes('cool') || tempState.includes('cold')) stateClassName = 'temp-cool';
                else stateClassName = 'temp-normal';

                // Temperature bar width (0–100°C scale)
                const tempPct = Math.min(100, Math.max(0, (t.tempCelsius / 100) * 100));

                return (
                  <div key={i} className="acrylic-card" style={{ padding: '10px 16px' }}>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 6 }}>
                      <span className="metric-label">
                        <IconThermometer size={12} />
                        {t.name}
                      </span>
                      <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                        <span className={`temp-state ${stateClassName}`}>{t.state}</span>
                        <span className="metric-value" style={{ fontSize: 16, fontWeight: 600 }}>
                          {t.tempCelsius.toFixed(1)}<span className="unit">°C</span>
                        </span>
                      </div>
                    </div>
                    <div className="progress-track">
                      <div
                        className="progress-fill"
                        style={{
                          width: `${tempPct}%`,
                          background: tempState.includes('extreme') || tempState.includes('hot')
                            ? 'var(--discharge-color)'
                            : tempState.includes('warm')
                              ? '#e2b93b'
                              : 'var(--charge-color)',
                        }}
                      />
                    </div>
                  </div>
                );
              })}
            </div>
          )}
        </div>
      )}
    </div>
  );
}
