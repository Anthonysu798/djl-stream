import { useEffect, useRef, useState } from 'react';
import { useAtomValue } from 'jotai';
import { websocketServiceAtom } from '../../stores/ClientConfigStore';

// `stalled` is a first connection that is taking too long to pass over in silence.
export type ChatConnection = 'connecting' | 'stalled' | 'connected' | 'reconnecting';

const CHECK_INTERVAL = 1000;
const STALLED_AFTER = 5;

// The websocket service keeps its state to itself and has a single listener
// slot that the store owns, so this looks at the socket once a second.
export function useChatConnection(): ChatConnection {
  const service = useAtomValue(websocketServiceAtom);
  const hasConnected = useRef(false);
  const [connection, setConnection] = useState<ChatConnection>('connecting');

  useEffect(() => {
    let attempts = 0;
    const check = () => {
      attempts += 1;
      if (service?.isConnected()) {
        hasConnected.current = true;
        setConnection('connected');
      } else {
        const waiting = attempts > STALLED_AFTER ? 'stalled' : 'connecting';
        setConnection(hasConnected.current ? 'reconnecting' : waiting);
      }
    };
    check();
    const timer = setInterval(check, CHECK_INTERVAL);
    return () => clearInterval(timer);
  }, [service]);

  return connection;
}
