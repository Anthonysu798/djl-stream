import {
  FC,
  KeyboardEvent,
  PointerEvent,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from 'react';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { Modal } from '../../../ui/Modal/Modal';
import { Button } from '../../Button/Button';
import { clampCrop, Crop, cropArea } from './pictures';
import styles from './CropDialog.module.scss';

const { Account } = Localization.Platform;

const MAX_ZOOM = 4;

type Point = { x: number; y: number };

const middleOf = (points: Point[]): Point => ({
  x: points.reduce((sum, { x }) => sum + x, 0) / points.length,
  y: points.reduce((sum, { y }) => sum + y, 0) / points.length,
});
const spread = ([a, b]: Point[]) => Math.hypot(a.x - b.x, a.y - b.y);

export type CropDialogProps = {
  picture: HTMLImageElement;
  // Width divided by height of what is cut out.
  aspect: number;
  // Shows a round window, like the one the picture will have.
  round?: boolean;
  busy: boolean;
  // Why it could not be saved. The dialog stays open to try again.
  problem?: string;
  onUse: (crop: Crop) => void;
  onCancel: () => void;
};

// Moves and zooms a picture behind a window of the right shape.
export const CropDialog: FC<CropDialogProps> = ({
  picture,
  aspect,
  round = false,
  busy,
  problem,
  onUse,
  onCancel,
}) => {
  const { t } = useTranslation();
  const size = useMemo(
    () => ({ width: picture.naturalWidth, height: picture.naturalHeight }),
    [picture],
  );
  // A state and not a ref, as the dialog is drawn later than this component.
  const [frame, setFrame] = useState<HTMLDivElement>(null);
  // Where the fingers are that hold the picture.
  const pointers = useRef(new Map<number, Point>());
  const [crop, setCrop] = useState<Crop>({ x: size.width / 2, y: size.height / 2, zoom: 1 });
  const area = cropArea(size, aspect, crop);

  // Moves by pixels on the screen.
  const move = (across: number, down: number) => {
    const scale = area.width / frame.clientWidth;
    setCrop(current =>
      clampCrop(size, aspect, {
        ...current,
        x: current.x - across * scale,
        y: current.y - down * scale,
      }),
    );
  };
  const zoomTo = useCallback(
    (next: (zoom: number) => number) =>
      setCrop(current =>
        clampCrop(size, aspect, {
          ...current,
          zoom: Math.min(MAX_ZOOM, Math.max(1, next(current.zoom))),
        }),
      ),
    [size, aspect],
  );

  // React listens to the wheel without a way to keep the page from scrolling.
  useEffect(() => {
    const onWheel = (event: WheelEvent) => {
      event.preventDefault();
      zoomTo(zoom => zoom * Math.exp(-event.deltaY / 400));
    };
    frame?.addEventListener('wheel', onWheel, { passive: false });
    return () => frame?.removeEventListener('wheel', onWheel);
  }, [frame, zoomTo]);

  const onPointerDown = (event: PointerEvent) => {
    event.currentTarget.setPointerCapture(event.pointerId);
    pointers.current.set(event.pointerId, { x: event.clientX, y: event.clientY });
  };
  // Goes by positions. How far a pointer moved is not the same number in every
  // browser. Two fingers zoom, and move the picture with their middle.
  const onPointerMove = (event: PointerEvent) => {
    const before = [...pointers.current.values()];
    if (!pointers.current.has(event.pointerId)) return;
    pointers.current.set(event.pointerId, { x: event.clientX, y: event.clientY });
    const after = [...pointers.current.values()];
    const [from, to] = [middleOf(before), middleOf(after)];
    move(to.x - from.x, to.y - from.y);
    if (after.length !== 2) return;
    const factor = spread(after) / Math.max(1, spread(before));
    zoomTo(zoom => zoom * factor);
  };
  const onPointerEnd = (event: PointerEvent) => pointers.current.delete(event.pointerId);
  const onKeyDown = (event: KeyboardEvent) => {
    const step = event.shiftKey ? 40 : 8;
    const by = {
      ArrowLeft: [step, 0],
      ArrowRight: [-step, 0],
      ArrowUp: [0, step],
      ArrowDown: [0, -step],
    }[event.key];
    if (!by) return;
    event.preventDefault();
    move(by[0], by[1]);
  };

  return (
    <Modal
      open
      title={t(Account.adjustPicture)}
      width={round ? '420px' : '640px'}
      handleCancel={onCancel}
      maskClosable={false}
      footer={
        <div className={styles.footer}>
          <Button variant="quiet" onClick={onCancel}>
            {t(Account.cancel)}
          </Button>
          <Button variant="primary" busy={busy} onClick={() => onUse(crop)}>
            {t(Account.usePicture)}
          </Button>
        </div>
      }
    >
      <div
        ref={setFrame}
        // Pictures are not mirrored, whatever the language.
        dir="ltr"
        role="application"
        aria-label={t(Account.adjustHelp)}
        // eslint-disable-next-line jsx-a11y/no-noninteractive-tabindex
        tabIndex={0}
        data-autofocus
        className={styles.frame}
        data-round={round || undefined}
        style={{ aspectRatio: aspect }}
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={onPointerEnd}
        onPointerCancel={onPointerEnd}
        onKeyDown={onKeyDown}
      >
        <img
          src={picture.src}
          alt=""
          draggable={false}
          style={{
            width: `${(size.width / area.width) * 100}%`,
            transform: `translate(${(-area.left / size.width) * 100}%, ${(-area.top / size.height) * 100}%)`,
          }}
        />
      </div>
      <p className={styles.help}>{t(Account.adjustHelp)}</p>
      <label className={styles.zoom}>
        <span>{t(Account.zoom)}</span>
        <input
          type="range"
          min={1}
          max={MAX_ZOOM}
          step={0.01}
          value={crop.zoom}
          onChange={event => zoomTo(() => Number(event.target.value))}
        />
      </label>
      <p role="alert" className={styles.problem}>
        {problem}
      </p>
    </Modal>
  );
};
