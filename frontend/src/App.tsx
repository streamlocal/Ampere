import { useState, useEffect, useRef } from 'react';
import { GetBatteryStats, GetProcessPowerStats, GetSystemTemperatures } from '../wailsjs/go/main/App';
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

interface ProcessPowerStat {
  pid: number;
  name: string;
  powerMW: number;
  energyShare: number;
  cpuPercent: number;
  memoryMB: number;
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

const IconCpu = ({ size = 14 }: { size?: number }) => (
  <svg width={size} height={size} viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.2" strokeLinecap="round" strokeLinejoin="round">
    <rect x="4" y="4" width="8" height="8" rx="1" />
    <path d="M6 1.5v2.5M10 1.5v2.5M6 12v2.5M10 12v2.5M1.5 6H4M1.5 10H4M12 6h2.5M12 10h2.5" />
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
  const [processes, setProcesses] = useState<ProcessPowerStat[]>([]);
  const [page, setPage] = useState<'battery' | 'temps' | 'processes'>('battery');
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
        const [batteryData, tempsData, procData] = await Promise.all([
          GetBatteryStats(),
          GetSystemTemperatures(),
          GetProcessPowerStats().catch(() => [])
        ]);

        const batteryStats = batteryData as BatteryStats;
        setStats(batteryStats);
        setTemps(tempsData || []);
        setProcesses((procData || []) as ProcessPowerStat[]);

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

  const isCharging = stats.powerState === "Charging";
  const isDischarging = stats.powerState === "Discharging";
  const isAcPlugged = stats.powerState === "AC Plugged In";
  const statusLabel = stats.isBatteryPresent ? stats.powerState : 'No Battery';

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
      padding: '12px 14px 14px',
      gap: 0,
      overflow: 'hidden',
    }}>
      {/* ── Header ── */}
      <header style={{
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between',
        gap: 8,
        marginBottom: 14,
        // @ts-ignore
        '--wails-draggable': 'drag',
      } as any}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8, minWidth: 0 }}>
          {/* App title */}
          <div style={{ display: 'flex', alignItems: 'center', gap: 5, flexShrink: 0 }}>
            <IconZap size={13} />
            <span style={{
              fontFamily: 'var(--font-display)',
              fontSize: 13,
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
              <IconBattery size={11} />
              Battery
            </button>
            <button
              className={`pivot-tab ${page === 'temps' ? 'active' : ''}`}
              onClick={() => setPage('temps')}
            >
              <IconThermometer size={11} />
              Temps
            </button>
            <button
              className={`pivot-tab ${page === 'processes' ? 'active' : ''}`}
              onClick={() => setPage('processes')}
            >
              <IconCpu size={11} />
              Processes
            </button>
          </div>
        </div>

        {/* Status badge */}
        <div className={`status-badge ${stateClass}`}>
          {isCharging && <IconZap size={10} />}
          {isAcPlugged && <IconPlug size={10} />}
          {isDischarging && <IconBattery size={10} />}
          {statusLabel}
        </div>
      </header>

      {/* ── Content ── */}
      {page === 'battery' ? (
        !stats.isBatteryPresent ? (
          <div style={{ flex: 1, display: 'flex', alignItems: 'center', justifyContent: 'center', minHeight: 0 }}>
            <div className="acrylic-card" style={{ width: '100%', padding: '32px 16px', textAlign: 'center', display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 12 }}>
              <span style={{ color: '#e2b93b', fontSize: 28 }}>⚠</span>
              <span style={{ color: 'var(--text-primary)', fontWeight: 600, fontSize: 15 }}>No Battery Detected</span>
              <span style={{ color: 'var(--text-tertiary)', fontSize: 12 }}>Battery telemetry is unavailable on this system.</span>
              <span style={{ color: 'var(--text-tertiary)', fontSize: 12 }}>Temperature and per-process monitoring are still available.</span>
            </div>
          </div>
        ) : (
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
        )
      ) : page === 'temps' ? (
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
      ) : (
        /* ── Processes Page ── */
        <div style={{ display: 'flex', flexDirection: 'column', flex: 1, gap: 8, minHeight: 0 }}>
          {(() => {
            const totalProcMW = processes.reduce((sum, p) => sum + (p.powerMW || 0), 0);
            const totalDisp = totalProcMW >= 1000 ? `${(totalProcMW / 1000).toFixed(2)} W` : `${totalProcMW.toFixed(0)} mW`;
            return (
              <div className="acrylic-card" style={{ padding: '10px 14px', display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                <span className="metric-label">
                  <IconCpu size={12} />
                  Active App Power ({processes.length})
                </span>
                <span className="metric-value" style={{ fontSize: 14, fontWeight: 600 }}>
                  {totalDisp}
                </span>
              </div>
            );
          })()}

          <div style={{ flex: 1, overflow: 'auto', minHeight: 0 }} className="custom-scrollbar">
            {processes.length === 0 ? (
              <div className="acrylic-card" style={{
                padding: '32px 16px',
                textAlign: 'center',
                color: 'var(--text-tertiary)',
                fontSize: 12,
              }}>
                Sampling process power telemetry…
              </div>
            ) : (
              <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                {processes.map((p) => {
                  const pwrDisplay = p.powerMW >= 1000
                    ? (p.powerMW / 1000).toFixed(2)
                    : p.powerMW >= 10
                      ? p.powerMW.toFixed(0)
                      : p.powerMW.toFixed(1);
                  const pwrUnit = p.powerMW >= 1000 ? 'W' : 'mW';
                  const barPct = Math.min(100, Math.max(2, p.energyShare));
                  const barColor = p.energyShare >= 35
                    ? 'var(--discharge-color)'
                    : p.energyShare >= 15
                      ? '#e2b93b'
                      : 'var(--accent)';

                  return (
                    <div key={p.pid} className="acrylic-card" style={{ padding: '9px 14px' }}>
                      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8, marginBottom: 4 }}>
                        <div style={{ display: 'flex', alignItems: 'center', gap: 6, minWidth: 0, flex: 1 }}>
                          <span
                            title={p.name}
                            style={{
                              fontSize: 12,
                              fontWeight: 500,
                              color: 'var(--text-primary)',
                              whiteSpace: 'nowrap',
                              overflow: 'hidden',
                              textOverflow: 'ellipsis',
                            }}
                          >
                            {p.name}
                          </span>
                          <span style={{
                            fontSize: 10,
                            color: 'var(--text-dimmed)',
                            fontFamily: 'var(--font-mono)',
                            flexShrink: 0,
                          }}>
                            #{p.pid}
                          </span>
                        </div>
                        <div style={{ display: 'flex', alignItems: 'baseline', gap: 6, flexShrink: 0 }}>
                          <span style={{ fontSize: 10, color: 'var(--text-tertiary)', fontVariantNumeric: 'tabular-nums' }}>
                            {p.energyShare.toFixed(0)}%
                          </span>
                          <span className="metric-value" style={{ fontSize: 14, fontWeight: 600 }}>
                            {pwrDisplay}<span className="unit">{pwrUnit}</span>
                          </span>
                        </div>
                      </div>

                      <div className="progress-track" style={{ marginBottom: 5 }}>
                        <div
                          className="progress-fill"
                          style={{
                            width: `${barPct}%`,
                            background: barColor,
                          }}
                        />
                      </div>

                      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', fontSize: 10.5, color: 'var(--text-tertiary)', fontVariantNumeric: 'tabular-nums' }}>
                        <span>CPU {p.cpuPercent.toFixed(1)}%</span>
                        <span>RAM {p.memoryMB.toFixed(0)} MB</span>
                      </div>
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
