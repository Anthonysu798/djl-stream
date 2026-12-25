import {
  FC,
  KeyboardEvent,
  PointerEvent,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from 'react';
import cn from 'classnames';
import styles from './CodeInput.module.scss';

export type CodeInputProps = {
  id?: string;
  'aria-label'?: string;
  'aria-describedby'?: string;
  'aria-invalid'?: true;
  value: string;
  onChange: (value: string) => void;
  // Called when the last digit is there.
  onComplete?: (code: string) => void;
  // While the code is checked. The focus stays.
  readOnly?: boolean;
};

export const CODE_LENGTH = 6;
const BOXES = Array.from({ length: CODE_LENGTH }, (_, index) => index);

// Keyboards for Arabic, Persian and others have digits of their own.
const DIGIT_ZEROS = [0x660, 0x6f0, 0x966, 0x9e6, 0xe50, 0xff10];

const digitsIn = (text: string) =>
  Array.from(text)
    .map(letter => {
      const code = letter.codePointAt(0);
      const zero = DIGIT_ZEROS.find(start => code >= start && code < start + 10);
      return zero === undefined ? letter : String(code - zero);
    })
    .join('')
    .replace(/\D/g, '')
    .slice(0, CODE_LENGTH);

// Six boxes drawn below one real field, so that pasting, codes suggested by the
// phone and screen readers work as in any other field. The digit in the marked
// box is selected, and typing replaces it.
export const CodeInput: FC<CodeInputProps> = ({
  value,
  onChange,
  onComplete,
  readOnly = false,
  ...control
}) => {
  const input = useRef<HTMLInputElement>(null);
  const [marked, setMarked] = useState(0);
  const [hasFocus, setHasFocus] = useState(false);
  const caret = useRef<number | null>(null);

  const mark = (index: number) => {
    const at = Math.max(0, Math.min(index, value.length, CODE_LENGTH - 1));
    input.current.setSelectionRange(at, Math.min(at + 1, value.length));
    setMarked(at);
  };

  // After typing the next box is marked, once the new digits are drawn.
  useLayoutEffect(() => {
    if (caret.current === null) return;
    mark(caret.current);
    caret.current = null;
  });

  // Typing starts over after a wrong code.
  const isInvalid = Boolean(control['aria-invalid']);
  useEffect(() => {
    if (!isInvalid || input.current.value.length < CODE_LENGTH) return;
    input.current.setSelectionRange(0, CODE_LENGTH);
    setMarked(0);
  }, [isInvalid]);

  const change = (text: string, position: number) => {
    const next = digitsIn(text);
    caret.current = digitsIn(text.slice(0, position)).length;
    onChange(next);
    // Renders again when a letter was typed and nothing changed.
    setMarked(caret.current);
    if (next.length === CODE_LENGTH && next !== value) onComplete?.(next);
  };

  const onKeyDown = (event: KeyboardEvent) => {
    if (event.shiftKey || event.metaKey || event.ctrlKey || event.altKey) return;
    const target = {
      ArrowLeft: marked - 1,
      ArrowRight: marked + 1,
      Home: 0,
      End: CODE_LENGTH,
    }[event.key];
    if (target === undefined) return;
    event.preventDefault();
    mark(target);
  };

  const onPointerUp = (event: PointerEvent) => {
    const { left, width } = input.current.getBoundingClientRect();
    mark(Math.floor(((event.clientX - left) / width) * CODE_LENGTH));
  };

  return (
    // Numbers run from left to right in every language.
    <div className={styles.root} dir="ltr" data-invalid={control['aria-invalid']}>
      <input
        {...control}
        ref={input}
        type="text"
        name="code"
        inputMode="numeric"
        autoComplete="one-time-code"
        className={styles.input}
        readOnly={readOnly}
        value={value}
        onChange={event => change(event.target.value, event.target.selectionStart)}
        onKeyDown={onKeyDown}
        onPointerUp={onPointerUp}
        onFocus={() => {
          setHasFocus(true);
          if (!isInvalid) mark(value.length);
        }}
        onBlur={() => setHasFocus(false)}
      />
      {BOXES.map(index => (
        <span
          key={index}
          aria-hidden="true"
          className={cn(styles.box, hasFocus && index === marked && styles.marked)}
        >
          {value[index]}
        </span>
      ))}
    </div>
  );
};
