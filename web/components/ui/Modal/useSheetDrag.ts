import { PointerEvent as ReactPointerEvent, useRef } from 'react';

const SHEET_QUERY = '(width <= 481px)';
const DISMISS_VELOCITY = 0.45; // px per ms
const DISMISS_SHARE = 0.35;
const SETTLE = 'transform 240ms cubic-bezier(0.32, 0.72, 0, 1)';

// On phones a dialog is a sheet at the bottom of the screen. Dragging its
// header down follows the finger and lets go of the sheet past a third of its
// height or on a flick. Writes the transform straight to the element, so the
// content never re-renders during the drag. Without onDismiss it springs back.
export function useSheetDrag(onDismiss?: () => void) {
  const ref = useRef<HTMLDivElement>(null);

  const onPointerDown = (event: ReactPointerEvent) => {
    const frame = ref.current;
    const target = event.target as HTMLElement;
    if (
      !frame ||
      event.pointerType === 'mouse' ||
      !event.isPrimary ||
      !target.closest('.ant-modal-header') ||
      target.closest('button, a, input') ||
      !window.matchMedia(SHEET_QUERY).matches
    ) {
      return;
    }

    const { pointerId, clientY: startY } = event;
    const startTime = performance.now();
    let distance = 0;

    const onMove = (move: PointerEvent) => {
      if (move.pointerId !== pointerId) return;
      distance = move.clientY - startY;
      // Pulling up meets resistance instead of a wall.
      const offset = distance > 0 ? distance : distance / 6;
      frame.style.transition = 'none';
      frame.style.transform = `translateY(${offset}px)`;
    };

    const onEnd = (end: PointerEvent) => {
      if (end.pointerId !== pointerId) return;
      window.removeEventListener('pointermove', onMove);
      window.removeEventListener('pointerup', onEnd);
      window.removeEventListener('pointercancel', onEnd);

      const velocity = distance / Math.max(1, performance.now() - startTime);
      const dismissed =
        !!onDismiss &&
        end.type === 'pointerup' &&
        (distance > frame.offsetHeight * DISMISS_SHARE ||
          (distance > 24 && velocity > DISMISS_VELOCITY));

      frame.style.transition = SETTLE;
      if (dismissed) {
        onDismiss();
      } else {
        frame.style.transform = '';
      }
    };

    window.addEventListener('pointermove', onMove);
    window.addEventListener('pointerup', onEnd);
    window.addEventListener('pointercancel', onEnd);
  };

  // For a sheet that stays mounted after it was dragged away.
  const reset = () => {
    if (ref.current) ref.current.style.transform = '';
  };

  return { ref, onPointerDown, reset };
}
