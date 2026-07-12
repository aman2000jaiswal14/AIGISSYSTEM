import React from 'react';
import { Activity, Database, Cpu } from 'lucide-react';

export function Header({ statusMsg }) {
  return (
    <header className="app-header">
      <div className="logo-section">
        <Activity className="pulse-led" style={{ color: 'var(--accent-cyan)' }} />
        <h1>BrahmaAxis 4D C2 Portal</h1>
      </div>
      <div className="system-status">
        <div className="status-indicator">
          <span className="status-dot"></span>
          <span style={{ color: 'var(--text-secondary)' }}>{statusMsg}</span>
        </div>
        <div className="status-indicator">
          <Database size={14} style={{ color: 'var(--accent-cyan)' }} />
          <span>Port: 7410</span>
        </div>
        <div className="status-indicator">
          <Cpu size={14} style={{ color: 'var(--accent-cyan)' }} />
          <span>AI Online</span>
        </div>
        <div className="status-indicator" style={{ fontFamily: 'var(--font-mono)' }}>
          {new Date().toLocaleTimeString()}
        </div>
      </div>
    </header>
  );
}
