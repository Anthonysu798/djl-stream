import { LANGUAGES } from '../../../../i18n/languages';
import { intlLocale, languageTag } from '../../../../utils/format';

// Without capitals and accents, which people leave out when they search.
export const searchable = (text: string) =>
  text
    .normalize('NFD')
    .replace(/\p{Mn}/gu, '')
    .toLowerCase()
    .trim();

// Every language in its own words. They are also found by their English name and by
// the one in the language of the visitor.
export const languageOptions = (lang: string) => {
  const names = new Intl.DisplayNames(intlLocale(lang), { type: 'language', fallback: 'none' });
  return LANGUAGES.map(({ code, name, english }) => ({
    value: code,
    label: name,
    search: searchable([name, english, names.of(languageTag(code))].join(' ')),
  }));
};
