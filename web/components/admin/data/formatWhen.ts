import { isThisYear, isToday } from 'date-fns';
import { formatTimeSpan, intlLocale } from '../../../utils/format';
import { currentLanguage } from '../../../utils/i18n';

type Moment = string | number | Date;

// All of these write in the language of the page. It can change while the admin is
// open, and everything that translates its texts is drawn again then.
export const formatMoment = (value: Moment, options: Intl.DateTimeFormatOptions): string =>
  new Intl.DateTimeFormat(intlLocale(currentLanguage()), options).format(new Date(value));

// As much of a date as it takes to place it: the time today, the day this
// year, the full date before that.
export const formatWhen = (value: Moment): string => {
  const date = new Date(value);
  if (isToday(date)) return formatMoment(date, { timeStyle: 'short' });
  if (!isThisYear(date)) return formatMoment(date, { dateStyle: 'medium' });
  return formatMoment(date, { month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit' });
};

// The day alone, like "Jun 25, 2026".
export const formatDateOnly = (value: Moment): string =>
  formatMoment(value, { dateStyle: 'medium' });

// The day and the time, to the second for what has to be exact.
export const formatExactly = (value: Moment, timeStyle: 'short' | 'medium' = 'medium'): string =>
  formatMoment(value, { dateStyle: 'medium', timeStyle });

// How long something has been going on: "5 minutes", "2 days".
export const formatTimeSince = (value: Moment): string => {
  const minutes = Math.max(0, Date.now() - new Date(value).getTime()) / 60_000;
  const lang = currentLanguage();
  if (minutes >= 1440) return formatTimeSpan(Math.floor(minutes / 1440), 'day', lang);
  if (minutes >= 60) return formatTimeSpan(Math.floor(minutes / 60), 'hour', lang);
  return formatTimeSpan(Math.max(1, Math.floor(minutes)), 'minute', lang);
};

export const formatNumber = (value: number, options?: Intl.NumberFormatOptions): string =>
  new Intl.NumberFormat(intlLocale(currentLanguage()), options).format(value);
