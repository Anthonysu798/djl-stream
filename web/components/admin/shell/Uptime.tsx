import { FC, useEffect, useState } from 'react';
import { differenceInSeconds } from 'date-fns';
import { parseSecondsToDurationString } from '../../../utils/format';

export type UptimeProps = { since: string | Date; className?: string };

const read = (since: UptimeProps['since']) =>
  parseSecondsToDurationString(Math.max(0, differenceInSeconds(new Date(), new Date(since))));

// Time on air, ticking. Kept apart so one second passing redraws only this.
export const Uptime: FC<UptimeProps> = ({ since, className }) => {
  const [text, setText] = useState(() => read(since));

  useEffect(() => {
    setText(read(since));
    const interval = setInterval(() => setText(read(since)), 1000);
    return () => clearInterval(interval);
  }, [since]);

  return (
    <span className={className} role="timer" aria-live="off" suppressHydrationWarning>
      {text}
    </span>
  );
};
