'use client';

import { useId, useState } from 'react';
import { Button } from '@/components/ui/button';
import { CopyButton } from '@/components/ui/copy-button';
import { cn } from '@/lib/cn';

type Color = { name: string; value: string; on: string };

const actions: Color[] = [
  { name: 'Paper', value: '#f2f0e9', on: '#100f0d' },
  { name: 'Moss', value: '#8fc77f', on: '#0f160c' },
  { name: 'Sky', value: '#7cbaff', on: '#08131f' },
  { name: 'Lilac', value: '#b9a6ff', on: '#120c22' },
  { name: 'Rose', value: '#ff9bb0', on: '#22090f' },
];

const grounds: Color[] = [
  { name: 'Warm black', value: '#100f0d', on: '#f2f0e9' },
  { name: 'Pine', value: '#0e1a16', on: '#f2f0e9' },
  { name: 'Midnight', value: '#0f1424', on: '#f2f0e9' },
  { name: 'Plum', value: '#1d1020', on: '#f2f0e9' },
];

const Swatches = ({
  label,
  colors,
  value,
  onChange,
}: {
  label: string;
  colors: Color[];
  value: Color;
  onChange: (color: Color) => void;
}) => {
  const id = useId();
  return (
    <fieldset>
      <legend className="text-[0.9375rem] font-medium">
        {label}
        <span className="ml-2 font-normal text-text-2">{value.name}</span>
      </legend>
      <div className="mt-1 -ml-1.5 flex flex-wrap">
        {colors.map(color => (
          <label
            key={color.value}
            className="relative grid size-11 cursor-pointer place-items-center"
          >
            <input
              type="radio"
              name={id}
              aria-label={color.name}
              checked={color === value}
              onChange={() => onChange(color)}
              className="peer absolute inset-0 cursor-pointer appearance-none rounded-full -outline-offset-1"
            />
            <span
              style={{ background: color.value }}
              className={cn(
                'pointer-events-none size-7 rounded-full transition-[box-shadow,transform] duration-180 ease-enter',
                color === value
                  ? 'shadow-[0_0_0_3px_var(--color-surface),0_0_0_4.5px_var(--color-text)]'
                  : 'shadow-[inset_0_0_0_1px_var(--color-line-strong)] peer-hover:scale-110',
              )}
            />
          </label>
        ))}
      </div>
    </fieldset>
  );
};

export const Appearance = () => {
  const [action, setAction] = useState(actions[0]);
  const [ground, setGround] = useState(grounds[0]);
  const [corners, setCorners] = useState(12);
  const slider = useId();
  const changed = action !== actions[0] || ground !== grounds[0] || corners !== 12;

  const css = `:root {
  --theme-color-background-main: ${ground.value};
  --theme-color-action: ${action.value};
  --theme-rounded-corners: ${corners}px;
}`;

  return (
    <div className="grid flex-1 grid-cols-[minmax(0,1fr)] gap-x-10 gap-y-7 md:grid-cols-[13.5rem_minmax(0,1fr)]">
      <div className="flex flex-col gap-5">
        <Swatches label="Page background" colors={grounds} value={ground} onChange={setGround} />
        <Swatches label="Action" colors={actions} value={action} onChange={setAction} />
        <div>
          <label htmlFor={slider} className="flex justify-between text-[0.9375rem] font-medium">
            Corner radius
            <span className="font-normal text-text-2 tabular-nums">{corners} px</span>
          </label>
          <input
            id={slider}
            type="range"
            min={0}
            max={20}
            value={corners}
            onChange={event => setCorners(Number(event.target.value))}
            className="mt-1 h-11 w-full cursor-pointer rounded-chip accent-text md:h-8"
          />
        </div>
        <Button
          variant="quiet"
          onClick={() => {
            setAction(actions[0]);
            setGround(grounds[0]);
            setCorners(12);
          }}
          disabled={!changed}
          className="-ml-4 self-start px-4"
        >
          Reset to defaults
        </Button>
      </div>
      <div className="flex min-w-0 flex-col gap-4">
        <div
          aria-hidden="true"
          style={{ background: ground.value, color: ground.on }}
          className="grid flex-1 content-between gap-6 rounded-control p-5 shadow-[inset_0_0_0_1px_var(--color-line)] transition-colors duration-280 md:p-6"
        >
          <div className="flex items-center justify-between gap-4">
            <span className="font-semibold">Lamplight Radio</span>
            <span
              style={{ background: action.value, color: action.on, borderRadius: corners }}
              className="px-4 py-2 text-[0.875rem] font-medium transition-[background-color,color] duration-280"
            >
              Follow
            </span>
          </div>
          <div
            style={{ borderRadius: corners }}
            className="bg-white/6 p-4 text-[0.875rem] leading-relaxed"
          >
            <p className="font-medium">About the show</p>
            <p className="opacity-75">
              Two crates and no plan. The record list is{' '}
              <span
                style={{ color: action.value }}
                className="underline underline-offset-3 transition-colors duration-280"
              >
                on this page
              </span>{' '}
              after each show.
            </p>
          </div>
        </div>
        <div className="flex items-start rounded-control bg-bg">
          <pre
            role="region"
            aria-label="The same choices as custom CSS"
            tabIndex={0}
            className="min-w-0 flex-1 overflow-x-auto p-4 pr-2 font-mono text-[0.8125rem] leading-relaxed text-text-2 -outline-offset-2 [scrollbar-width:thin]"
          >
            <code>{css}</code>
          </pre>
          <CopyButton text={css} label="Copy the CSS" className="m-1.5" />
        </div>
      </div>
    </div>
  );
};
