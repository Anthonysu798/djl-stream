import fs from 'fs';
import path from 'path';
import { formatTimeAgo } from '../utils/format';

const catalog = (lang: string) =>
  JSON.parse(fs.readFileSync(path.join(__dirname, `../i18n/${lang}/translation.json`), 'utf8'))
    .Admin;
const placeholders = (text: string) => text.match(/{{\w+}}/g) ?? [];

describe.each(['ar', 'de', 'es', 'fr', 'it', 'ja', 'nl', 'pl', 'pt', 'zh'])(
  'sign-in and consent pages in %s',
  lang => {
    test.each(['SignIn', 'Authorize'])('%s is complete', section => {
      const english = catalog('en')[section];
      const translated = catalog(lang)[section];
      expect(Object.keys(translated).sort()).toEqual(Object.keys(english).sort());
      Object.entries<string>(english).forEach(([key, text]) => {
        expect(translated[key].trim()).not.toBe('');
        expect([key, placeholders(translated[key])]).toEqual([key, placeholders(text)]);
      });
    });
  },
);

describe('formatTimeAgo', () => {
  const now = Date.parse('2026-01-10T12:00:00Z');
  test.each([
    ['2026-01-10T11:59:50Z', 'en', '1 minute ago'],
    ['2026-01-10T12:00:30Z', 'en', '1 minute ago'],
    ['2026-01-10T09:30:00Z', 'en', '2 hours ago'],
    ['2026-01-07T12:00:00Z', 'de', 'vor 3 Tagen'],
    ['2026-01-10T10:00:00Z', 'zh', '2 小時前'],
  ])('%s in %s', (date, lang, expected) => {
    expect(formatTimeAgo(date, lang, now)).toBe(expected);
  });
});
