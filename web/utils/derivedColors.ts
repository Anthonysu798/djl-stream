import { readableTextColor } from './readableTextColor';

const PAGE = 'theme-color-background-main';
const TEXT = 'theme-color-components-text-on-light';
const PANEL = 'theme-color-components-content-background';
const HEADER = 'theme-color-background-header';
const HEADER_TEXT = 'theme-color-components-text-on-dark';
const CHAT = 'theme-color-components-chat-background';
const CHAT_TEXT = 'theme-color-components-chat-text';
const STATUS_TEXT = 'theme-color-components-video-status-bar-foreground';
const ACTION = 'theme-color-action';

// Colors that follow from the ones a streamer picked, so that changing one
// never leaves its partner unreadable. This also covers servers whose saved
// colors were chosen against the older, light default theme. Values they set themselves win over
// these. The panel mix matches style-definitions/tokens/color/default-theme.yaml.
export const derivedColors = (
  picked: Record<string, string>,
  defaults: Record<string, string> = {},
): Record<string, string> => {
  const derived: Record<string, string> = {};
  const pairText = (ground: string | undefined, name: string) => {
    const color = ground && !picked[name] && readableTextColor(ground);
    if (color) derived[name] = color;
  };
  // Only the panel was picked: the page follows it, since both share one text.
  if (picked[PANEL] && !picked[PAGE] && !picked[TEXT]) derived[PAGE] = picked[PANEL];
  pairText(picked[PANEL] || picked[PAGE], TEXT);
  // The status line sits straight on the page.
  if (derived[TEXT] || picked[TEXT]) derived[STATUS_TEXT] = picked[TEXT] || derived[TEXT];
  pairText(picked[HEADER], HEADER_TEXT);
  pairText(picked[CHAT], CHAT_TEXT);

  const page = picked[PAGE] || defaults[PAGE];
  const text = picked[TEXT] || derived[TEXT] || defaults[TEXT];
  if (!picked[PANEL] && (picked[PAGE] || picked[TEXT]) && page && text) {
    derived[PANEL] = `color-mix(in oklab, ${page}, ${text} 4%)`;
  }
  if (picked[ACTION]) {
    derived['theme-color-components-primary-button-border'] = picked[ACTION];
    const label = readableTextColor(picked[ACTION]);
    if (label) derived['theme-color-components-primary-button-text'] = label;
  }
  return derived;
};
