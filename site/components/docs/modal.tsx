'use client';

import type { ReactNode, RefObject } from 'react';
import { cn } from '@/lib/cn';

type Props = {
  ref: RefObject<HTMLDialogElement | null>;
  label: string;
  className?: string;
  onClose?: () => void;
  children: ReactNode;
};

// Dialogs can lie on top of each other, so the page is let go with the last one.
let locks = 0;
export const lock = (locked: boolean) => {
  locks = Math.max(0, locks + (locked ? 1 : -1));
  document.documentElement.style.overflow = locks ? 'hidden' : '';
};

// The browser's own dialog keeps focus inside, closes on Escape and hides the
// page behind it from screen readers.
export const showModal = (dialog: HTMLDialogElement | null) => {
  if (!dialog || dialog.open) return;
  dialog.showModal();
  lock(true);
};

export const Modal = ({ ref, label, className, onClose, children }: Props) => (
  <dialog
    ref={ref}
    aria-label={label}
    onClose={() => {
      lock(false);
      onClose?.();
    }}
    onClick={event => event.target === event.currentTarget && event.currentTarget.close()}
    className={cn(
      'max-w-none overscroll-contain bg-surface p-0 text-text shadow-[inset_0_0_0_1px_var(--color-line-strong),var(--shadow-panel)]',
      'transition-[opacity,translate,display,overlay] transition-discrete ease-enter not-open:pointer-events-none',
      'backdrop:bg-black/60 backdrop:transition-[opacity,display,overlay] backdrop:transition-discrete backdrop:duration-150 not-open:backdrop:opacity-0 starting:open:backdrop:opacity-0',
      className,
    )}
  >
    {children}
  </dialog>
);
