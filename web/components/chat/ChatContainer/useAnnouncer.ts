import { useCallback, useEffect, useRef, useState } from 'react';

// Between two announcements. A screen reader reads everything it is given, and a
// chat never stops.
export const ANNOUNCEMENT_PAUSE = 5000;

const MOST_WAITING = 3;

export type Announcer = {
  // The number tells the same words apart when they are said again.
  spoken: { id: number; text: string };
  // Something about the reader themselves. All of it is said, one by one.
  announce: (text: string) => void;
  // Something that somebody said to the reader. Only the latest waits.
  announceMention: (text: string) => void;
};

// Hands what a screen reader should say to one live region: at once when nothing
// was said lately, and after a pause otherwise.
export const useAnnouncer = (): Announcer => {
  const [spoken, setSpoken] = useState({ id: 0, text: '' });
  const waiting = useRef<{ own: string[]; mention: string }>({ own: [], mention: '' });
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);

  const next = useCallback(() => {
    const { own } = waiting.current;
    let text = own.shift();
    if (!text) {
      text = waiting.current.mention;
      waiting.current.mention = '';
    }
    timer.current = text ? setTimeout(next, ANNOUNCEMENT_PAUSE) : undefined;
    // Nobody should find the last one while they read the page.
    setSpoken(({ id }) => ({ id: text ? id + 1 : id, text }));
  }, []);

  const speak = useCallback(() => {
    if (!timer.current) next();
  }, [next]);

  const announce = useCallback(
    (text: string) => {
      const { own } = waiting.current;
      if (!text || own.includes(text)) return;
      waiting.current.own = [...own, text].slice(-MOST_WAITING);
      speak();
    },
    [speak],
  );

  const announceMention = useCallback(
    (text: string) => {
      waiting.current.mention = text;
      speak();
    },
    [speak],
  );

  useEffect(
    () => () => {
      clearTimeout(timer.current);
      timer.current = undefined;
    },
    [],
  );

  return { spoken, announce, announceMention };
};
