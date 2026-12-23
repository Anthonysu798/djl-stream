import { Tooltip } from 'antd';
import { FC, MouseEvent, useEffect, useState } from 'react';
import cn from 'classnames';
import dynamic from 'next/dynamic';
import { useTranslation } from 'next-export-i18n';
import { Localization } from '../../../types/localization';
import styles from './Header.module.scss';

// Lazy loaded components

const UserDropdown = dynamic(
  () => import('../../common/UserDropdown/UserDropdown').then(mod => mod.UserDropdown),
  {
    ssr: false,
  },
);

export type HeaderComponentProps = {
  name: string;
  chatAvailable: boolean;
  chatDisabled: boolean;
  online: boolean;
};

// The page scrolls inside its own column and the router handles hash changes, so
// a plain fragment link would leave the focus where it was.
const skipTo = (event: MouseEvent<HTMLAnchorElement>) => {
  const target = document.querySelector<HTMLElement>(event.currentTarget.hash);
  if (!target) return;
  event.preventDefault();
  target.tabIndex = -1;
  target.focus();
  target.scrollIntoView({ block: 'nearest' });
};

export const Header: FC<HeaderComponentProps> = ({ name, chatAvailable, chatDisabled, online }) => {
  const [canHideChat, setCanHideChat] = useState(false);
  const { t } = useTranslation();

  useEffect(() => {
    setCanHideChat(window.innerWidth >= 768);
  }, []);

  return (
    <header className={cn([`${styles.header}`], 'global-header')}>
      {online ? (
        <a href="#player" className={styles.skipLink} onClick={skipTo}>
          {t(Localization.Frontend.Header.skipToPlayer)}
        </a>
      ) : (
        <a href="#offline-message" className={styles.skipLink} onClick={skipTo}>
          {t(Localization.Frontend.Header.skipToOfflineMessage)}
        </a>
      )}
      <a href="#skip-to-content" className={styles.skipLink} onClick={skipTo}>
        {t(Localization.Frontend.Header.skipToContent)}
      </a>
      <a href="#footer" className={styles.skipLink} onClick={skipTo}>
        {t(Localization.Frontend.Header.skipToFooter)}
      </a>
      <div className={styles.logo}>
        <div id="header-logo" className={styles.logoImage}>
          <img src="/logo" alt="" width={32} height={32} />
        </div>
        <h1 className={styles.title} id="global-header-text">
          {name}
        </h1>
      </div>
      {chatAvailable && !chatDisabled && (
        <UserDropdown id="user-menu" hideTitleOnMobile showToggleChatOption={canHideChat} />
      )}
      {!chatAvailable && !chatDisabled && (
        <Tooltip
          classNames={{ root: styles.toolTip }}
          title={t(Localization.Frontend.Header.chatWillBeAvailable)}
          placement="left"
        >
          <span className={styles.chatOfflineText} id="djl-stream-chat-offline-text">
            {t(Localization.Frontend.Header.chatOffline)}
          </span>
        </Tooltip>
      )}
    </header>
  );
};
export default Header;
