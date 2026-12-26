import { useMemo } from 'react';
import { useSelectedLanguage } from '../../utils/i18n';
import { intlLocale } from '../../utils/format';

// Numbers the way the language of the visitor writes them.
export const useNumbers = () => {
  const { lang } = useSelectedLanguage();
  return useMemo(() => {
    const locale = intlLocale(lang);
    const exact = new Intl.NumberFormat(locale);
    const short = new Intl.NumberFormat(locale, { notation: 'compact', maximumFractionDigits: 1 });
    return {
      exact: (value: number) => exact.format(value),
      // 15.6K, for viewers and followers.
      short: (value: number) => short.format(value),
    };
  }, [lang]);
};
