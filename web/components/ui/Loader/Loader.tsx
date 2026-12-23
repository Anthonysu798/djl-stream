import { FC, ReactNode } from 'react';
import dynamic from 'next/dynamic';
import { Translation } from '../Translation/Translation';
import { Localization } from '../../../types/localization';
import styles from './Loader.module.scss';

const ThinkingOrb = dynamic(() => import('thinking-orbs').then(mod => mod.ThinkingOrb), {
  ssr: false,
});

export type LoaderProps = {
  // Says what is being waited for.
  children?: ReactNode;
  // `connecting` for the network, `working` for the server doing something.
  state?: 'connecting' | 'working' | 'searching';
  size?: 20 | 64;
};

// For waits with no known shape. When the shape of the result is known, use a
// skeleton of it instead.
export const Loader: FC<LoaderProps> = ({ children, state = 'connecting', size = 64 }) => (
  <div className={styles.loader} role="status" data-size={size}>
    <span className={styles.orb} style={{ width: size, height: size }}>
      <ThinkingOrb state={state} size={size} />
    </span>
    {children ? (
      <span className={styles.label}>{children}</span>
    ) : (
      <Translation
        translationKey={Localization.Frontend.loading}
        defaultText="Loading"
        className={styles.unseen}
      />
    )}
  </div>
);
