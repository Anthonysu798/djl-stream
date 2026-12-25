import { FC, KeyboardEvent, memo, PointerEvent } from 'react';
import { useTranslation } from '../../../utils/i18n';
import { Localization } from '../../../types/localization';
import styles from './ChatContainer.module.scss';

const MIN_WIDTH = 260;
// What the page of a channel has room for, see .side in ChannelView.module.scss.
// Any more would only be a stretch where dragging does nothing.
const MAX_SHARE = 0.45;
const KEY_STEP = 16;

const maxWidth = () => Math.max(MIN_WIDTH, Math.round(window.innerWidth * MAX_SHARE));

export const clampChatWidth = (desired: number) =>
  Math.round(Math.max(MIN_WIDTH, Math.min(maxWidth(), desired)));

export type ResizeHandleProps = {
  width: number;
  defaultWidth: number;
  onResize: (width: number) => void;
};

const isMirrored = (element: HTMLElement) => getComputedStyle(element).direction === 'rtl';

// The whole edge between the video and the chat column. Drag it, or use the arrow keys;
// a double click goes back to the default width.
const Handle: FC<ResizeHandleProps> = ({ width, defaultWidth, onResize }) => {
  const { t } = useTranslation();

  const onPointerDown = (event: PointerEvent<HTMLDivElement>) => {
    if (event.button !== 0) return;
    // Prevent selecting the page as you resize it
    event.preventDefault();
    const handle = event.currentTarget;
    // The chat grows away from the end of the page: to the left, or to the right
    // where the page is mirrored.
    const outward = isMirrored(handle) ? 1 : -1;
    const start = event.clientX;
    const move = (moved: globalThis.PointerEvent) =>
      onResize(clampChatWidth(width + (moved.clientX - start) * outward));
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

  const onKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    const step = isMirrored(event.currentTarget) ? -KEY_STEP : KEY_STEP;
    const next = {
      ArrowLeft: width + step,
      ArrowRight: width - step,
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

export const ResizeHandle = memo(Handle);
