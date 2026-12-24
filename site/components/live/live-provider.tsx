'use client';

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from 'react';

// The visitor can go live on this page. Their camera is shown to themselves
// and nobody else: nothing is recorded and nothing leaves the browser.
export type LiveStatus = 'offline' | 'asking' | 'live' | 'ended';
export type LiveSource = 'camera' | 'sample';

type Live = {
  status: LiveStatus;
  source: LiveSource | null;
  // Set while the camera is on. Null when there is none, or it was refused.
  stream: MediaStream | null;
  startedAt: number | null;
  goLive: () => Promise<void>;
  end: () => void;
};

const LiveContext = createContext<Live | null>(null);

export const useLive = () => {
  const live = useContext(LiveContext);
  if (!live) throw new Error('useLive needs a LiveProvider above it');
  return live;
};

export const LiveProvider = ({ children }: { children: ReactNode }) => {
  const [status, setStatus] = useState<LiveStatus>('offline');
  const [source, setSource] = useState<LiveSource | null>(null);
  const [stream, setStream] = useState<MediaStream | null>(null);
  const [startedAt, setStartedAt] = useState<number | null>(null);
  const current = useRef<MediaStream | null>(null);
  // Goes up with every start and end, so an answer to an old question is ignored.
  const turn = useRef(0);

  const release = useCallback(() => {
    current.current?.getTracks().forEach(track => track.stop());
    current.current = null;
    setStream(null);
  }, []);

  const end = useCallback(() => {
    turn.current += 1;
    release();
    setSource(null);
    setStartedAt(null);
    setStatus('ended');
  }, [release]);

  const goLive = useCallback(async () => {
    turn.current += 1;
    const mine = turn.current;
    release();
    let camera: MediaStream | null = null;
    if (navigator.mediaDevices?.getUserMedia) {
      setStatus('asking');
      camera = await navigator.mediaDevices
        .getUserMedia({
          video: { facingMode: 'user', width: { ideal: 1280 }, height: { ideal: 720 } },
          audio: false,
        })
        .catch(() => null);
      if (mine !== turn.current) {
        camera?.getTracks().forEach(track => track.stop());
        return;
      }
      // The answer can come while the visitor is in another tab.
      if (document.visibilityState === 'hidden') {
        camera?.getTracks().forEach(track => track.stop());
        setStatus('offline');
        return;
      }
    }
    // Unplugged, or permission taken back in the browser's own controls.
    camera?.getVideoTracks()[0]?.addEventListener('ended', () => mine === turn.current && end());
    current.current = camera;
    setStream(camera);
    setSource(camera ? 'camera' : 'sample');
    setStartedAt(Date.now());
    setStatus('live');
  }, [end, release]);

  // A camera should not stay on behind another tab, or after leaving the page.
  useEffect(() => {
    const onHide = () => {
      if (document.visibilityState === 'hidden' && current.current) end();
    };
    document.addEventListener('visibilitychange', onHide);
    return () => {
      document.removeEventListener('visibilitychange', onHide);
      turn.current += 1;
      current.current?.getTracks().forEach(track => track.stop());
    };
  }, [end]);

  const value = useMemo(
    () => ({ status, source, stream, startedAt, goLive, end }),
    [status, source, stream, startedAt, goLive, end],
  );
  return <LiveContext.Provider value={value}>{children}</LiveContext.Provider>;
};
