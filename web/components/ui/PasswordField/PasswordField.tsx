import { forwardRef, useId, useState } from 'react';
import { Input, InputRef } from 'antd';
import { Reveal } from '../../admin/ui/Reveal';
import styles from './PasswordField.module.scss';

export type PasswordFieldProps = {
  label: string;
  value: string;
  // Why the password was turned away. Empty when it was not.
  problem?: string;
  // Shown while Caps Lock is on.
  capsLockHint: string;
  autoFocus?: boolean;
  onChange: (value: string) => void;
};

// The one field of a page that asks for a password.
export const PasswordField = forwardRef<InputRef, PasswordFieldProps>(
  ({ label, value, problem = '', capsLockHint, autoFocus = false, onChange }, ref) => {
    const id = useId();
    const [capsLock, setCapsLock] = useState(false);

    return (
      <>
        <label className={styles.label} htmlFor={`${id}-password`}>
          {label}
        </label>
        <Input.Password
          ref={ref}
          id={`${id}-password`}
          name="password"
          size="large"
          autoComplete="current-password"
          enterKeyHint="go"
          autoFocus={autoFocus}
          value={value}
          status={problem ? 'error' : undefined}
          aria-invalid={!!problem}
          aria-describedby={`${id}-problem ${id}-caps`}
          onChange={event => onChange(event.target.value)}
          onKeyDown={event => setCapsLock(event.getModifierState('CapsLock'))}
          onKeyUp={event => setCapsLock(event.getModifierState('CapsLock'))}
          onBlur={() => setCapsLock(false)}
        />
        <Reveal open={!!problem}>
          <p className={styles.problem} id={`${id}-problem`} role="alert">
            {problem}
          </p>
        </Reveal>
        <Reveal open={capsLock && !problem}>
          <p className={styles.hint} id={`${id}-caps`}>
            {capsLockHint}
          </p>
        </Reveal>
      </>
    );
  },
);
PasswordField.displayName = 'PasswordField';
