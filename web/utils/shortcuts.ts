import { useSyncExternalStore } from 'react';
import { getLocalStorage, setLocalStorage } from './localStorage';

const KEY = 'djl-shortcuts';
const listeners = new Set<() => void>();

// Whether single keys do something, like "c" for the chat and "/" for the search.
// Whoever speaks to their computer, or often hits a wrong key, can turn them off.
export const shortcutsOn = () => getLocalStorage(KEY) !== 'off';

export const setShortcutsOn = (isOn: boolean) => {
  setLocalStorage(KEY, isOn ? '' : 'off');
  listeners.forEach(listener => listener());
};

const subscribe = (listener: () => void) => {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
};

export const useShortcutsOn = () => useSyncExternalStore(subscribe, shortcutsOn, () => true);
