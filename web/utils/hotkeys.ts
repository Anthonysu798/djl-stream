import { shortcutsOn } from './shortcuts';

// Page shortcuts wait while a dialog covers the page, or typing "f" in it would
// send the video behind it to full screen. Mobile chat is a dialog without a
// mask, and leaves the page usable. And somebody can turn them off.
export const hotkeysPaused = () =>
  !shortcutsOn() ||
  Array.from(document.querySelectorAll('.ant-modal-mask')).some(
    mask => mask.getClientRects().length > 0,
  );

const CONTROLS =
  'a[href], button, summary, select, [role="button"], [role^="menuitem"], [role="tab"], [role="slider"], [data-virtuoso-scroller]';

// Space presses a focused control, and scrolls the messages of the chat when they
// have the focus. It must not also start or stop the video.
export const activatesControl = (event: KeyboardEvent) =>
  event.target instanceof Element && !!event.target.closest(CONTROLS);
