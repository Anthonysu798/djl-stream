'use client';

import { Copy01Icon, Tick02Icon } from '@hugeicons/core-free-icons';
import { useEffect, useRef, useState } from 'react';
import { cn } from '@/lib/cn';
import { Icon } from './icon';

type Props = { text: string; label?: string; className?: string };

export const CopyButton = ({ text, label = 'Copy', className }: Props) => {
  const [state, setState] = useState<'idle' | 'copied' | 'failed'>('idle');
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  useEffect(() => () => clearTimeout(timer.current), []);

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(text);
      setState('copied');
    } catch {
      setState('failed');
    }
    clearTimeout(timer.current);
    timer.current = setTimeout(() => setState('idle'), 1800);
  };

  return (
    <button
      type="button"
      onClick={copy}
      aria-label={label}
      className={cn(
        'relative grid size-11 shrink-0 place-items-center rounded-full text-text-2 transition-[background-color,color,transform] duration-150 hover:bg-wash hover:text-text active:scale-[0.94] md:size-9',
        className,
      )}
    >
      <Icon
        icon={Copy01Icon}
        className={cn(
          'col-start-1 row-start-1 transition-all duration-200',
          state === 'copied' && 'scale-50 opacity-0 blur-xs',
        )}
      />
      <Icon
        icon={Tick02Icon}
        className={cn(
          'col-start-1 row-start-1 scale-50 opacity-0 blur-xs transition-all duration-200',
          state === 'copied' && 'scale-100 opacity-100 blur-none',
        )}
      />
      <span className="sr-only" role="status">
        {state === 'copied' && 'Copied'}
        {state === 'failed' && 'Could not copy. Select the text instead.'}
      </span>
    </button>
  );
};
