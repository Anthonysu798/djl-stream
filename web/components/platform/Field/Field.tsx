import { ChangeEvent, FC, InputHTMLAttributes, ReactNode, useEffect, useId, useRef } from 'react';
import cn from 'classnames';
import styles from './Field.module.scss';

export type FieldProps = {
  label: ReactNode;
  // A link or a counter at the end of the label row.
  aside?: ReactNode;
  hint?: ReactNode;
  // Replaces the hint and marks the control.
  error?: ReactNode;
  // Stands between the control and the message, like a meter.
  extra?: ReactNode;
  className?: string;
  // Gets what the control needs to belong to the label and the message.
  children: (control: {
    id: string;
    'aria-describedby'?: string;
    'aria-invalid'?: true;
  }) => ReactNode;
};

// A label, a control and one line of help or trouble below it.
export const Field: FC<FieldProps> = ({
  label,
  aside,
  hint,
  error,
  extra,
  className,
  children,
}) => {
  const id = useId();
  const message = error || hint;
  const messageId = `${id}-message`;
  return (
    <div className={cn(styles.field, className)}>
      <label htmlFor={id} className={styles.label}>
        {label}
      </label>
      {children({
        id,
        'aria-describedby': message ? messageId : undefined,
        'aria-invalid': error ? true : undefined,
      })}
      {/* After the control, so that Tab goes from field to field. */}
      {aside && <span className={styles.aside}>{aside}</span>}
      {extra}
      <div
        id={messageId}
        className={cn(styles.message, error && styles.error)}
        role={error ? 'alert' : undefined}
      >
        {message}
      </div>
    </div>
  );
};

export type TextInputProps = Omit<InputHTMLAttributes<HTMLInputElement>, 'prefix'> & {
  // Fixed text in front, like the address a name is part of.
  prefix?: ReactNode;
  suffix?: ReactNode;
};

export const TextInput: FC<TextInputProps> = ({ prefix, suffix, className, ...rest }) => {
  const input = useRef<HTMLInputElement>(null);
  const { value, onChange } = rest;

  // On a slow connection people type, and browsers fill in, before the scripts
  // are there. The next change of the page would take that away.
  useEffect(() => {
    const { current: target } = input;
    if (value !== '' || !target.value) return;
    onChange?.({ target, currentTarget: target } as ChangeEvent<HTMLInputElement>);
    // Once: later the page itself knows what is typed.
  }, []);

  return (
    <span className={cn(styles.input, className)}>
      {prefix && <span className={styles.affix}>{prefix}</span>}
      <input {...rest} ref={input} />
      {suffix && <span className={styles.suffix}>{suffix}</span>}
    </span>
  );
};
