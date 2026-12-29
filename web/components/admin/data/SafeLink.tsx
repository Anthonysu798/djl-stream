import { FC, ReactNode } from 'react';
import { ArrowUpRight01Icon } from '@hugeicons/core-free-icons';
import { isValidUrl } from '../../../utils/validators';
import { Icon } from '../../ui/Icon/Icon';
import styles from './SafeLink.module.scss';

export type SafeLinkProps = {
  // Comes from another server, so it may be anything, including javascript:.
  href?: string;
  children: ReactNode;
};

// A link to someone else's server. Anything but a web address stays text.
export const SafeLink: FC<SafeLinkProps> = ({ href, children }) =>
  isValidUrl(href) ? (
    <a href={href} target="_blank" rel="noopener noreferrer" className={styles.link}>
      {children}
      <span className={styles.arrow}>
        <Icon icon={ArrowUpRight01Icon} size={14} mirrors />
      </span>
    </a>
  ) : (
    <span>{children}</span>
  );
