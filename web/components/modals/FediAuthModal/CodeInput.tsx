// Adapted from Arc UI otp-input (MIT): the slots are drawn, one real input does the work.
import { FC, useEffect, useRef, useState } from 'react';
import cn from 'classnames';
import styles from './CodeInput.module.scss';

export type CodeInputProps = {
  id: string;
  value: string;
  length?: number;
  invalid?: boolean;
  autoFocus?: boolean;
  onChange: (value: string) => void;
};

export const CodeInput: FC<CodeInputProps> = ({
  id,
  value,
  length = 8,
  invalid = false,
  autoFocus = false,
  onChange,
}) => {
  const inputRef = useRef<HTMLInputElement>(null);
  const [focused, setFocused] = useState(false);

  useEffect(() => {
    if (autoFocus) inputRef.current?.focus({ preventScroll: true });
  }, []);

  // Typing always goes to the end, so that is where the slots show the caret.
  const holdCaret = () => {
    const input = inputRef.current;
    input?.setSelectionRange(input.value.length, input.value.length);
  };

  const active = Math.min(value.length, length - 1);

  return (
    <div className={cn(styles.code, invalid && styles.invalid)}>
      <div className={styles.slots} aria-hidden="true">
        {Array.from({ length }, (_, index) => (
          <span
            // eslint-disable-next-line react/no-array-index-key
            key={index}
            className={styles.slot}
            data-active={(focused && index === active) || undefined}
            data-filled={index < value.length || undefined}
          >
            {value[index] && (
              <span key={value[index]} className={styles.digit}>
                {value[index]}
              </span>
            )}
          </span>
        ))}
      </div>
      <input
        ref={inputRef}
        id={id}
        className={styles.input}
        value={value}
        placeholder="ABCD2345"
        inputMode="text"
        autoCapitalize="characters"
        autoCorrect="off"
        autoComplete="one-time-code"
        spellCheck={false}
        aria-invalid={invalid}
        onChange={event =>
          onChange(
            event.target.value
              .replace(/[^a-z0-9]/gi, '')
              .toUpperCase()
              .slice(0, length),
          )
        }
        onSelect={holdCaret}
        onFocus={() => setFocused(true)}
        onBlur={() => setFocused(false)}
      />
    </div>
  );
};
