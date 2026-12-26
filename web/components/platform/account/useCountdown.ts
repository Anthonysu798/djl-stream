import { useEffect, useState } from 'react';

const secondsUntil = (moment: number) => Math.max(0, Math.ceil((moment - Date.now()) / 1000));

// Counts down the seconds until something can be done again.
export const useCountdown = (endsAt: number) => {
  const [left, setLeft] = useState(() => secondsUntil(endsAt));

  useEffect(() => {
    // From the clock: a hidden page does not get every tick.
    const update = () => setLeft(secondsUntil(endsAt));
    update();
    const timer = setInterval(update, 1000);
    return () => clearInterval(timer);
  }, [endsAt]);

  return { left, text: `${Math.floor(left / 60)}:${String(left % 60).padStart(2, '0')}` };
};
