import React, { useEffect, useRef } from 'react';
import maplibregl from 'maplibre-gl';
import 'maplibre-gl/dist/maplibre-gl.css';
import { Navigation, Compass, Activity, Battery } from 'lucide-react';

const DEFAULT_LAT = 28.6139;
const DEFAULT_LON = 77.2090;

export function MapViewport({
  mapContainerRef,
  fleet,
  selectedEntity,
  setSelectedEntity,
  timelineIndex,
  historyData,
  mapRef,
  trailSourceAddedRef,
  markersRef,
  isLeftPanelCollapsed
}) {

  // Initialize Maplibre GL Map once
  useEffect(() => {
    if (mapRef.current) return;

    const offlineTacticalStyle = {
      version: 8,
      sources: {
        gridSource: {
          type: 'geojson',
          data: {
            type: 'FeatureCollection',
            features: []
          }
        }
      },
      layers: [
        {
          id: 'background',
          type: 'background',
          paint: {
            'background-color': '#0d131f'
          }
        },
        {
          id: 'grid-lines',
          type: 'background',
          paint: {
            'background-color': '#0f172a'
          }
        }
      ]
    };

    mapRef.current = new maplibregl.Map({
      container: mapContainerRef.current,
      style: offlineTacticalStyle,
      center: [DEFAULT_LON, DEFAULT_LAT],
      zoom: 13.5,
      pitch: 45
    });

    mapRef.current.addControl(new maplibregl.NavigationControl(), 'top-left');

    mapRef.current.on('load', () => {
      addTacticalGridLines(mapRef.current);

      mapRef.current.addSource('trail-source', {
        type: 'geojson',
        data: {
          type: 'FeatureCollection',
          features: []
        }
      });

      mapRef.current.addLayer({
        id: 'trail-layer',
        type: 'line',
        source: 'trail-source',
        layout: {
          'line-join': 'round',
          'line-cap': 'round'
        },
        paint: {
          'line-color': '#06b6d4',
          'line-width': 4,
          'line-opacity': 0.75,
          'line-dasharray': [2, 2]
        }
      });

      trailSourceAddedRef.current = true;
    });

    // Populate initial markers
    fleet.forEach(entity => {
      const el = document.createElement('div');
      el.className = 'custom-marker';
      el.innerHTML = `
        <div class="marker-beacon ripple"></div>
        <div class="marker-uav">
          <svg viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="#06b6d4" stroke-width="3">
            ${entity.type === 'UAV' 
              ? '<path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"></path><polyline points="3.27 6.96 12 12.01 20.73 6.96"></polyline><line x1="12" y1="22.08" x2="12" y2="12"></line>'
              : '<rect x="3" y="11" width="18" height="10" rx="2"></rect><circle cx="7" cy="21" r="2"></circle><circle cx="17" cy="21" r="2"></circle><path d="M12 2v9"></path>'
            }
          </svg>
        </div>
        <div class="marker-label">${entity.name}</div>
      `;

      el.addEventListener('click', () => {
        setSelectedEntity(entity.id);
      });

      const marker = new maplibregl.Marker({ element: el })
        .setLngLat([entity.longitude, entity.latitude])
        .addTo(mapRef.current);

      markersRef.current[entity.id] = marker;
    });

  }, []);

  const addTacticalGridLines = (mapInstance) => {
    const center = [DEFAULT_LON, DEFAULT_LAT];
    const rings = [0.005, 0.012, 0.022];
    
    const features = rings.map((r, ringIdx) => {
      const coordinates = [];
      const steps = 64;
      for (let i = 0; i <= steps; i++) {
        const theta = (i / steps) * (2 * Math.PI);
        const lon = center[0] + r * Math.cos(theta);
        const lat = center[1] + r * Math.sin(theta) * 0.85;
        coordinates.push([lon, lat]);
      }
      return {
        type: 'Feature',
        properties: { ringIndex: ringIdx },
        geometry: {
          type: 'LineString',
          coordinates: coordinates
        }
      };
    });

    mapInstance.addSource('tactical-grid', {
      type: 'geojson',
      data: {
        type: 'FeatureCollection',
        features: features
      }
    });

    mapInstance.addLayer({
      id: 'tactical-grid-layer',
      type: 'line',
      source: 'tactical-grid',
      paint: {
        'line-color': '#06b6d4',
        'line-width': 1,
        'line-opacity': 0.15
      }
    });
  };

  const selectedEntityData = fleet.find(f => f.id === selectedEntity) || {};

  return (
    <>
      <div ref={mapContainerRef} className={`map-viewport ${isLeftPanelCollapsed ? 'left-collapsed' : 'left-expanded'}`} />
      {selectedEntityData.name && (
        <div className="hud-overlay glass-panel glow-border-cyan">
          <div className="hud-item">
            <div className="hud-icon-wrap"><Navigation style={{ transform: `rotate(${selectedEntityData.heading}deg)` }} size={16} /></div>
            <div className="hud-data">
              <label>Heading</label>
              <span>{Math.round(selectedEntityData.heading)}°</span>
            </div>
          </div>
          <div className="hud-item">
            <div className="hud-icon-wrap"><Compass size={16} /></div>
            <div className="hud-data">
              <label>Altitude</label>
              <span>{Math.round(selectedEntityData.altitude)} m</span>
            </div>
          </div>
          <div className="hud-item">
            <div className="hud-icon-wrap"><Activity size={16} /></div>
            <div className="hud-data">
              <label>Speed</label>
              <span>{parseFloat(selectedEntityData.speed).toFixed(1)} m/s</span>
            </div>
          </div>
          <div className="hud-item">
            <div className="hud-icon-wrap"><Battery size={16} /></div>
            <div className="hud-data">
              <label>Battery</label>
              <span>{selectedEntityData.battery}%</span>
            </div>
          </div>
        </div>
      )}
    </>
  );
}
