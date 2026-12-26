import { readFileSync, existsSync } from 'fs';
import { join } from 'path';
import { LANGUAGES } from '../i18n/languages';
import { formatTimeAgo, formatTimeSpan, setTimeWords, type TimeWords } from '../utils/format';

const fileOf = (code: string) => join(__dirname, '..', 'i18n', code, 'time.json');
const wordsOf = (code: string): TimeWords => JSON.parse(readFileSync(fileOf(code), 'utf8'));
const own = LANGUAGES.filter(({ ownTime }) => ownTime).map(({ code }) => code);

const NOW = Date.parse('2026-06-15T12:00:00Z');
const hoursAgo = (hours: number) => new Date(NOW - hours * 3600 * 1000);

describe('words for time', () => {
  test.each(own)('%s has all of them, and a place for the number', code => {
    const words = wordsOf(code);
    expect(Object.keys(words.ago)).toEqual(['minute', 'hour', 'day', 'week', 'month', 'year']);
    expect(Object.keys(words.span)).toEqual(['second', 'minute', 'hour', 'day']);
    [...Object.values(words.ago), ...Object.values(words.span)].forEach(([usual]) => {
      expect(usual).toContain('{n}');
      // What a browser writes that has no words: "-2 h" and "5 min".
      expect(usual).not.toMatch(/(^|\s)[-−]\{n\}|^\{n\} (s|min|h|d|w|m|y)$/);
    });
  });

  it('come only with the languages that ask for them', () => {
    const others = LANGUAGES.filter(({ ownTime }) => !ownTime).map(({ code }) => code);
    expect(others.filter(code => existsSync(fileOf(code)))).toEqual([]);
  });

  it('follow the number', () => {
    setTimeWords('be', wordsOf('be'));
    expect(formatTimeAgo(hoursAgo(1), 'be', NOW)).toBe('1 гадзіну таму');
    expect(formatTimeAgo(hoursAgo(3), 'be', NOW)).toBe('3 гадзіны таму');
    expect(formatTimeAgo(hoursAgo(5), 'be', NOW)).toBe('5 гадзін таму');
    expect(formatTimeSpan(5, 'minute', 'be', 'short')).toBe('5 хвілін');
  });

  it('come from the browser for all others', () => {
    expect(formatTimeAgo(hoursAgo(2), 'en', NOW)).toBe('2 hours ago');
    expect(formatTimeAgo(hoursAgo(2), 'de', NOW)).toBe('vor 2 Stunden');
    expect(formatTimeSpan(10, 'minute', 'en')).toBe('10 minutes');
    expect(formatTimeSpan(5, 'minute', 'en', 'short')).toBe('5 min');
  });
});
