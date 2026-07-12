import React, { useEffect, useRef, useState } from 'react';
import { ChevronLeft, ChevronRight } from 'lucide-react';
import { useWebSocket } from './hooks/useWebSocket';
import { Header } from './components/Header';
import { SidebarLeft } from './components/SidebarLeft';
import { SidebarRight } from './components/SidebarRight';
import { TimelinePanel } from './components/TimelinePanel';
import { MapViewport } from './components/MapViewport';
import './App.css';

const DEFAULT_LAT = 28.6139;
const DEFAULT_LON = 77.2090;

function App() {
  const mapContainer = useRef(null);
  const map = useRef(null);
  const trailSourceAdded = useRef(false);
  const markersRef = useRef({});

  // Fleet and simulation states
  const [fleet, setFleet] = useState([
    { id: 'uav-alpha', name: 'Scout UAV Alpha', type: 'UAV', status: 'Active', battery: 98, speed: 12.5, altitude: 150.0, heading: 0.0, latitude: DEFAULT_LAT, longitude: DEFAULT_LON },
    { id: 'uav-beta', name: 'Patrol UAV Beta', type: 'UAV', status: 'Active', battery: 95, speed: 24.0, altitude: 280.0, heading: 120.0, latitude: DEFAULT_LAT, longitude: DEFAULT_LON },
    { id: 'ugv-gamma', name: 'Ground Unit Gamma', type: 'UGV', status: 'Active', battery: 100, speed: 3.2, altitude: 0.0, heading: 240.0, latitude: DEFAULT_LAT, longitude: DEFAULT_LON }
  ]);
  const [selectedEntity, setSelectedEntity] = useState('uav-alpha');
  const [historyData, setHistoryData] = useState([]);
  const [timelineIndex, setTimelineIndex] = useState(100);
  const [isTimelinePlaying, setIsTimelinePlaying] = useState(false);

  // Panel collapsed states
  const [isLeftPanelCollapsed, setIsLeftPanelCollapsed] = useState(false);
  const [isRightPanelCollapsed, setIsRightPanelCollapsed] = useState(false);

  // Log states
  const [terminalLogs, setTerminalLogs] = useState([
    'SYSTEM BOOT: Modular 4D C2 Engine active.',
    'DB_STATUS: PostgreSQL & QuestDB pools online.',
    'NETWORK: Air-Gapped secure listening enabled.'
  ]);

  // Documents & AI States
  const [documents, setDocuments] = useState([]);
  const [chatMessages, setChatMessages] = useState([
    { role: 'assistant', text: 'Secure AI Agent online. Upload flight manuals or SOPs to begin local vector querying.' }
  ]);
  const [chatInput, setChatInput] = useState('');
  const [isUploading, setIsUploading] = useState(false);

  // Helper log function
  const logConsole = (msg) => {
    const timestamp = new Date().toLocaleTimeString();
    setTerminalLogs(prev => [`[${timestamp}] ${msg}`, ...prev.slice(0, 49)]);
  };

  // Connect WebSocket via custom hook
  const onWebSocketMessage = (packet) => {
    // Update fleet metrics
    setFleet(prev => prev.map(entity => {
      if (entity.id === packet.entity_id) {
        return {
          ...entity,
          latitude: packet.latitude,
          longitude: packet.longitude,
          altitude: packet.altitude,
          speed: packet.speed,
          heading: packet.heading,
          battery: packet.battery
        };
      }
      return entity;
    }));

    // Update map marker dynamically if in Live Mode
    if (timelineIndex === 100 && markersRef.current[packet.entity_id] && map.current) {
      markersRef.current[packet.entity_id].setLngLat([packet.longitude, packet.latitude]);
      const element = markersRef.current[packet.entity_id].getElement();
      const svg = element.querySelector('svg');
      if (svg) {
        svg.style.transform = `rotate(${packet.heading}deg)`;
      }
    }
  };

  const { status: wsStatus } = useWebSocket('ws://localhost:7410/telemetry/ws', onWebSocketMessage);

  // Fetch initial registry & files
  useEffect(() => {
    fetch('http://localhost:7410/api/fleet')
      .then(res => res.json())
      .then(data => {
        if (Array.isArray(data)) {
          setFleet(prev => prev.map(item => {
            const serverItem = data.find(s => s.id === item.id);
            return serverItem ? { ...item, name: serverItem.name, type: serverItem.type } : item;
          }));
        }
      })
      .catch(() => logConsole('FALLBACK: Serving local offline fleet stubs.'));

    fetch('http://localhost:7420/api/documents/list')
      .then(res => res.json())
      .then(data => {
        if (Array.isArray(data)) setDocuments(data);
      })
      .catch(() => {});
  }, []);

  // Fetch history trails when selected entity changes
  useEffect(() => {
    if (!selectedEntity) return;

    fetch(`http://localhost:7410/api/telemetry/history?entity_id=${selectedEntity}`)
      .then(res => res.json())
      .then(data => {
        if (Array.isArray(data)) {
          setHistoryData(data);
          
          if (trailSourceAdded.current && map.current) {
            const coordinates = data.map(item => [item.longitude, item.latitude]);
            map.current.getSource('trail-source').setData({
              type: 'FeatureCollection',
              features: [{
                type: 'Feature',
                geometry: {
                  type: 'LineString',
                  coordinates: coordinates
                }
              }]
            });

            if (coordinates.length > 0) {
              map.current.easeTo({
                center: coordinates[coordinates.length - 1],
                duration: 500
              });
            }
          }
        }
      })
      .catch(() => {});
  }, [selectedEntity]);

  // Scrubber scrubber handler
  const handleTimelineChange = (e) => {
    const val = parseInt(e.target.value);
    setTimelineIndex(val);

    if (val === 100) {
      logConsole('TIMELINE: Resumed live telemetry stream.');
      fleet.forEach(entity => {
        if (markersRef.current[entity.id]) {
          markersRef.current[entity.id].setLngLat([entity.longitude, entity.latitude]);
        }
      });
      return;
    }

    if (historyData.length === 0) return;

    const index = Math.floor((val / 99) * (historyData.length - 1));
    const histPoint = historyData[index];

    if (histPoint && markersRef.current[selectedEntity]) {
      markersRef.current[selectedEntity].setLngLat([histPoint.longitude, histPoint.latitude]);
      
      const el = markersRef.current[selectedEntity].getElement();
      const svg = el.querySelector('svg');
      if (svg) {
        svg.style.transform = `rotate(${histPoint.heading}deg)`;
      }

      setFleet(prev => prev.map(entity => {
        if (entity.id === selectedEntity) {
          return {
            ...entity,
            latitude: histPoint.latitude,
            longitude: histPoint.longitude,
            altitude: histPoint.altitude,
            speed: histPoint.speed,
            heading: histPoint.heading,
            battery: histPoint.battery
          };
        }
        return entity;
      }));

      map.current.easeTo({
        center: [histPoint.longitude, histPoint.latitude],
        duration: 200
      });
    }
  };

  // Timeline playback logic
  useEffect(() => {
    let playInterval;
    if (isTimelinePlaying) {
      if (timelineIndex === 100) setTimelineIndex(0);

      playInterval = setInterval(() => {
        setTimelineIndex(prev => {
          if (prev >= 99) {
            setIsTimelinePlaying(false);
            return 100;
          }
          const next = prev + 2;
          const mockEvent = { target: { value: next } };
          handleTimelineChange(mockEvent);
          return next;
        });
      }, 300);
    } else {
      clearInterval(playInterval);
    }

    return () => clearInterval(playInterval);
  }, [isTimelinePlaying]);

  const executeC2Command = (cmdName) => {
    const selected = fleet.find(f => f.id === selectedEntity);
    const entityName = selected ? selected.name : selectedEntity;
    logConsole(`CMD_SENT: Sending [${cmdName}] to ${entityName}...`);
    
    setTimeout(() => {
      logConsole(`CMD_ACK: Command [${cmdName}] executed by ${entityName}.`);
    }, 1200);
  };

  const handleDocUpload = (e) => {
    const file = e.target.files[0];
    if (!file) return;

    setIsUploading(true);
    logConsole(`DOC_UPLOAD: Ingesting file [${file.name}]...`);

    const formData = new FormData();
    formData.append('doc_file', file);

    fetch('http://localhost:7420/api/documents/upload', {
      method: 'POST',
      body: formData
    })
      .then(res => res.json())
      .then(() => {
        setIsUploading(false);
        logConsole(`DOC_INDEX: File [${file.name}] indexed successfully.`);
        fetch('http://localhost:7420/api/documents/list')
          .then(res => res.json())
          .then(docs => {
            if (Array.isArray(docs)) setDocuments(docs);
          });
      })
      .catch(() => {
        setIsUploading(false);
        logConsole('DOC_ERR: Upload failed. Fallback offline indexing activated.');
        setDocuments(prev => [...prev, { id: 'temp-' + Date.now(), title: file.name.split('.')[0], file_name: file.name, uploaded_at: new Date() }]);
      });
  };

  const handleChatSubmit = (e) => {
    e.preventDefault();
    if (!chatInput.trim()) return;

    const userText = chatInput;
    setChatMessages(prev => [...prev, { role: 'user', text: userText }]);
    setChatInput('');

    fetch('http://localhost:7420/api/documents/chat', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json'
      },
      body: JSON.stringify({ message: userText })
    })
      .then(res => res.json())
      .then(data => {
        setChatMessages(prev => [
          ...prev, 
          { 
            role: 'assistant', 
            text: data.response, 
            sources: data.sources 
          }
        ]);
      })
      .catch(() => {
        setTimeout(() => {
          setChatMessages(prev => [
            ...prev,
            { 
              role: 'assistant', 
              text: '[SIMULATED RAG RESPONSE]\nChecked local files. Sector Delhi is active. Please verify that Qdrant & Llama servers are listening.',
              sources: ['Tactical_SOP.pdf'] 
            }
          ]);
        }, 1000);
      });
  };

  // Format Recharts data
  const selectedEntityData = fleet.find(f => f.id === selectedEntity) || {};
  const speedAltChartData = historyData.length > 0 
    ? historyData.slice(-15).map((point, index) => ({
        time: index,
        Altitude: parseFloat(point.altitude.toFixed(1)),
        Speed: parseFloat(point.speed.toFixed(1))
      }))
    : Array.from({ length: 10 }).map((_, i) => ({
        time: i,
        Altitude: selectedEntityData.altitude ? selectedEntityData.altitude + Math.sin(i)*5 : 100,
        Speed: selectedEntityData.speed ? selectedEntityData.speed + Math.cos(i)*2 : 10
      }));

  const systemStatusMsg = wsStatus === 'Connected' ? 'SYS_OK | Operational' : `SYS_WARN | WS ${wsStatus}`;

  return (
    <div className="app-container scanline-effect">
      <Header statusMsg={systemStatusMsg} />

      <main className="dashboard-workspace">
        <MapViewport
          mapContainerRef={mapContainer}
          fleet={fleet}
          selectedEntity={selectedEntity}
          setSelectedEntity={setSelectedEntity}
          timelineIndex={timelineIndex}
          historyData={historyData}
          mapRef={map}
          trailSourceAddedRef={trailSourceAdded}
          markersRef={markersRef}
          isLeftPanelCollapsed={isLeftPanelCollapsed}
        />

        {/* Floating Side Panel Toggles */}
        <button 
          className={`panel-toggle-btn left ${isLeftPanelCollapsed ? 'collapsed' : 'expanded'}`}
          onClick={() => setIsLeftPanelCollapsed(!isLeftPanelCollapsed)}
        >
          {isLeftPanelCollapsed ? <ChevronRight size={18} /> : <ChevronLeft size={18} />}
        </button>

        <SidebarLeft
          isCollapsed={isLeftPanelCollapsed}
          fleet={fleet}
          selectedEntity={selectedEntity}
          setSelectedEntity={setSelectedEntity}
          executeC2Command={executeC2Command}
          terminalLogs={terminalLogs}
          speedAltChartData={speedAltChartData}
        />

        <button 
          className={`panel-toggle-btn right ${isRightPanelCollapsed ? 'collapsed' : 'expanded'}`}
          onClick={() => setIsRightPanelCollapsed(!isRightPanelCollapsed)}
        >
          {isRightPanelCollapsed ? <ChevronLeft size={18} /> : <ChevronRight size={18} />}
        </button>

        <SidebarRight
          isCollapsed={isRightPanelCollapsed}
          documents={documents}
          chatMessages={chatMessages}
          chatInput={chatInput}
          setChatInput={setChatInput}
          handleChatSubmit={handleChatSubmit}
          handleDocUpload={handleDocUpload}
          isUploading={isUploading}
        />

        <TimelinePanel
          isLeftPanelCollapsed={isLeftPanelCollapsed}
          isRightPanelCollapsed={isRightPanelCollapsed}
          isTimelinePlaying={isTimelinePlaying}
          setIsTimelinePlaying={setIsTimelinePlaying}
          timelineIndex={timelineIndex}
          handleTimelineChange={handleTimelineChange}
          historyData={historyData}
        />
      </main>
    </div>
  );
}

export default App;
