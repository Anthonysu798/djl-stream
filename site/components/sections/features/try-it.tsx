'use client';

import { ArrowDown01Icon } from '@hugeicons/core-free-icons';
import { useId, useState, type ReactNode } from 'react';
import { Icon } from '@/components/ui/icon';
import { cn } from '@/lib/cn';

// On a phone the demo waits behind a button, to keep the page short. Wider
// screens and browsers without JavaScript always show it.
export const TryIt = ({
  about,
  className,
  children,
}: {
  about: string;
  className?: string;
  children: ReactNode;
}) => {
  const id = useId();
  const [open, setOpen] = useState(false);
  return (
    <>
      <button
        data-try
        type="button"
        aria-expanded={open}
        aria-controls={id}
        onClick={() => setOpen(!open)}
        className="my-1 flex h-11 items-center gap-1.5 self-start font-medium md:hidden"
      >
        {open ? 'Close' : 'Try it'}
        <span className="sr-only">: {about}</span>
        <Icon
          icon={ArrowDown01Icon}
          className={cn('transition-transform duration-200 ease-enter', open && 'rotate-180')}
        />
      </button>
      <div
        data-tried
        id={id}
        className={cn('flex min-w-0 flex-1 flex-col', !open && 'max-md:hidden', className)}
      >
        {children}
      </div>
    </>
  );
};
