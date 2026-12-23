import { ReactNode, useId } from 'react';
import styles from './ChoiceCards.module.scss';

export type Choice<Value extends string> = {
  value: Value;
  label: ReactNode;
  description?: ReactNode;
};

export type ChoiceCardsProps<Value extends string> = {
  label: string;
  choices: Choice<Value>[];
  value: Value;
  disabled?: boolean;
  onChange: (value: Value) => void;
};

// A few exclusive options, each explained, so nobody has to open a menu to
// compare them. Native radios underneath, so arrow keys work.
export const ChoiceCards = <Value extends string>({
  label,
  choices,
  value,
  disabled,
  onChange,
}: ChoiceCardsProps<Value>) => {
  const name = useId();
  return (
    <div role="radiogroup" aria-label={label} className={styles.choices}>
      {choices.map(choice => (
        <label key={choice.value} className={styles.choice} htmlFor={`${name}-${choice.value}`}>
          <input
            type="radio"
            id={`${name}-${choice.value}`}
            name={name}
            value={choice.value}
            checked={choice.value === value}
            disabled={disabled}
            onChange={() => onChange(choice.value)}
          />
          <span className={styles.text}>
            <strong>{choice.label}</strong>
            {choice.description && <span>{choice.description}</span>}
          </span>
        </label>
      ))}
    </div>
  );
};
