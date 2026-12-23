import { FC, ReactNode } from 'react';
import cn from 'classnames';
import styles from './Reveal.module.scss';

export type RevealProps = { open: boolean; id?: string; children: ReactNode };

// Opens and closes to the height of its content. Closed content stays mounted,
// so nothing typed is lost, but cannot be focused or read.
export const Reveal: FC<RevealProps> = ({ open, id, children }) => (
  <div
    id={id}
    className={cn(styles.reveal, open && styles.open)}
    inert={open ? undefined : ('' as never)}
  >
    <div className={styles.clip}>{children}</div>
  </div>
);
