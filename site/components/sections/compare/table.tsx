'use client';

import { useState } from 'react';
import { cn } from '@/lib/cn';
import { Segments } from '../features/controls';
import { approaches, groups, type Approach } from './rows';

const columns = Object.keys(approaches) as Approach[];
const line = 'max-md:grid max-md:grid-cols-2 max-md:gap-x-6';

// A phone has room for two columns: your own server and one to hold beside it.
export const Table = () => {
  const [other, setOther] = useState<Exclude<Approach, 'own'>>('hosted');
  const shown = (column: Approach) =>
    column === 'own' || column === other ? undefined : 'max-md:hidden';

  return (
    <div>
      <Segments
        label="Compare your own server with"
        value={other}
        options={[
          { value: 'hosted', label: approaches.hosted.name },
          { value: 'parts', label: approaches.parts.name },
        ]}
        onChange={setOther}
        className="mb-6 md:hidden"
      />
      {/* The roles keep it a table for screen readers when a phone lays the rows
          out as a grid, with the name of the row on a line of its own. */}
      <table
        role="table"
        className="w-full text-left max-md:block md:table-fixed md:border-collapse"
      >
        <caption className="sr-only">
          Your own DJL Stream server, a hosted platform and a server built from parts
        </caption>
        <thead role="rowgroup" className="max-md:block">
          <tr role="row" className={cn(line, 'align-bottom max-md:items-end')}>
            <td role="cell" className="w-[19%] max-md:hidden" />
            {columns.map(column => (
              <th
                key={column}
                role="columnheader"
                scope="col"
                className={cn(
                  'text-[1.0625rem] leading-snug font-semibold max-md:pb-4 md:p-6 md:pt-6 md:text-xl md:tracking-[-0.015em]',
                  column === 'own' && 'md:rounded-t-panel md:bg-surface',
                  shown(column),
                )}
              >
                {approaches[column].name}
                <span className="mt-1 block text-[0.8125rem] font-normal tracking-normal text-text-2 md:text-[0.9375rem]">
                  {approaches[column].note}
                </span>
              </th>
            ))}
          </tr>
        </thead>
        {groups.map(({ title, rows }, g) => (
          <tbody key={title} role="rowgroup" className="max-md:block">
            <tr role="row" className="max-md:block">
              <th
                role="rowheader"
                scope="rowgroup"
                className="border-t border-line-strong pt-8 pb-3 font-medium max-md:block max-md:text-xl max-md:tracking-[-0.015em] md:text-[0.9375rem] md:text-text-2"
              >
                {title}
              </th>
              {columns.map(column => (
                <td
                  key={column}
                  role="cell"
                  className={cn(
                    'border-t border-line-strong max-md:hidden',
                    column === 'own' && 'bg-surface',
                  )}
                />
              ))}
            </tr>
            {rows.map((row, r) => (
              <tr
                key={row.name}
                role="row"
                className={cn(line, 'align-top max-md:gap-y-2 max-md:border-t max-md:py-4')}
              >
                <th
                  role="rowheader"
                  scope="row"
                  className="font-medium max-md:col-span-2 max-md:text-[0.875rem] max-md:font-normal max-md:text-text-2 md:border-t md:py-5 md:pr-4"
                >
                  {row.name}
                </th>
                {columns.map(column => (
                  <td
                    key={column}
                    role="cell"
                    className={cn(
                      'md:border-t md:px-6 md:py-5',
                      column === 'own' && 'md:bg-surface',
                      column === 'own' &&
                        g === groups.length - 1 &&
                        r === rows.length - 1 &&
                        'md:rounded-b-panel',
                      shown(column),
                    )}
                  >
                    <span className="block font-medium">{row[column].short}</span>
                    <span className="mt-0.5 block text-[0.875rem] leading-snug text-text-2 md:text-[0.9375rem]">
                      {row[column].more}
                    </span>
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        ))}
      </table>
    </div>
  );
};
