import { useEffect, useState } from 'react';
import { preferredLanguage, useSelectedLanguage } from '../../../utils/i18n';

type French = typeof import('./legal/fr');

let loaded: French | undefined;

const load = async (): Promise<French | undefined> => {
  try {
    loaded = loaded ?? (await import('./legal/fr'));
    return loaded;
  } catch (e) {
    console.error('unable to load the French legal documents', e);
    return undefined;
  }
};

// The legal documents in French while the site is in French. There are none for
// every other language, until they are there, and when they can't be fetched.
export const useFrench = (): { french?: French; hasFailed: boolean } => {
  const { lang } = useSelectedLanguage();
  const [french, setFrench] = useState<French | undefined>(loaded);
  const [hasFailed, setHasFailed] = useState(false);

  useEffect(() => {
    // The site starts in English and fetches its language. Asking for both at the
    // same time keeps the text from changing later than the rest of the page.
    if (lang !== 'fr' && preferredLanguage() !== 'fr') return undefined;
    let isShown = true;
    load().then(texts => {
      if (!isShown) return;
      setFrench(texts);
      setHasFailed(!texts);
    });
    return () => {
      isShown = false;
    };
  }, [lang]);

  return lang === 'fr' ? { french, hasFailed } : { hasFailed: false };
};
