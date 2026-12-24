'use client';

import { useId, useState } from 'react';

type SliderProps = {
  label: string;
  shown: string;
  value: number;
  min: number;
  max: number;
  step: number;
  onChange: (value: number) => void;
};

const Slider = ({ label, shown, onChange, ...range }: SliderProps) => {
  const id = useId();
  return (
    <div data-idle>
      <div className="flex justify-between gap-4 text-[0.9375rem]">
        <label htmlFor={id} className="font-medium">
          {label}
        </label>
        <span aria-hidden="true" className="text-text-2 tabular-nums">
          {shown}
        </span>
      </div>
      <input
        id={id}
        type="range"
        {...range}
        aria-valuetext={shown}
        onChange={event => onChange(Number(event.target.value))}
        className="mt-1 h-11 w-full cursor-pointer rounded-chip accent-text md:h-8"
      />
    </div>
  );
};

// Nothing is encoded again, so the size is what arrives times how long it takes.
const gigabytes = (kbps: number, hours: number) => (kbps * 3600 * hours) / 8_000_000;

export const Recordings = () => {
  const [kbps, setKbps] = useState(6000);
  const [hours, setHours] = useState(2);
  return (
    <div className="flex flex-1 flex-col justify-between gap-6">
      <div className="border-y py-4" role="status" aria-atomic="true">
        <p className="text-[0.875rem] text-text-2">Space for this show</p>
        <p className="mt-0.5 text-[2.5rem] leading-tight font-semibold tracking-[-0.03em] tabular-nums">
          {gigabytes(kbps, hours).toFixed(1)} GB
        </p>
      </div>
      <div className="grid gap-4">
        <Slider
          label="What your software sends"
          shown={`${kbps} kbps`}
          value={kbps}
          min={1000}
          max={10000}
          step={500}
          onChange={setKbps}
        />
        <Slider
          label="Length of the show"
          shown={hours === 1 ? '1 hour' : `${hours} hours`}
          value={hours}
          min={0.5}
          max={8}
          step={0.5}
          onChange={setHours}
        />
      </div>
      <ul className="grid gap-1.5 text-[0.875rem] text-text-2">
        <li>Recording stops before the disk is full. The stream goes on.</li>
        <li>Set a limit, and the oldest recordings make room for new ones.</li>
      </ul>
    </div>
  );
};
