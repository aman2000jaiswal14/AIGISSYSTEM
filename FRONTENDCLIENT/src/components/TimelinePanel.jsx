import React from 'react';
import { Map as MapIcon, Play, Pause } from 'lucide-react';

export function TimelinePanel({
  isLeftPanelCollapsed,
  isRightPanelCollapsed,
  isTimelinePlaying,
  setIsTimelinePlaying,
  timelineIndex,
  handleTimelineChange,
  historyData
}) {
  return (
    <section className={`timeline-panel glass-panel ${isLeftPanelCollapsed ? 'expanded-left' : ''} ${isRightPanelCollapsed ? 'expanded-right' : ''}`}>
      <div className="timeline-header">
        <div className="timeline-title">
          <MapIcon size={14} style={{ color: 'var(--accent-cyan)' }} />
          <span>4D Time-Series Scrubber (Space + Time)</span>
        </div>
        <div className="timeline-controls">
          <button 
            className="c2-btn" 
            style={{ padding: '4px 10px', fontSize: '0.75rem' }}
            onClick={() => setIsTimelinePlaying(!isTimelinePlaying)}
            disabled={historyData.length === 0}
          >
            {isTimelinePlaying ? <Pause size={12} /> : <Play size={12} />}
            <span>{isTimelinePlaying ? 'Pause Playback' : 'Play Trail'}</span>
          </button>
          <div className="status-indicator">
            <span className={`status-dot ${timelineIndex !== 100 ? 'alert' : ''}`}></span>
            <span style={{ fontSize: '0.75rem', fontWeight: '600' }}>
              {timelineIndex === 100 ? 'LIVE TELEMETRY FEED' : 'HISTORICAL PLAYBACK'}
            </span>
          </div>
        </div>
      </div>

      <div className="timeline-scrubber-container">
        <span className="time-label">T-60 min</span>
        <input 
          type="range" 
          className="timeline-slider"
          min="0"
          max="100"
          value={timelineIndex}
          onChange={handleTimelineChange}
          disabled={historyData.length === 0}
        />
        <span className="time-label">{timelineIndex === 100 ? 'Now (Live)' : 'Selected Time'}</span>
      </div>
    </section>
  );
}
