import { FC, KeyboardEvent, PointerEvent, RefObject } from 'react';
import { useTranslation } from 'next-export-i18n';
import { Localization } from '../../../types/localization';
import styles from './ChatContainer.module.scss';

const MIN_WIDTH = 260;
const MAX_SHARE = 0.666;
const KEY_STEP = 16;

const maxWidth = () => Math.max(MIN_WIDTH, Math.round(window.innerWidth * MAX_SHARE));

export const clampChatWidth = (desired: number) =>
  Math.round(Math.max(MIN_WIDTH, Math.min(maxWidth(), desired)));

export type ResizeHandleProps = {
  container: RefObject<HTMLElement>;
  width: number;
  defaultWidth: number;
  onResize: (width: number) => void;
};

// The whole left edge of the chat column. Drag it, or use the arrow keys;
// a double click goes back to the default width.
export const ResizeHandle: FC<ResizeHandleProps> = ({
  container,
  width,
  defaultWidth,
  onResize,
}) => {
  const { t } = useTranslation();

  const onPointerDown = (event: PointerEvent<HTMLDivElement>) => {
    if (event.button !== 0) return;
    // Prevent selecting the page as you resize it
    event.preventDefault();
    const handle = event.currentTarget;
    const { right } = container.current.getBoundingClientRect();
    const grip = event.clientX - container.current.getBoundingClientRect().left;
    const move = (moved: globalThis.PointerEvent) =>
      onResize(clampChatWidth(right - moved.clientX + grip));
    const end = () => {
      handle.removeEventListener('pointermove', move);
      handle.removeEventListener('lostpointercapture', end);
      delete handle.dataset.dragging;
    };
    handle.dataset.dragging = 'true';
    // Capture keeps the drag alive over the player and embedded frames.
    handle.setPointerCapture(event.pointerId);
    handle.addEventListener('pointermove', move);
    handle.addEventListener('lostpointercapture', end);
  };

  const onKeyDown = (event: KeyboardEvent) => {
    const next = {
      ArrowLeft: width + KEY_STEP,
      ArrowRight: width - KEY_STEP,
      Home: MIN_WIDTH,
      End: maxWidth(),
    }[event.key];
    if (next === undefined) return;
    event.preventDefault();
    onResize(clampChatWidth(next));
  };

  return (
    // A focusable separator is the ARIA pattern for a splitter.
    // eslint-disable-next-line jsx-a11y/no-noninteractive-element-interactions
    <div
      className={styles.resizeHandle}
      role="separator"
      aria-orientation="vertical"
      aria-label={t(Localization.Frontend.Chat.resizeLabel)}
      aria-valuenow={width}
      aria-valuemin={MIN_WIDTH}
      aria-valuemax={maxWidth()}
      // eslint-disable-next-line jsx-a11y/no-noninteractive-tabindex
      tabIndex={0}
      onPointerDown={onPointerDown}
      onKeyDown={onKeyDown}
      onDoubleClick={() => onResize(clampChatWidth(defaultWidth))}
    />
  );
};
