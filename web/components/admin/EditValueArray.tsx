import { FC, KeyboardEvent, useRef, useState } from 'react';
import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import { Cancel01Icon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../utils/useTranslation';
import { Localization } from '../../types/localization';
import { StatusState } from '../../utils/input-statuses';
import { Icon } from '../ui/Icon/Icon';
import { FormStatusIndicator } from './FormStatusIndicator';
import { Panel } from './ui/AdminPage';
import { FieldFooter } from './ui/Field';
import styles from './EditValueArray.module.scss';

export type EditStringArrayProps = {
  title: string;
  description?: string;
  placeholder: string;
  maxLength?: number;
  values: string[];
  submitStatus?: StatusState;
  continuousStatusMessage?: StatusState;
  handleDeleteIndex: (index: number) => void;
  handleCreateString: (arg: string) => void;
};

// A list of short values, edited in place: Enter or a comma adds one,
// Backspace in the empty input removes the last.
export const EditValueArray: FC<EditStringArrayProps> = ({
  title,
  description = null,
  placeholder,
  maxLength = 50,
  values,
  handleDeleteIndex,
  handleCreateString,
  submitStatus = null,
  continuousStatusMessage = null,
}) => {
  const { t } = useTranslation();
  const reduceMotion = useReducedMotion();
  const [newStringInput, setNewStringInput] = useState<string>('');
  const input = useRef<HTMLInputElement>(null);

  const submit = () => {
    handleCreateString(newStringInput.trim());
    setNewStringInput('');
  };

  const handleKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
    if (event.nativeEvent.isComposing) return;
    if (event.key === 'Enter' || (event.key === ',' && newStringInput.trim())) {
      event.preventDefault();
      submit();
    } else if (
      event.key === 'Backspace' &&
      // Holding the key to clear the text must not run on into the list.
      !event.repeat &&
      !newStringInput &&
      values?.length
    ) {
      handleDeleteIndex(values.length - 1);
    }
  };

  return (
    <Panel title={title} description={description}>
      {/* eslint-disable-next-line jsx-a11y/no-static-element-interactions, jsx-a11y/click-events-have-key-events */}
      <div
        className={styles.box}
        onClick={event => event.target === event.currentTarget && input.current?.focus()}
      >
        <AnimatePresence initial={false} mode="popLayout">
          {values?.map((value, index) => (
            <motion.span
              key={`${value}-${values.slice(0, index).filter(other => other === value).length}`}
              layout={!reduceMotion}
              className={styles.value}
              initial={{ opacity: 0, scale: 0.9 }}
              animate={{ opacity: 1, scale: 1 }}
              exit={{ opacity: 0, scale: 0.9 }}
              transition={{ duration: reduceMotion ? 0 : 0.18, ease: [0.22, 1, 0.36, 1] }}
            >
              {value}
              <button
                type="button"
                className={styles.remove}
                onClick={() => handleDeleteIndex(index)}
                aria-label={t(Localization.Admin.Form.remove, { name: value })}
              >
                <Icon icon={Cancel01Icon} size={12} />
              </button>
            </motion.span>
          ))}
        </AnimatePresence>
        <input
          ref={input}
          className={styles.input}
          value={newStringInput}
          onChange={event => setNewStringInput(event.target.value)}
          onKeyDown={handleKeyDown}
          maxLength={maxLength}
          placeholder={placeholder}
          aria-label={placeholder}
        />
      </div>
      <FieldFooter open={!!(submitStatus || continuousStatusMessage)}>
        <FormStatusIndicator status={submitStatus || continuousStatusMessage} />
      </FieldFooter>
    </Panel>
  );
};
