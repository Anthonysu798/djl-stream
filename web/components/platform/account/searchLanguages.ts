import { Language, LANGUAGES, languageOf } from '../../../i18n/languages';
import { matchLanguage } from '../../../utils/i18n';

// The way people type a name: without accents, capitals and punctuation.
const plain = (text: string) =>
  text
    .normalize('NFD')
    .replace(/\p{Mn}/gu, '')
    .toLowerCase()
    .replaceAll('ə', 'e')
    .replaceAll('ı', 'i')
    .replace(/[^\p{L}\p{M}\p{N}]+/gu, ' ')
    .trim();

const SEARCHABLE = LANGUAGES.map(language => ({
  language,
  names: [plain(language.name), plain(language.english)],
}));

// Finds languages by either name. Those that begin with the text come first.
export const searchLanguages = (text: string): Language[] => {
  const words = plain(text);
  if (!words) return LANGUAGES;
  const matches = SEARCHABLE.filter(({ names }) => names.some(name => name.includes(words)));
  const begins = ({ names }: (typeof SEARCHABLE)[number]) =>
    names.some(name => name.startsWith(words));
  return [...matches.filter(begins), ...matches.filter(match => !begins(match))].map(
    ({ language }) => language,
  );
};

// The language that is shown, and those of the browser in its order.
export const suggestedLanguages = (current: string, tags: readonly string[]): Language[] =>
  [...new Set([current, ...tags.map(matchLanguage)])].map(languageOf).filter(Boolean);
