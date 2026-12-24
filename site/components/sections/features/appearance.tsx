'use client';

import { useId, useState } from 'react';
import { Button } from '@/components/ui/button';
import { CopyButton } from '@/components/ui/copy-button';
import { cn } from '@/lib/cn';
import { Picture } from '../control-room/picture';
import { Wrapped } from '../developers/code';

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

const chat = [
  ['Marlow', 'text-user-5', 'evening all'],
  ['ines k', 'text-user-2', 'made it in time for side B'],
  ['tapehead', 'text-user-3', 'the low end on this is lovely'],
  ['Marlow', 'text-user-5', 'turning the lights off for this one'],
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
    <fieldset data-idle>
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
                'pointer-events-none size-7 rounded-full forced-color-adjust-none transition-[box-shadow,transform] duration-180 ease-enter',
                color === value
                  ? 'shadow-[0_0_0_3px_var(--color-bg),0_0_0_4.5px_var(--color-text)] forced-colors:outline-3 forced-colors:outline-offset-3 forced-colors:outline-[Highlight]'
                  : 'shadow-[inset_0_0_0_1px_var(--color-line-strong)] peer-hover:scale-110 forced-colors:outline-1 forced-colors:outline-[ButtonText]',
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
    <div className="grid grid-cols-[minmax(0,1fr)] gap-x-14 gap-y-8 lg:grid-cols-[17rem_minmax(0,1fr)]">
      <div className="flex flex-col gap-6">
        <Swatches label="Page background" colors={grounds} value={ground} onChange={setGround} />
        <Swatches label="Action" colors={actions} value={action} onChange={setAction} />
        <div data-idle>
          <div className="flex justify-between text-[0.9375rem]">
            <label htmlFor={slider} className="font-medium">
              Corner radius
            </label>
            <span aria-hidden="true" className="text-text-2 tabular-nums">
              {corners} px
            </span>
          </div>
          <input
            id={slider}
            type="range"
            min={0}
            max={20}
            value={corners}
            aria-valuetext={`${corners} px`}
            onChange={event => setCorners(Number(event.target.value))}
            className="mt-1 h-11 w-full cursor-pointer rounded-chip accent-text md:h-8"
          />
        </div>
        <div className="border-t pt-4">
          <div className="-mr-2 flex items-center justify-between">
            <p className="text-[0.9375rem] font-medium">The same as custom CSS</p>
            <CopyButton text={css} label="Copy the CSS" />
          </div>
          <pre className="font-mono text-[0.75rem] leading-relaxed whitespace-pre-wrap text-text-2">
            <code>
              <Wrapped code={css} />
            </code>
          </pre>
        </div>
        <Button
          data-script
          variant="quiet"
          onClick={() => {
            setAction(actions[0]);
            setGround(grounds[0]);
            setCorners(12);
          }}
          // Not disabled for real: that would drop the focus of whoever pressed it.
          aria-disabled={!changed}
          className="aria-disabled:cursor-default aria-disabled:opacity-50 aria-disabled:hover:bg-transparent aria-disabled:hover:text-text-2 -ml-4 self-start px-4 lg:mt-auto"
        >
          Reset to defaults
        </Button>
      </div>

      {/* A viewer page in miniature. */}
      <div
        aria-hidden="true"
        style={{ background: ground.value, color: ground.on }}
        className="overflow-hidden rounded-panel forced-color-adjust-none shadow-[inset_0_0_0_1px_var(--color-line-strong),var(--shadow-panel)] transition-colors duration-280 max-lg:order-first"
      >
        <div className="flex items-center gap-3 px-5 py-3.5 md:px-6">
          <span
            style={{ background: action.value }}
            className="size-6 rounded-full transition-colors duration-280"
          />
          <span className="font-semibold">Lamplight Radio</span>
        </div>
        <div className="grid px-3 pb-3 md:grid-cols-[minmax(0,1fr)_15rem] md:gap-x-3">
          <div>
            <div
              style={{ borderRadius: corners }}
              className="relative aspect-video overflow-hidden"
            >
              <Picture playing={false} />
            </div>
            <div className="flex items-center justify-between gap-4 px-2 py-4">
              <p className="text-lg leading-snug font-semibold tracking-[-0.015em] md:text-xl">
                Side B: two hours of dub and tape loops
              </p>
              <span
                style={{ background: action.value, color: action.on, borderRadius: corners }}
                className="shrink-0 px-5 py-2.5 text-[0.9375rem] font-medium transition-[background-color,color] duration-280"
              >
                Follow
              </span>
            </div>
            <div style={{ borderRadius: corners }} className="bg-white/6 p-4 text-[0.9375rem]">
              <p className="font-medium">About the show</p>
              <p className="mt-0.5 opacity-80">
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
          <div
            style={{ borderRadius: corners }}
            className="flex flex-col justify-end gap-3.5 bg-white/6 p-4 text-[0.9375rem] leading-snug max-md:hidden"
          >
            {chat.map(([name, color, text]) => (
              <p key={text}>
                <span className={cn('block text-sm font-semibold', color)}>{name}</span>
                {text}
              </p>
            ))}
            <span
              style={{ borderRadius: corners }}
              className="mt-1 bg-white/8 px-3.5 py-2.5 opacity-70"
            >
              Send a message
            </span>
          </div>
        </div>
      </div>
    </div>
  );
};
