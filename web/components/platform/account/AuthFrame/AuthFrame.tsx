import { FC, ReactNode } from 'react';
import { PageHead } from '../../info/PageHead';
import { AuthAside } from './AuthAside';
import styles from './AuthFrame.module.scss';

export type AuthFrameProps = {
  title: string;
  intro?: ReactNode;
  // Keeps the page out of search engines.
  isPrivate?: boolean;
  children?: ReactNode;
  // The way to the other pages, below the form.
  footer?: ReactNode;
};

// The page around every form for getting in.
export const AuthFrame: FC<AuthFrameProps> = ({
  title,
  intro,
  isPrivate = false,
  children,
  footer,
}) => (
  <div className={styles.frame}>
    <PageHead title={title} isPrivate={isPrivate} />
    <section className={styles.column}>
      <h1>{title}</h1>
      {intro && <p className={styles.intro}>{intro}</p>}
      {children}
      {footer && <div className={styles.footer}>{footer}</div>}
    </section>
    <AuthAside />
  </div>
);
