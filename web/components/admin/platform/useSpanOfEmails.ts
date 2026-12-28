import { formatTimeSpan } from '../../../utils/format';
import { useSelectedLanguage } from '../../../utils/i18n';

// The most that the server sends, see services/announcements/service.go.
export const MOST_PER_HOUR = 3600;

// About how long so many emails take, in words.
export const useSpanOfEmails = () => {
  const { lang } = useSelectedLanguage();
  return (emails: number, perHour: number): string => {
    const minutes = Math.max(1, Math.ceil((emails / perHour) * 60));
    if (minutes < 90) return formatTimeSpan(minutes, 'minute', lang);
    const hours = Math.ceil(minutes / 60);
    if (hours < 48) return formatTimeSpan(hours, 'hour', lang);
    return formatTimeSpan(Math.ceil(hours / 24), 'day', lang);
  };
};
