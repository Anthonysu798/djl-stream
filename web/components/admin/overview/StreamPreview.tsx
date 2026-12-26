import { FC, useEffect, useRef, useState } from 'react';
import { useTranslation } from '../../../utils/i18n';
import { Video01Icon } from '@hugeicons/core-free-icons';
import { Localization } from '../../../types/localization';
import { CrossfadeImage } from '../../ui/CrossfadeImage/CrossfadeImage';
import { DotField } from '../../ui/DotField/DotField';
import { Icon } from '../../ui/Icon/Icon';
import { LiveBadge } from '../../ui/LiveBadge/LiveBadge';
import styles from './StreamPreview.module.scss';

// How often the server writes a new still.
const REFRESH = 20 * 1000;

const preload = (src: string) =>
  new Promise<string>((resolve, reject) => {
    const image = new Image();
    image.onload = () => resolve(src);
    image.onerror = reject;
    image.src = src;
  });

// The picture going out, as stills. A real player here would count the admin as
// a viewer and use the bandwidth of one.
export const StreamPreview: FC = () => {
  const { t } = useTranslation();
  const [still, setStill] = useState('');
  const [motion, setMotion] = useState('');
  const pointed = useRef(false);
  // The last animated preview asked for, reused until the server has a new one.
  const clip = useRef<{ asked: number; load?: Promise<string> }>({ asked: 0 });

  useEffect(() => {
    let current = true;
    const refresh = () =>
      preload(`/thumbnail.jpg?t=${Date.now()}`)
        .then(src => current && setStill(src))
        .catch(() => {});
    refresh();
    const interval = setInterval(refresh, REFRESH);
    return () => {
      current = false;
      clearInterval(interval);
    };
  }, []);

  // The animated preview is several times the size of a still and is missing on
  // some setups, so it is only asked for when someone points at the picture.
  const play = () => {
    pointed.current = true;
    const now = Date.now();
    if (now - clip.current.asked >= REFRESH) {
      clip.current = { asked: now, load: preload(`/preview.gif?t=${now}`) };
    }
    clip.current.load.then(src => pointed.current && setMotion(src)).catch(() => {});
  };

  const stop = () => {
    pointed.current = false;
    setMotion('');
  };

  return (
    <div
      className={styles.preview}
      onPointerEnter={play}
      onPointerLeave={stop}
      title={still ? t(Localization.Admin.Home.previewNote) : undefined}
    >
      <div className={styles.waiting} data-hidden={still ? '' : undefined}>
        <DotField origin="center" />
        <Icon icon={Video01Icon} size={24} />
        <span>{t(Localization.Admin.Home.previewPending)}</span>
      </div>
      {still && (
        <span role="img" aria-label={t(Localization.Admin.Home.previewAlt)}>
          <CrossfadeImage
            src={still}
            width="100%"
            height="100%"
            objectFit="cover"
            duration="900ms"
            className={styles.still}
          />
        </span>
      )}
      {motion && <img src={motion} alt="" className={styles.motion} />}
      <div className={styles.badge}>
        <LiveBadge online onMedia />
      </div>
    </div>
  );
};
