'use client';

import { motion } from 'motion/react';
import { useId } from 'react';
import { cn } from '@/lib/cn';

type SwitchProps = {
  label: string;
  hint?: string;
  checked: boolean;
  disabled?: boolean;
  onChange: (checked: boolean) => void;
};

export const Switch = ({ label, hint, checked, disabled, onChange }: SwitchProps) => {
  const id = useId();
  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      aria-labelledby={`${id}-label`}
      aria-describedby={hint && `${id}-hint`}
      aria-disabled={disabled}
      onClick={() => !disabled && onChange(!checked)}
      className={cn(
        'group flex min-h-11 w-full items-center justify-between gap-4 text-left',
        disabled && 'cursor-default',
      )}
    >
      <span className="min-w-0">
        <span id={`${id}-label`} className="block text-[0.9375rem] font-medium">
          {label}
        </span>
        {hint && (
          <span id={`${id}-hint`} className="block text-[0.8125rem] leading-snug text-text-3">
            {hint}
          </span>
        )}
      </span>
      <span
        aria-hidden="true"
        className={cn(
          'relative h-6 w-10 shrink-0 rounded-full transition-colors duration-180',
          checked ? 'bg-text' : 'bg-raised shadow-[inset_0_0_0_1px_var(--color-line-strong)]',
          disabled && 'opacity-50',
        )}
      >
        <span
          className={cn(
            'absolute top-1 left-1 size-4 rounded-full transition-[transform,background-color] duration-180 ease-enter',
            checked ? 'translate-x-4 bg-bg' : 'bg-text-2',
          )}
        />
      </span>
    </button>
  );
};

type SegmentsProps<T extends string> = {
  label: string;
  value: T;
  options: { value: T; label: string }[];
  onChange: (value: T) => void;
  className?: string;
};

// Radio buttons underneath, so arrow keys and names come from the browser.
export const Segments = <T extends string>({
  label,
  value,
  options,
  onChange,
  className,
}: SegmentsProps<T>) => {
  const id = useId();
  return (
    <fieldset className={cn('min-w-0', className)}>
      <legend className="sr-only">{label}</legend>
      <div className="inline-flex max-w-full flex-wrap gap-0.5 rounded-[1.375rem] bg-bg p-1 shadow-[inset_0_0_0_1px_var(--color-line)]">
        {options.map(option => (
          <label
            key={option.value}
            className={cn(
              'relative isolate flex h-10 cursor-pointer items-center rounded-full px-3.5 text-[0.875rem] font-medium transition-colors duration-150 has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-text md:h-8',
              option.value === value ? 'text-text' : 'text-text-2 hover:text-text',
            )}
          >
            <input
              type="radio"
              name={id}
              checked={option.value === value}
              onChange={() => onChange(option.value)}
              className="absolute inset-0 cursor-pointer appearance-none rounded-full outline-none"
            />
            {option.value === value && (
              <motion.span
                layoutId={id}
                transition={{ type: 'spring', duration: 0.3, bounce: 0 }}
                className="absolute inset-0 -z-10 rounded-full bg-raised shadow-[inset_0_0_0_1px_var(--color-line)]"
              />
            )}
            {option.label}
          </label>
        ))}
      </div>
    </fieldset>
  );
};
