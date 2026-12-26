import { differenceInMinutes, differenceInSeconds } from 'date-fns';
import { FC, useEffect, useState } from 'react';
import classNames from 'classnames';
import { ViewIcon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../../utils/useTranslation';
import { useFormats } from '../../platform/creator/useFormats';
import { Localization } from '../../../types/localization';
import { Icon } from '../Icon/Icon';
import { LiveBadge } from '../LiveBadge/LiveBadge';
import { RollingNumber } from '../RollingNumber/RollingNumber';
import styles from './Statusbar.module.scss';

export type StatusbarProps = {
  online: Boolean;
  lastConnectTime?: Date;
  lastDisconnectTime?: Date;
  viewerCount: number;
  className?: string;
};

// A broadcast clock: 4:07, 1:24:07, 3d 04:12:09.
const makeTimecode = (since: Date): string => {
  const total = Math.max(0, differenceInSeconds(new Date(), since));
  const days = Math.floor(total / 86400);
  const hours = Math.floor((total % 86400) / 3600);
  const minutes = Math.floor((total % 3600) / 60);
  const pad = (value: number) => `${value}`.padStart(2, '0');
  const tail = `${pad(minutes)}:${pad(total % 60)}`;
  if (days) return `${days}d ${pad(hours)}:${tail}`;
  if (hours) return `${hours}:${tail}`;
  return `${minutes}:${pad(total % 60)}`;
};

export const Statusbar: FC<StatusbarProps> = ({
  online,
  lastConnectTime = null,
  lastDisconnectTime = null,
  viewerCount,
  className,
}) => {
  const { t } = useTranslation();
  const formats = useFormats();
  const [, setNow] = useState(new Date());

  // Set a timer to update the status bar.
  useEffect(() => {
    const interval = setInterval(() => setNow(new Date()), 1000);
    return () => {
      clearInterval(interval);
    };
  }, []);

  return (
    <div className={classNames(styles.statusbar, className)}>
      <LiveBadge online={!!online} />
      {online && lastConnectTime && (
        <span
          className={styles.uptime}
          title={t(Localization.Frontend.Page.liveFor, {
            duration: formats.minutes(differenceInMinutes(new Date(), new Date(lastConnectTime))),
          })}
        >
          {makeTimecode(new Date(lastConnectTime))}
        </span>
      )}
      {online && viewerCount > 0 && (
        <span
          className={styles.viewers}
          title={t(Localization.Frontend.Page.watching, { count: viewerCount })}
        >
          <Icon icon={ViewIcon} size={16} />
          <RollingNumber value={viewerCount} />
        </span>
      )}
      {!online && lastDisconnectTime && (
        <span className={styles.lastLive}>
          {t(Localization.Platform.Channel.lastLive, {
            time: formats.ago(String(lastDisconnectTime)),
          })}
        </span>
      )}
    </div>
  );
};
