import { FC } from 'react';
import classNames from 'classnames';
import { Localization } from '../../../types/localization';
import { Translation } from '../../ui/Translation/Translation';
import styles from './ReconnectingNotice.module.scss';

export type ReconnectingNoticeProps = {
  className?: string;
};

const { Player } = Localization.Frontend;

// Covers the last picture while the server waits for the broadcaster to return.
export const ReconnectingNotice: FC<ReconnectingNoticeProps> = ({ className }) => (
  <div className={classNames(styles.cover, className)}>
    <div className={styles.notice} role="status">
      <span className={styles.spinner} aria-hidden="true" />
      <div className={styles.words}>
        <p className={styles.title}>
          <Translation translationKey={Player.reconnecting} defaultText="Reconnecting" />
        </p>
        <p className={styles.hint}>
          <Translation
            translationKey={Player.reconnectingHint}
            defaultText="The stream lost its connection. When it is back, it goes on here by itself."
          />
        </p>
      </div>
    </div>
  </div>
);
