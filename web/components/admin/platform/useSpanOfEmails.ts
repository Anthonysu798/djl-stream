import { formatTimeSpan } from '../../../utils/format';
import { useSelectedLanguage } from '../../../utils/i18n';

// The most that the server sends, see services/announcements/service.go.
export const MOST_PER_HOUR = 3600;
export const MOST_PER_DAY = 100_000;

export type Pace = { perHour: number; perDay: number };

// About how long so many emails take, in words.
export const useSpanOfEmails = () => {
  const { lang } = useSelectedLanguage();
  return (emails: number, { perHour, perDay }: Pace): string => {
    const inOneDay = Math.min(perDay, perHour * 24);
    if (emails > inOneDay) return formatTimeSpan(Math.ceil(emails / inOneDay), 'day', lang);
    const minutes = Math.max(1, Math.ceil((emails / perHour) * 60));
    if (minutes < 90) return formatTimeSpan(minutes, 'minute', lang);
    return formatTimeSpan(Math.ceil(minutes / 60), 'hour', lang);
  };
};
