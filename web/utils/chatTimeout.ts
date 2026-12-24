import { useEffect, useState } from 'react';
import { Localization } from '../types/localization';

const { oneMinute, tenMinutes, oneHour } = Localization.Frontend.Moderation;

// The lengths a timeout can have. The server accepts no others, except 0, which
// ends one.
export const TIMEOUTS = [
  { minutes: 1, label: oneMinute },
  { minutes: 10, label: tenMinutes },
  { minutes: 60, label: oneHour },
];

const SECOND = 1000;

// "9:41"
export const formatTimeLeft = (milliseconds: number) => {
  const seconds = Math.ceil(milliseconds / SECOND);
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`;
};

// When a timeout ends on this device's clock, or null when there is none.
// `clockSkew` is how many milliseconds the server's clock is ahead.
export const timeoutEnd = (until?: string | null, clockSkew = 0) => {
  const end = until ? new Date(until).getTime() - clockSkew : 0;
  return end > Date.now() ? end : null;
};

// Calls back with the milliseconds that are left until a moment: now, every
// second and when it is over. Goes by the clock, since timers stand still while
// a computer sleeps. Returns a function that stops it.
export const watchTimeLeft = (endsAt: number, onChange: (left: number) => void) => {
  let timer: ReturnType<typeof setTimeout>;
  const tick = () => {
    clearTimeout(timer);
    const left = Math.max(0, endsAt - Date.now());
    if (left > 0) timer = setTimeout(tick, left % SECOND || SECOND);
    onChange(left);
  };
  document.addEventListener('visibilitychange', tick);
  tick();
  return () => {
    clearTimeout(timer);
    document.removeEventListener('visibilitychange', tick);
  };
};

// The milliseconds until a moment, counting down every second. 0 once it is
// over, or without one.
export const useTimeLeft = (endsAt?: number | null) => {
  const [now, setNow] = useState(() => Date.now());

  useEffect(() => (endsAt ? watchTimeLeft(endsAt, () => setNow(Date.now())) : undefined), [endsAt]);

  return endsAt ? Math.max(0, endsAt - now) : 0;
};
