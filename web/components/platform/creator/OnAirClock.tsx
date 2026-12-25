import { FC, useEffect, useState } from 'react';

const read = (since: string) => {
  const seconds = Math.max(0, Math.floor((Date.now() - new Date(since).getTime()) / 1000));
  const two = (value: number) => String(value).padStart(2, '0');
  return `${Math.floor(seconds / 3600)}:${two(Math.floor(seconds / 60) % 60)}:${two(seconds % 60)}`;
};

// Time on the air, ticking. On its own, so that a second redraws only this.
export const OnAirClock: FC<{ since: string }> = ({ since }) => {
  const [text, setText] = useState(() => read(since));

  useEffect(() => {
    setText(read(since));
    const timer = setInterval(() => setText(read(since)), 1000);
    return () => clearInterval(timer);
  }, [since]);

  return (
    <span role="timer" aria-live="off" dir="ltr">
      {text}
    </span>
  );
};
