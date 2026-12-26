import { FC } from 'react';
import { useTranslation } from '../../../utils/i18n';
import { Localization } from '../../../types/localization';
import styles from './ChatTextField.module.scss';

export type CustomEmoji = {
  name: string;
  url: string;
};

export type EmojiSuggestionsProps = {
  id: string;
  emoji: CustomEmoji[];
  active: number;
  onHover: (index: number) => void;
  onSelect: (emoji: CustomEmoji) => void;
};

// Custom emoji matching the ":name" being typed. Focus stays in the message,
// which points here with aria-activedescendant.
export const EmojiSuggestions: FC<EmojiSuggestionsProps> = ({
  id,
  emoji,
  active,
  onHover,
  onSelect,
}) => {
  const { t } = useTranslation();
  return (
    <div
      id={id}
      className={styles.suggestions}
      role="listbox"
      aria-label={t(Localization.Frontend.Chat.emojiSuggestions)}
    >
      {emoji.map((item, index) => (
        <div
          key={item.name}
          id={`${id}-${index}`}
          role="option"
          tabIndex={-1}
          aria-selected={index === active}
          className={styles.suggestion}
          onPointerMove={() => onHover(index)}
          // The press must not blur the message being written.
          onMouseDown={event => {
            event.preventDefault();
            onSelect(item);
          }}
        >
          <img src={item.url} alt="" width={20} height={20} />
          <span>:{item.name}:</span>
        </div>
      ))}
    </div>
  );
};
