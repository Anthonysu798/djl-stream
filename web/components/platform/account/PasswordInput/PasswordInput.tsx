import { FC, KeyboardEvent, useState } from 'react';
import { ViewIcon, ViewOffSlashIcon } from '@hugeicons/core-free-icons';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { Button } from '../../Button/Button';
import { Field, FieldProps, TextInput } from '../../Field/Field';
import { passwordStrength } from '../passwordStrength';
import styles from './PasswordInput.module.scss';

const { Account } = Localization.Platform;

export type PasswordInputProps = Pick<FieldProps, 'label' | 'aside' | 'error'> & {
  value: string;
  onChange: (value: string) => void;
  name?: string;
  // Rates a new password. Pass the username and email address, which it should
  // not be.
  rateAgainst?: string[];
};

const STEPS = [1, 2, 3, 4] as const;

export const PasswordInput: FC<PasswordInputProps> = ({
  label,
  aside,
  error,
  value,
  onChange,
  name = 'password',
  rateAgainst,
}) => {
  const { t } = useTranslation();
  const [isShown, setIsShown] = useState(false);
  const [capsLock, setCapsLock] = useState(false);
  const { step, missing } = passwordStrength(value, rateAgainst);
  const isRated = rateAgainst && step > 0;
  const checkCapsLock = (event: KeyboardEvent) =>
    setCapsLock(event.getModifierState?.('CapsLock') ?? false);

  const hint = capsLock ? t(Account.capsLock) : isRated && missing && t(missing);

  return (
    <Field
      label={label}
      aside={aside}
      error={error}
      hint={hint || (rateAgainst && !value && t(Account.missingLength))}
      extra={
        isRated && (
          <div className={styles.strength} data-step={step}>
            <span className={styles.steps} aria-hidden="true">
              {STEPS.map(each => (
                <span key={each} data-reached={each <= step || undefined} />
              ))}
            </span>
            <span role="status">
              <span className="visually-hidden">{t(Account.strength)}: </span>
              {t(Account[`strength${step}` as 'strength1'])}
            </span>
          </div>
        )
      }
    >
      {control => (
        <TextInput
          {...control}
          name={name}
          type={isShown ? 'text' : 'password'}
          autoComplete={rateAgainst ? 'new-password' : 'current-password'}
          autoCapitalize="none"
          spellCheck={false}
          required
          value={value}
          onChange={event => onChange(event.target.value)}
          onKeyDown={checkCapsLock}
          onKeyUp={checkCapsLock}
          onBlur={() => setCapsLock(false)}
          suffix={
            <Button
              variant="quiet"
              size="small"
              icon={isShown ? ViewOffSlashIcon : ViewIcon}
              aria-label={t(isShown ? Account.hidePassword : Account.showPassword)}
              onClick={() => setIsShown(!isShown)}
            />
          }
        />
      )}
    </Field>
  );
};
