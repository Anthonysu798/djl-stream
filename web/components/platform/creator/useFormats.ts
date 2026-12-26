import { useMemo } from 'react';
import { formatTimeAgo, formatTimeSpan, intlLocale } from '../../../utils/format';
import { useSelectedLanguage } from '../../../utils/i18n';

const MINUTES = { day: 1440, hour: 60, minute: 1 } as const;
const SPANS = ['day', 'hour', 'minute'] as const;

// Dates, lengths and measures the way the language of the visitor writes them.
export const useFormats = () => {
  const { lang } = useSelectedLanguage();
  return useMemo(() => {
    const locale = intlLocale(lang);
    const date = new Intl.DateTimeFormat(locale, { dateStyle: 'medium' });
    const dateTime = new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short' });
    const utcDay = new Intl.DateTimeFormat(locale, {
      month: 'short',
      day: 'numeric',
      timeZone: 'UTC',
    });
    const list = new Intl.ListFormat(locale, { type: 'unit', style: 'narrow' });
    const kilobits = new Intl.NumberFormat(locale, { style: 'unit', unit: 'kilobit-per-second' });

    return {
      date: (value: string) => date.format(new Date(value)),
      dateTime: (value: string | Date) => dateTime.format(new Date(value)),
      // The day of a statistic, which is in UTC whatever the visitor's clock says.
      day: (value: string) => utcDay.format(new Date(value)),
      ago: (value: string) => formatTimeAgo(value, lang),
      bitrate: (value: number) => kilobits.format(value),
      seconds: (value: number) => formatTimeSpan(value, 'second', lang, 'short'),
      // "21 hr 5 min".
      minutes: (total: number) => {
        const hours = Math.floor(total / 60);
        const rest = Math.round(total % 60);
        return list.format([
          ...(hours > 0 ? [formatTimeSpan(hours, 'hour', lang, 'short')] : []),
          ...(rest > 0 || hours === 0 ? [formatTimeSpan(rest, 'minute', lang, 'short')] : []),
        ]);
      },
      // A length that is a round number of something: "10 minutes", "1 day".
      span: (total: number) => {
        const unit = SPANS.find(name => total % MINUTES[name] === 0);
        return formatTimeSpan(total / MINUTES[unit], unit, lang);
      },
      secondsLong: (value: number) =>
        value % 60 === 0
          ? formatTimeSpan(value / 60, 'minute', lang)
          : formatTimeSpan(value, 'second', lang),
    };
  }, [lang]);
};
