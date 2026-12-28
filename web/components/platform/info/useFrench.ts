import { useEffect, useState } from 'react';
import { preferredLanguage, useSelectedLanguage } from '../../../utils/i18n';

type French = typeof import('./legal/fr');

let loaded: French | undefined;

const load = async (): Promise<French | null> => {
  try {
    loaded = loaded ?? (await import('./legal/fr'));
    return loaded;
  } catch (e) {
    console.error('unable to load the French legal documents', e);
    return null;
  }
};

// The legal documents in French while the site is in French. Undefined for every
// other language and until they are there, and null when they can't be fetched.
export const useFrench = (): French | null | undefined => {
  const { lang } = useSelectedLanguage();
  const [french, setFrench] = useState<French | null | undefined>(loaded);

  useEffect(() => {
    // The site starts in English and fetches its language. Asking for both at the
    // same time keeps the text from changing later than the rest of the page.
    if (lang !== 'fr' && preferredLanguage() !== 'fr') return undefined;
    let isShown = true;
    load().then(texts => {
      if (isShown) setFrench(texts);
    });
    return () => {
      isShown = false;
    };
  }, [lang]);

  return lang === 'fr' ? french : undefined;
};
