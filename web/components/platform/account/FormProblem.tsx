import { FC, ReactNode, useEffect, useRef } from 'react';
import { AlertCircleIcon } from '@hugeicons/core-free-icons';
import { Icon } from '../../ui/Icon/Icon';
import styles from './FormProblem.module.scss';

// What went wrong when it is not about one field.
export const FormProblem: FC<{ children?: ReactNode }> = ({ children }) => {
  const problem = useRef<HTMLDivElement>(null);

  // On a phone the button is a long way from here.
  useEffect(() => {
    if (children) problem.current.scrollIntoView?.({ block: 'nearest' });
  }, [children]);

  return (
    <div ref={problem} role="alert" className={styles.problem}>
      {children && (
        <>
          <Icon icon={AlertCircleIcon} size={18} />
          <span>{children}</span>
        </>
      )}
    </div>
  );
};
