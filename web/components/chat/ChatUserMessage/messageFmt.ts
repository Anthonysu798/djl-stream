import { intlLocale } from '../../../utils/format';
import { getDiffInDaysFromNow } from '../../../utils/helpers';

// When something was, the way the language of the site writes it: only
// the time for the last 24 hours.
export function formatTimestamp(sentAt: Date, lang: string) {
  const date = new Date(sentAt);
  if (Number.isNaN(date.getTime())) return '';

  return getDiffInDaysFromNow(date) >= 1
    ? date.toLocaleString(intlLocale(lang), { dateStyle: 'medium', timeStyle: 'short' })
    : date.toLocaleTimeString(intlLocale(lang));
}

export function formatClock(sentAt: Date, lang: string) {
  const date = new Date(sentAt);
  if (Number.isNaN(date.getTime())) return '';
  return date.toLocaleTimeString(intlLocale(lang), { hour: 'numeric', minute: '2-digit' });
}

const MAX_JUMBO_EMOJI = 6;
let pictographs: RegExp;
try {
  // Built at runtime: a literal is a syntax error where \p is unsupported.
  // eslint-disable-next-line prefer-regex-literals
  pictographs = new RegExp(
    '(?:\\p{Extended_Pictographic}|\\p{Regional_Indicator}{2})(?:\\uFE0F|\\u200D|\\p{Emoji_Modifier}|\\p{Extended_Pictographic})*',
    'gu',
  );
} catch {
  pictographs = /$^/g;
}

// A message of only a few emoji is a reaction, and is drawn larger.
export function isOnlyEmoji(body: string): boolean {
  let count = 0;
  const tally = () => {
    count += 1;
    return '';
  };
  const rest = body
    .replace(/<img\b[^>]*\bemoji\b[^>]*>/g, tally)
    .split(/<[^>]+>|&nbsp;/)
    .join('')
    .replace(pictographs, tally)
    .trim();
  return rest === '' && count > 0 && count <= MAX_JUMBO_EMOJI;
}
