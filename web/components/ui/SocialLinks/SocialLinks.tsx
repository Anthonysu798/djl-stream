import Image from 'next/image';
import { FC } from 'react';
import { ErrorBoundary, getErrorMessage } from 'react-error-boundary';
import { SocialLink } from '../../../interfaces/social-link.model';
import { ComponentError } from '../ComponentError/ComponentError';
import styles from './SocialLinks.module.scss';

export type SocialLinksProps = {
  links: SocialLink[];
};

// Platforms are stored as keys, like "mastodon".
const nameOf = ({ platform }: SocialLink) => platform.charAt(0).toUpperCase() + platform.slice(1);

export const SocialLinks: FC<SocialLinksProps> = ({ links }) => {
  if (!links?.length) {
    return null;
  }

  return (
    <ErrorBoundary
      // eslint-disable-next-line react/no-unstable-nested-components
      fallbackRender={({ error, resetErrorBoundary }) => (
        <ComponentError
          componentName="SocialLinks"
          message={getErrorMessage(error)}
          retryFunction={resetErrorBoundary}
        />
      )}
    >
      <div className={styles.links} id="social-links">
        {links?.map(link => (
          <a
            key={link.platform}
            href={link.url}
            className={styles.linkBackground}
            title={nameOf(link)}
            target="_blank"
            // eslint-disable-next-line react/no-invalid-html-attribute
            rel="noreferrer me"
          >
            <Image
              src={link.icon || '/img/platformlogos/default.svg'}
              alt={nameOf(link)}
              className={styles.link}
              width="20"
              height="20"
            />
          </a>
        ))}
      </div>
    </ErrorBoundary>
  );
};
