import { useMemo } from 'react';
import { useTranslation as useExportTranslation } from 'next-export-i18n';

// Private-use characters, so a marker can never meet real text.
const OPEN = '\uE000';
const CLOSE = '\uE001';
const MARKER = new RegExp(`${OPEN}(\\d+)${CLOSE}`, 'g');

// next-export-i18n escapes every variable for HTML, because translations may
// hold markup. Text that React renders is escaped again there, so a name like
// "Tom & Jerry" would show its HTML codes. This hook returns plain text.
//
// Never put its result in dangerouslySetInnerHTML: use the Translation
// component for text with markup.
export const useTranslation = () => {
  const { t: translate } = useExportTranslation();

  return useMemo(
    () => ({
      t: (key: string, vars?: Record<string, any>): any => {
        if (!vars) return translate(key);
        const values: string[] = [];
        const marked = Object.fromEntries(
          Object.entries(vars).map(([name, value]) => {
            if (typeof value !== 'string') return [name, value];
            values.push(value);
            return [name, `${OPEN}${values.length - 1}${CLOSE}`];
          }),
        );
        const text = translate(key, marked);
        return typeof text === 'string' ? text.replace(MARKER, (_, i) => values[Number(i)]) : text;
      },
    }),
    [translate],
  );
};
