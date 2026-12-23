import { RefObject, useLayoutEffect, useRef } from 'react';

// Adapted from transitions.dev, "Table sort reorder": rows slide to their new
// place instead of jumping. `order` lists the row keys as they are shown.
export const useRowGlide = (container: RefObject<HTMLElement | null>, order: string): void => {
  const tops = useRef(new Map<string, number>());

  useLayoutEffect(() => {
    const rows = container.current?.querySelectorAll<HTMLElement>('tbody > tr[data-row-key]') ?? [];
    const next = new Map([...rows].map(row => [row.dataset.rowKey, row.offsetTop]));
    const still =
      typeof window.matchMedia === 'function' &&
      window.matchMedia('(prefers-reduced-motion: reduce)').matches;

    if (!still) {
      rows.forEach(row => {
        const before = tops.current.get(row.dataset.rowKey);
        const shift = before === undefined ? 0 : before - next.get(row.dataset.rowKey);
        if (shift === 0 || !row.animate) return;
        row.animate([{ transform: `translateY(${shift}px)` }, { transform: 'none' }], {
          duration: 260,
          easing: 'cubic-bezier(0.22, 1, 0.36, 1)',
        });
      });
    }
    tops.current = next;
  }, [order]);
};
