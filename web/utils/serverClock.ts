import { useSyncExternalStore } from 'react';
import { fetchData } from './apis';

const MAX_AGE = 60 * 1000;

// How many milliseconds the server's clock is ahead of this one, which the chat
// learns from the same address.
let clockSkew = 0;
let measuredAt = 0;
const listeners = new Set<() => void>();

const measure = async () => {
  if (Math.abs(Date.now() - measuredAt) < MAX_AGE) return;
  measuredAt = Date.now();
  try {
    const { serverTime } = await fetchData('/api/status', { auth: false });
    clockSkew = new Date(serverTime).getTime() - Date.now() || 0;
    listeners.forEach(listener => listener());
  } catch (error) {
    measuredAt = 0;
    // eslint-disable-next-line no-console
    console.error('cannot read the time of the server', error);
  }
};

const subscribe = (listener: () => void) => {
  listeners.add(listener);
  measure();
  return () => {
    listeners.delete(listener);
  };
};

const ignore = () => () => {};

// For the admin, where the store of the chat isn't running. Only asks the server
// when somebody needs to know.
export const useClockSkew = (isNeeded: boolean) =>
  useSyncExternalStore(
    isNeeded ? subscribe : ignore,
    () => clockSkew,
    () => 0,
  );
