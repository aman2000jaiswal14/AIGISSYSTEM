import React from 'react';
import { List, Terminal as TermIcon, TrendingUp } from 'lucide-react';
import { LineChart, Line, XAxis, YAxis, ResponsiveContainer, Tooltip } from 'recharts';

export function SidebarLeft({
  isCollapsed,
  fleet,
  selectedEntity,
  setSelectedEntity,
  executeC2Command,
  terminalLogs,
  speedAltChartData
}) {
  return (
    <section className={`side-panel left glass-panel ${isCollapsed ? 'collapsed' : ''}`}>
      <div className="panel-header">
        <h2><List size={14} style={{ color: 'var(--accent-cyan)' }} /> Active Assets</h2>
        <span style={{ fontSize: '0.7rem', color: 'var(--text-secondary)' }}>Count: {fleet.length}</span>
      </div>

      <div className="panel-content">
        {/* Fleet List — scrollable, no hard height cap */}
        <div style={{ display: 'flex', flexDirection: 'column', gap: '8px', overflowY: 'auto', flexShrink: 0 }}>
          {fleet.map(entity => (
            <div 
              key={entity.id} 
              className={`fleet-card ${selectedEntity === entity.id ? 'selected' : ''}`}
              onClick={() => setSelectedEntity(entity.id)}
            >
              <div className="fleet-card-header">
                <h3>{entity.name}</h3>
                <span className="fleet-status-badge active">{entity.status}</span>
              </div>
              <div className="fleet-metrics-grid">
                <div className="metric-item">
                  <span className="metric-label">Alt</span>
                  <span className="metric-value">{Math.round(entity.altitude)}m</span>
                </div>
                <div className="metric-item">
                  <span className="metric-label">Spd</span>
                  <span className="metric-value">{entity.speed.toFixed(1)}m/s</span>
                </div>
                <div className="metric-item">
                  <span className="metric-label">Bat</span>
                  <span className="metric-value">{entity.battery}%</span>
                </div>
              </div>
            </div>
          ))}
        </div>

        {/* Command Control Console */}
        <div className="command-console">
          <div style={{ display: 'flex', alignItems: 'center', gap: '6px', color: 'var(--accent-cyan)', fontWeight: '600', fontSize: '0.65rem', textTransform: 'uppercase' }}>
            <TermIcon size={12} /> C2 Operations Control
          </div>
          <div className="console-actions-row">
            <button className="c2-btn primary" onClick={() => executeC2Command('ORBIT')}>Orbit Hold</button>
            <button className="c2-btn" onClick={() => executeC2Command('RTL')}>RTL Home</button>
            <button className="c2-btn" onClick={() => executeC2Command('LAND')}>Land Now</button>
            <button className="c2-btn" onClick={() => executeC2Command('PING')}>Ping Node</button>
          </div>
          <div className="console-terminal">
            {terminalLogs.map((logLine, idx) => (
              <div key={idx} style={{ margin: '1px 0', textOverflow: 'ellipsis', overflow: 'hidden', whiteSpace: 'nowrap' }}>{logLine}</div>
            ))}
          </div>
        </div>

        {/* Recharts chart */}
        <div className="chart-box">
          <div className="chart-title">
            <span>Real-Time Alt/Speed profiles</span>
            <TrendingUp size={12} style={{ color: 'var(--accent-cyan)' }} />
          </div>
          <div style={{ width: '100%', height: '100px' }}>
            <ResponsiveContainer width="100%" height="100%">
              <LineChart data={speedAltChartData} margin={{ top: 0, right: 0, left: -30, bottom: 0 }}>
                <XAxis dataKey="time" hide />
                <YAxis domain={['auto', 'auto']} style={{ fontSize: '0.6rem', fill: 'var(--text-secondary)' }} />
                <Tooltip contentStyle={{ background: '#000', border: '1px solid var(--border-subtle)', fontSize: '0.65rem' }} />
                <Line type="monotone" dataKey="Altitude" stroke="var(--accent-cyan)" strokeWidth={2} dot={false} />
                <Line type="monotone" dataKey="Speed" stroke="var(--accent-blue)" strokeWidth={1.5} dot={false} />
              </LineChart>
            </ResponsiveContainer>
          </div>
        </div>
      </div>
    </section>
  );
}
