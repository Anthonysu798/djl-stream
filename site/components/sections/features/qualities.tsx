'use client';

import { useState } from 'react';
import { Switch } from './controls';

const offered = [
  { id: '1080', label: '1080p', hint: '5000 kbps, 30 fps' },
  { id: '720', label: '720p', hint: '2500 kbps, 30 fps' },
  { id: '480', label: '480p', hint: '1200 kbps, 30 fps' },
];

const count = ['no', 'one', 'two', 'three'];

export const Qualities = () => {
  const [on, setOn] = useState(['720', '480']);
  return (
    <div className="flex flex-1 flex-col">
      <div className="max-md:divide-y max-md:border-y md:grid md:grid-cols-3 md:divide-x">
        {offered.map(({ id, label, hint }) => {
          const only = on.length === 1 && on[0] === id;
          return (
            <div key={id} className="py-1.5 md:px-6 md:first:pl-0 md:last:pr-0">
              <Switch
                label={label}
                hint={only ? `${hint}. Stays on` : hint}
                checked={on.includes(id)}
                disabled={only}
                onChange={checked =>
                  setOn(now => (checked ? [...now, id] : now.filter(item => item !== id)))
                }
              />
            </div>
          );
        })}
      </div>
      <p className="mt-4 text-[0.875rem] text-text-2" aria-live="polite">
        {on.length === 1
          ? 'One version to encode. A good place to start.'
          : `The server makes ${count[on.length]} versions at once. Players pick the one that fits the connection.`}
      </p>
    </div>
  );
};
