import { FC } from 'react';
import cn from 'classnames';
import { ChatMenu } from '../ChatMenu/ChatMenu';
import styles from './Header.module.scss';

export type HeaderComponentProps = {
  name: string;
  chatAvailable: boolean;
  chatDisabled: boolean;
};

// The top of the window that has only the chat in it. On the site the chat is
// part of a page with a bar of its own.
export const Header: FC<HeaderComponentProps> = ({ name, chatAvailable, chatDisabled }) => (
  <header className={cn(styles.header, 'global-header')}>
    <div className={styles.logo}>
      <div id="header-logo" className={styles.logoImage}>
        <img src="/logo" alt="" width={32} height={32} />
      </div>
      <h1 className={styles.title} id="global-header-text">
        {name}
      </h1>
    </div>
    <ChatMenu id="user-menu" chatAvailable={chatAvailable} chatDisabled={chatDisabled} />
  </header>
);
export default Header;
