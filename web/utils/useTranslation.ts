import { useMemo } from 'react';
import { textDirection } from './format';
import { useTranslation as useMarkupTranslation } from './i18n';

// Private-use characters, so a marker can never meet real text.
const OPEN = '\uE000';
const CLOSE = '\uE001';
const MARKER = new RegExp(`${OPEN}(\\d+)${CLOSE}`, 'g');

// Keeps a name or an address in one piece within a text that runs the other way.
// Nothing else has letters of the Latin script there.
const isolateLatin = (value: string) =>
  /^[^\u2066-\u2068]*\p{Script=Latin}/u.test(value) ? `\u2068${value}\u2069` : value;

// utils/i18n escapes every variable for HTML, because translations may hold
// markup. Text that React renders is escaped again there, so a name like
// "Tom & Jerry" would show its HTML codes. This hook returns plain text.
//
// Never put its result in dangerouslySetInnerHTML: use the Translation
// component for text with markup.
export const useTranslation = () => {
  const { lang, t: translate } = useMarkupTranslation();
  const isMirrored = textDirection(lang) === 'rtl';

  return useMemo(
    () => ({
      t: (key: string, vars?: Record<string, any>): any => {
        if (!vars) return translate(key);
        const values: string[] = [];
        const marked = Object.fromEntries(
          Object.entries(vars).map(([name, value]) => {
            if (typeof value !== 'string') return [name, value];
            values.push(isMirrored ? isolateLatin(value) : value);
            return [name, `${OPEN}${values.length - 1}${CLOSE}`];
          }),
        );
        const text = translate(key, marked);
        return typeof text === 'string' ? text.replace(MARKER, (_, i) => values[Number(i)]) : text;
      },
    }),
    [translate, isMirrored],
  );
};
