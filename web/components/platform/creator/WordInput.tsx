import { ClipboardEvent, FC, KeyboardEvent, useEffect, useRef, useState } from 'react';
import { Cancel01Icon } from '@hugeicons/core-free-icons';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { Icon } from '../../ui/Icon/Icon';
import { useNumbers } from '../useNumbers';
import { addWords } from './addWords';
import styles from './WordInput.module.scss';

const { Creator } = Localization.Platform;

// From here on the list can be longer than its box, which would scroll the
// field to type in out of sight. It gets a line of its own that stays.
const MANY = 8;

export type WordInputProps = {
  // The id of the field, for its label.
  id: string;
  words: string[];
  maxWords: number;
  maxLength: number;
  onChange: (words: string[]) => void;
  'aria-describedby'?: string;
};

// A list of short words or phrases. Enter and commas end one, and pasting takes
// many at once.
export const WordInput: FC<WordInputProps> = ({
  id,
  words,
  maxWords,
  maxLength,
  onChange,
  'aria-describedby': describedBy,
}) => {
  const { t } = useTranslation();
  const numbers = useNumbers();
  const [text, setText] = useState('');
  const [problem, setProblem] = useState('');
  const input = useRef<HTMLInputElement>(null);
  const box = useRef<HTMLDivElement>(null);
  const problemId = `${id}-problem`;

  // Shows the word that was just added, at the end of a long list.
  const before = useRef(words.length);
  useEffect(() => {
    if (words.length > before.current) box.current.scrollTop = box.current.scrollHeight;
    before.current = words.length;
  }, [words.length]);

  const add = (typed: string) => {
    const result = addWords(words, typed, { maxWords, maxLength });
    if (result.words.length !== words.length) onChange(result.words);
    if (result.tooLong) {
      setProblem(
        t(Creator.wordTooLong, { name: result.tooLong, max: numbers.exact(maxLength) }) as string,
      );
    } else if (result.isFull) {
      setProblem(t(Creator.wordsFull, { max: numbers.exact(maxWords) }) as string);
    } else {
      setProblem('');
    }
    // What did not fit stays, so that it can be shortened.
    setText(result.tooLong ?? '');
  };

  const onKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
    // Enter also ends a word in Japanese or Chinese, before it is a word.
    if (event.nativeEvent.isComposing) return;
    if (event.key === 'Enter' || event.key === ',') {
      event.preventDefault();
      if (text.trim()) add(text);
    } else if (event.key === 'Backspace' && !text && !event.repeat && words.length > 0) {
      // Held down, it empties the field and stops there.
      onChange(words.slice(0, -1));
      setProblem('');
    }
  };

  const onPaste = (event: ClipboardEvent<HTMLInputElement>) => {
    const pasted = event.clipboardData.getData('text');
    if (!/[,;\n]/.test(pasted)) return;
    event.preventDefault();
    add(text + pasted);
  };

  const remove = (word: string) => {
    onChange(words.filter(other => other !== word));
    setProblem('');
    input.current?.focus();
  };

  return (
    <>
      <div
        ref={box}
        className={styles.box}
        data-invalid={!!problem || undefined}
        data-many={words.length >= MANY || undefined}
      >
        {words.length > 0 && (
          <ul className={styles.words}>
            {words.map(word => (
              <li key={word}>
                <span dir="auto">{word}</span>
                <button
                  type="button"
                  aria-label={`${t(Creator.remove)}: ${word}`}
                  onClick={() => remove(word)}
                >
                  <Icon icon={Cancel01Icon} size={14} />
                </button>
              </li>
            ))}
          </ul>
        )}
        <input
          ref={input}
          id={id}
          dir="auto"
          value={text}
          autoComplete="off"
          enterKeyHint="done"
          aria-invalid={!!problem || undefined}
          aria-describedby={problem ? problemId : describedBy}
          onChange={event => setText(event.target.value)}
          onKeyDown={onKeyDown}
          onPaste={onPaste}
          onBlur={() => text.trim() && add(text)}
        />
      </div>
      {problem && (
        <div id={problemId} className={styles.problem} role="alert">
          {problem}
        </div>
      )}
    </>
  );
};
