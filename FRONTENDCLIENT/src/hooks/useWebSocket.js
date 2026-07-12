import { useEffect, useRef, useState } from 'react';

export function useWebSocket(url, onMessageCallback) {
  const [status, setStatus] = useState('Disconnected');
  const ws = useRef(null);

  useEffect(() => {
    const socket = new WebSocket(url);
    ws.current = socket;

    socket.onopen = () => {
      setStatus('Connected');
    };

    socket.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);
        if (onMessageCallback) {
          onMessageCallback(data);
        }
      } catch (err) {
        console.error('WebSocket message parse error:', err);
      }
    };

    socket.onerror = () => {
      setStatus('Degraded');
    };

    socket.onclose = () => {
      setStatus('Disconnected');
    };

    return () => {
      socket.close();
    };
  }, [url]);

  return { status };
}
