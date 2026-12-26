/* eslint-disable react/no-danger */
/* eslint-disable jsx-a11y/click-events-have-key-events */
import React, { FC, ReactNode } from 'react';
import classNames from 'classnames';
import { formatTimeAgo } from '../../../utils/format';
import { useSelectedLanguage } from '../../../utils/i18n';
import { useTranslation } from '../../../utils/useTranslation';
import { LiveBadge } from '../LiveBadge/LiveBadge';
import { Translation } from '../Translation/Translation';
import { openLinksInNewTab } from '../../../utils/openLinksInNewTab';
import { Localization } from '../../../types/localization';
import styles from './OfflineBanner.module.scss';

export type OfflineBannerProps = {
  streamName: string;
  customText?: string;
  lastLive?: Date;
  notificationsEnabled: boolean;
  fediverseAccount?: string;
  showsHeader?: boolean;
  onNotifyClick?: () => void;
  onFollowClick?: () => void;
  // Buttons for what a visitor can do while they wait.
  actions?: ReactNode;
  className?: string;
};

export const OfflineBanner: FC<OfflineBannerProps> = ({
  streamName,
  customText,
  lastLive,
  notificationsEnabled,
  fediverseAccount,
  showsHeader = true,
  onNotifyClick,
  onFollowClick,
  actions,
  className,
}) => {
  const { t } = useTranslation();
  const { lang } = useSelectedLanguage();

  const handleSpanClick = (event: React.MouseEvent<HTMLSpanElement>) => {
    const target = event.target as HTMLSpanElement;
    if (target.classList.contains('notify-link')) {
      onNotifyClick?.();
    } else if (target.classList.contains('follow-link')) {
      onFollowClick?.();
    }
  };

  let text;
  if (customText) {
    text = customText;
  } else if (!customText && notificationsEnabled && fediverseAccount) {
    text = (
      <Translation
        translationKey={Localization.Frontend.offlineNotifyAndFediverse}
        vars={{ streamer: streamName, fediverseAccount }}
        defaultText="This stream is offline. You can <span class='notify-link'>be notified</span> the next time {{streamer}} goes live or <span class='follow-link'>follow</span> {{fediverseAccount}} on the Fediverse."
      />
    );
  } else if (!customText && notificationsEnabled) {
    text = (
      <Translation
        translationKey={Localization.Frontend.offlineNotifyOnly}
        vars={{ streamer: streamName }}
        defaultText="This stream is offline. <span class='notify-link'>Be notified</span> the next time {{streamer}} goes live."
      />
    );
  } else if (!customText && fediverseAccount) {
    text = (
      <Translation
        translationKey={Localization.Frontend.offlineFediverseOnly}
        vars={{ fediverseAccount, streamer: streamName }}
        defaultText="This stream is offline. <span class='follow-link'>Follow</span> {{fediverseAccount}} on the Fediverse to see the next time {{streamer}} goes live."
      />
    );
  } else {
    text = (
      <Translation
        translationKey={Localization.Frontend.offlineBasic}
        defaultText="This stream is offline. Check back soon!"
      />
    );
  }

  return (
    <div id="offline-banner" className={classNames(styles.outerContainer, className)}>
      <div className={styles.innerContainer}>
        <LiveBadge online={false} />
        {showsHeader && <div className={styles.header}>{streamName}</div>}
        {customText ? (
          <div
            className={styles.bodyText}
            onClickCapture={openLinksInNewTab}
            dangerouslySetInnerHTML={{ __html: text }}
          />
        ) : (
          <div className={styles.bodyText} onClick={handleSpanClick} role="presentation">
            {text}
          </div>
        )}

        {lastLive && (
          <div className={styles.lastLiveDate}>
            <span id="djl-stream-offline-last-live-text">
              {t(Localization.Platform.Channel.lastLive, {
                time: formatTimeAgo(lastLive, lang),
              })}
            </span>
          </div>
        )}
        {actions && <div className={styles.actions}>{actions}</div>}
      </div>
    </div>
  );
};
