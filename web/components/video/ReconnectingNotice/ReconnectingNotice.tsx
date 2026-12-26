import { FC } from 'react';
import classNames from 'classnames';
import { Localization } from '../../../types/localization';
import { Translation } from '../../ui/Translation/Translation';
import styles from './ReconnectingNotice.module.scss';

export type ReconnectingNoticeProps = {
  className?: string;
  // It is the viewer whose connection does not keep up.
  isSlowConnection?: boolean;
};

const { Player } = Localization.Frontend;
const { Channel } = Localization.Platform;

// Covers the last picture while the server waits for the broadcaster to return,
// or the viewer for more video.
export const ReconnectingNotice: FC<ReconnectingNoticeProps> = ({
  className,
  isSlowConnection = false,
}) => (
  <div className={classNames(styles.cover, className)}>
    <div className={styles.notice} role="status">
      <span className={styles.spinner} aria-hidden="true" />
      <div className={styles.words}>
        <p className={styles.title}>
          {isSlowConnection ? (
            <Translation translationKey={Channel.slowTitle} defaultText="Slow connection" />
          ) : (
            <Translation translationKey={Player.reconnecting} defaultText="Reconnecting" />
          )}
        </p>
        <p className={styles.hint}>
          {isSlowConnection ? (
            <Translation
              translationKey={Channel.slowHint}
              defaultText="Your connection does not keep up with the video. It goes on here by itself."
            />
          ) : (
            <Translation
              translationKey={Player.reconnectingHint}
              defaultText="The stream lost its connection. When it is back, it goes on here by itself."
            />
          )}
        </p>
      </div>
    </div>
  </div>
);
