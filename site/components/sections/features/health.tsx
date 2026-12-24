'use client';

import { Alert02Icon, CheckmarkCircle02Icon } from '@hugeicons/core-free-icons';
import { useState } from 'react';
import { Icon } from '@/components/ui/icon';
import { cn } from '@/lib/cn';
import { Segments } from './controls';

const W = 400;
const H = 96;
const TOP = 9000;
const y = (kbps: number) => H - (Math.min(kbps, TOP) / TOP) * H;
const path = (values: number[]) =>
  values
    .map(
      (v, i) => `${i ? 'L' : 'M'}${((i / (values.length - 1)) * W).toFixed(1)} ${y(v).toFixed(1)}`,
    )
    .join('');

const typical = [7100, 7300, 6900, 7400, 7600, 7200, 7500, 7300, 7700, 7400, 7600, 7500];
const slowest = {
  fine: [3900, 4100, 3700, 4000, 4300, 3800, 4100, 4200, 3900, 4200, 4000, 4100],
  slow: [3900, 4100, 3700, 3300, 2700, 2100, 1500, 1100, 900, 820, 860, 900],
};

type View = keyof typeof slowest;

const words: Record<View, { title: string; text: string }> = {
  fine: {
    title: 'Everything looks good',
    text: '100% of players are playing without errors.',
  },
  slow: {
    title: 'A viewer cannot keep up',
    text: 'One viewer is receiving 900 kbps, less than your lowest quality of 1200 kbps. If this happens often, add a lower quality.',
  },
};

export const Health = () => {
  const [view, setView] = useState<View>('slow');
  return (
    <div className="flex flex-1 flex-col">
      <Segments
        label="Show an example"
        value={view}
        options={[
          { value: 'slow', label: 'One slow viewer' },
          { value: 'fine', label: 'A good night' },
        ]}
        onChange={setView}
      />
      <div className="mt-5 grid" aria-live="polite">
        {(['fine', 'slow'] as const).map(key => (
          <div
            key={key}
            className={cn(
              'transition-opacity duration-200 [grid-area:1/1]',
              key === view ? 'opacity-100' : 'invisible opacity-0',
            )}
          >
            <p className="flex items-center gap-2 font-medium">
              <Icon
                icon={key === 'fine' ? CheckmarkCircle02Icon : Alert02Icon}
                className={key === 'fine' ? 'text-ok' : 'text-warning'}
              />
              {words[key].title}
            </p>
            <p className="mt-1 text-[0.875rem] text-text-2">{words[key].text}</p>
          </div>
        ))}
      </div>
      <div className="flex flex-1 flex-col pt-5">
        <p className="mb-3 text-[0.8125rem] font-medium">Connection speed of your viewers</p>
        <div
          role="img"
          aria-label={
            view === 'fine'
              ? 'Chart of viewer connection speed: the slowest viewer stays near 4000 kbps, above the 1200 kbps your lowest quality needs.'
              : 'Chart of viewer connection speed: the slowest viewer falls from 4000 to 900 kbps, below the 1200 kbps your lowest quality needs.'
          }
          className="relative mb-3 min-h-28 flex-1"
        >
          <svg
            viewBox={`0 0 ${W} ${H}`}
            preserveAspectRatio="none"
            className="absolute inset-0 size-full"
          >
            {[0, 0.5].map(at => (
              <line
                key={at}
                x2={W}
                y1={H * at + 0.5}
                y2={H * at + 0.5}
                className="stroke-line"
                vectorEffect="non-scaling-stroke"
              />
            ))}
            <line
              x2={W}
              y1={y(1200)}
              y2={y(1200)}
              className="stroke-text-3"
              strokeDasharray="3 4"
              vectorEffect="non-scaling-stroke"
            />
            <path
              d={path(typical)}
              className="fill-none stroke-text-3"
              strokeWidth="1.5"
              vectorEffect="non-scaling-stroke"
            />
            {(['fine', 'slow'] as const).map(key => (
              <path
                key={key}
                d={path(slowest[key])}
                className={cn(
                  'fill-none transition-opacity duration-280',
                  key === 'fine' ? 'stroke-text' : 'stroke-warning',
                  key === view ? 'opacity-100' : 'opacity-0',
                )}
                strokeWidth="2"
                strokeLinejoin="round"
                vectorEffect="non-scaling-stroke"
              />
            ))}
          </svg>
          <span
            style={{ top: `${(y(1200) / H) * 100}%` }}
            className="absolute left-0 pt-1 text-[0.75rem] leading-none text-text-2"
          >
            1200 kbps, your lowest quality
          </span>
        </div>
        <ul className="mt-3 flex flex-wrap gap-x-5 gap-y-1 text-[0.8125rem] text-text-2">
          <li className="flex items-center gap-2">
            <span className="h-0.5 w-4 bg-text-3 forced-color-adjust-none" />
            Typical
          </li>
          <li className="flex items-center gap-2">
            <span
              className={cn(
                'h-0.5 w-4 forced-color-adjust-none transition-colors duration-280',
                view === 'fine' ? 'bg-text' : 'bg-warning',
              )}
            />
            Slowest
          </li>
        </ul>
      </div>
    </div>
  );
};
