import { FC, memo, useEffect, useMemo, useRef, useState } from 'react';
import Picker from '@emoji-mart/react';
import data from '@emoji-mart/data';
import { useSelectedLanguage } from '../../../utils/i18n';
import { PickerLoading } from './PickerLoading';

export type EmojiPickerProps = {
  onEmojiSelect: (emoji) => void;
  customEmoji: any[];
  // The picker stays mounted while its panel is closed.
  open?: boolean;
};

// The picker brings its own words, but only in these languages, and would load
// them from another server. English is a part of it.
const WORDS = 'ar be cs de es fa fi fr hi it ja ko nl pl pt ru tr uk vi zh-Hans'.split(' ');

const wordsFor = (lang: string) =>
  WORDS.find(known => known === lang) ?? WORDS.find(known => known === lang.split('-')[0]);

const loadWords = async (language: string): Promise<object> => {
  const file = language === 'zh-Hans' ? 'zh' : language;
  return (await import(`@emoji-mart/data/i18n/${file}.json`)).default;
};

// Emoji Mart renders into a shadow root, which custom properties cross but
// stylesheets do not. The first rule keeps SVG emoji with only a viewBox from
// collapsing; 24px is the default size.
const PICKER_CSS = `
  .emoji-mart-emoji { width: 24px; }
  :host {
    width: 100%;
    height: 100%;
    min-height: 0;
    box-shadow: none;
    --border-radius: 0;
    --category-icon-size: 17px;
    --font-family: inherit;
    --font-size: 14px;
    --rgb-accent: 127, 127, 127;
  }
  :host, #root, input, button { color: var(--ui-text); font-family: var(--ui-font); }
  #root {
    background: transparent;
    --color-a: var(--ui-text);
    --color-b: var(--ui-text-2);
    --color-c: var(--ui-text-3);
    --em-color-border: var(--ui-wash-strong);
    --em-color-border-over: var(--ui-line-strong);
  }
  #nav button[aria-selected] { color: var(--ui-text); }
  #nav .bar { height: 2px; background: var(--ui-text); }
  .search input[type="search"] { background: var(--ui-wash-strong); border-radius: 999px; }
  .search input[type="search"]:focus {
    background: var(--ui-wash);
    box-shadow: inset 0 0 0 1px var(--ui-line-strong);
  }
  .search .icon { color: var(--ui-text-3); }
  .sticky { background: var(--ui-overlay); backdrop-filter: none; font-size: 13px; }
  .scroll { padding-right: 10px; scrollbar-width: thin; scrollbar-color: var(--ui-line-strong) transparent; }
  .menu { background: var(--ui-overlay); border: 1px solid var(--ui-line); }
  button:focus-visible { outline: 2px solid var(--ui-action); outline-offset: -2px; }
`;

// On touch the search field would raise the keyboard over the emoji. And somebody
// who went on writing while the picker was loading keeps the caret.
const takesFocus = () =>
  (window.matchMedia?.('(hover: hover)').matches ?? false) &&
  !(document.activeElement as HTMLElement)?.isContentEditable;

type PickerViewProps = Omit<EmojiPickerProps, 'open'> & { words: object | null };

// Emoji Mart rebuilds itself on every render, so it only gets the ones that
// change what it shows.
const PickerView: FC<PickerViewProps> = memo(({ onEmojiSelect, customEmoji, words }) => {
  const custom = useMemo(
    () => [
      {
        id: 'custom',
        emojis: customEmoji.map(emoji => ({
          id: emoji.name,
          name: emoji.name,
          skins: [{ src: emoji.url }],
        })),
      },
    ],
    [customEmoji],
  );

  useEffect(() => {
    const shadow = document.querySelector('em-emoji-picker').shadowRoot;
    const pickerStyles = new CSSStyleSheet();
    pickerStyles.replaceSync(PICKER_CSS);
    shadow.adoptedStyleSheets = [pickerStyles];
  }, []);

  return (
    <Picker
      data={data}
      custom={custom}
      i18n={words ?? undefined}
      onEmojiSelect={onEmojiSelect}
      dynamicWidth
      theme="dark"
      autoFocus={takesFocus()}
      previewPosition="none"
      skinTonePosition="search"
    />
  );
});

export const EmojiPicker: FC<EmojiPickerProps> = ({ open = true, onEmojiSelect, customEmoji }) => {
  const wasOpen = useRef(open);
  const { lang } = useSelectedLanguage();
  const language = wordsFor(lang ?? 'en');
  const [words, setWords] = useState<object | null>(language ? undefined : null);

  useEffect(() => {
    if (!language) return;
    loadWords(language).then(setWords, () => setWords(null));
  }, [language]);

  // Reopening goes back to the search field.
  useEffect(() => {
    if (open && !wasOpen.current && takesFocus()) {
      const search = document
        .querySelector('em-emoji-picker')
        ?.shadowRoot?.querySelector<HTMLInputElement>('input[type="search"]');
      search?.focus({ preventScroll: true });
    }
    wasOpen.current = open;
  }, [open]);

  if (words === undefined) return <PickerLoading />;
  return <PickerView onEmojiSelect={onEmojiSelect} customEmoji={customEmoji} words={words} />;
};
