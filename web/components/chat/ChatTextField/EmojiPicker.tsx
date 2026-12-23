import { FC, memo, useEffect, useMemo, useRef } from 'react';
import Picker from '@emoji-mart/react';
import data from '@emoji-mart/data';

export type EmojiPickerProps = {
  onEmojiSelect: (emoji) => void;
  customEmoji: any[];
  // The picker stays mounted while its panel is closed.
  open?: boolean;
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

const canHover = () => window.matchMedia?.('(hover: hover)').matches ?? false;

// Emoji Mart rebuilds itself on every render, so it only gets the ones that
// change what it shows.
const PickerView: FC<Omit<EmojiPickerProps, 'open'>> = memo(({ onEmojiSelect, customEmoji }) => {
  const custom = useMemo(
    () => [
      {
        id: 'custom',
        name: 'Custom',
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
      onEmojiSelect={onEmojiSelect}
      dynamicWidth
      theme="dark"
      autoFocus={canHover()}
      previewPosition="none"
      skinTonePosition="search"
    />
  );
});

export const EmojiPicker: FC<EmojiPickerProps> = ({ open = true, onEmojiSelect, customEmoji }) => {
  const wasOpen = useRef(open);

  // Reopening goes back to the search field, except on touch where that would
  // raise the keyboard over the emoji.
  useEffect(() => {
    if (open && !wasOpen.current && canHover()) {
      const search = document
        .querySelector('em-emoji-picker')
        ?.shadowRoot?.querySelector<HTMLInputElement>('input[type="search"]');
      search?.focus({ preventScroll: true });
    }
    wasOpen.current = open;
  }, [open]);

  return <PickerView onEmojiSelect={onEmojiSelect} customEmoji={customEmoji} />;
};
