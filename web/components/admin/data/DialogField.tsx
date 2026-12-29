import { FC, ReactNode } from 'react';
import { describeControl } from '../ui/describeControl';
import styles from './DialogField.module.scss';

export type DialogFieldProps = {
  // The id of the control inside. Its error is `${id}-error`.
  id: string;
  label: ReactNode;
  hint?: ReactNode;
  optional?: ReactNode;
  error?: ReactNode;
  children: ReactNode;
};

// One question in a dialog: label, control, then a hint or what is wrong.
export const DialogField: FC<DialogFieldProps> = ({
  id,
  label,
  hint,
  optional,
  error,
  children,
}) => (
  <div className={styles.field}>
    <label htmlFor={id} className={styles.label}>
      {label}
      {optional && <span className={styles.optional}>{optional}</span>}
    </label>
    {describeControl(children, error || hint ? `${id}-error` : undefined, !!error)}
    {(error || hint) && (
      <div
        id={`${id}-error`}
        className={error ? styles.error : styles.hint}
        role={error ? 'alert' : undefined}
      >
        {error || hint}
      </div>
    )}
  </div>
);
