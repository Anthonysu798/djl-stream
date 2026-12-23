/**
 * For a dropdown's `onOpenChange`: hands the focus back to the button that
 * opened the menu when it is closed by choosing an item or with Escape. A click
 * elsewhere keeps the focus where it was put.
 */
export const returnMenuFocus = (open: boolean, info?: { source: 'trigger' | 'menu' }) => {
  if (open) return;
  const trigger = document.querySelector<HTMLElement>('.ant-dropdown-open');
  // A dialog the item opens gives the focus back to whatever had it, so the
  // button needs it before then.
  if (info?.source === 'menu') {
    trigger?.focus();
    return;
  }
  requestAnimationFrame(() => {
    if (document.activeElement?.closest('.ant-dropdown')) trigger?.focus();
  });
};
