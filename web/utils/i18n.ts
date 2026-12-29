import { useMemo, useSyncExternalStore } from 'react';
import english from '../i18n/en/translation.json';
import { languageOf } from '../i18n/languages';
import { setTimeWords, textDirection, type TimeWords } from './format';

export interface Catalog {
  [key: string]: string | Catalog;
}

// The choice of the visitor. Also read by public/ui-boot.js.
export const LANGUAGE_STORAGE_KEY = 'djl-language';

const DEFAULT_LANGUAGE = 'en';

type State = { lang: string; catalog: Catalog };

// Only English is part of the page. The other languages are fetched when needed,
// one small file each.
const bundled: State = { lang: DEFAULT_LANGUAGE, catalog: english as Catalog };

let state = bundled;
const loaded: Record<string, Catalog> = { [DEFAULT_LANGUAGE]: bundled.catalog };
const listeners = new Set<() => void>();

const subscribe = (listener: () => void) => {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
};

const publish = (next: State) => {
  state = next;
  listeners.forEach(listener => listener());
};

// Keeps an English text in one piece on a page that runs the other way. Its full
// stop would stand at the wrong end.
const isolateEnglish = (text: string) => `\u2066${text}\u2069`;

// Fills what a language has no text for with the English one.
export const withFallbackTranslations = (
  catalog: Catalog,
  fallback: Catalog,
  mark = (text: string) => text,
): Catalog => {
  const merged = { ...catalog };
  Object.entries(fallback).forEach(([key, fallbackValue]) => {
    const value = merged[key];
    if (typeof fallbackValue === 'string') {
      if (typeof value !== 'string' || value.trim() === '') {
        merged[key] = mark(fallbackValue);
      }
      return;
    }

    merged[key] = withFallbackTranslations(
      typeof value === 'object' ? value : {},
      fallbackValue,
      mark,
    );
  });
  return merged;
};

// Finds the closest language there is for a tag like "de-AT" or "zh-HK".
export const matchLanguage = (tag: string | null | undefined): string | null => {
  if (!tag) return null;
  let locale: Intl.Locale;
  try {
    locale = new Intl.Locale(tag);
  } catch {
    return null;
  }
  const { language, script, region } = locale.maximize();
  if (language === 'zh') return script === 'Hant' ? 'zh' : 'zh-Hans';
  if (language === 'nb' || language === 'nn') return 'no';
  if (language === 'tl') return 'fil';
  if (language === 'pt' && locale.region === 'BR') return 'pt-BR';
  if (language === 'es' && region !== 'ES') return 'es-419';
  return languageOf(tag)?.code ?? languageOf(language)?.code ?? null;
};

const storedLanguage = () => {
  try {
    return window.localStorage.getItem(LANGUAGE_STORAGE_KEY);
  } catch {
    return null;
  }
};

// Which language to start in: the address wins, then the choice made here
// before, then the languages of the browser in their order.
export const preferredLanguage = (): string => {
  const asked = [new URLSearchParams(window.location.search).get('lang'), storedLanguage()];
  // Our own codes go first: "zh" is Traditional Chinese here, but Simplified
  // when a browser says it.
  const exact = asked.map(code => languageOf(code)?.code).find(Boolean);
  if (exact) return exact;
  const tags = [...asked, ...(window.navigator.languages ?? [window.navigator.language])];
  return tags.map(matchLanguage).find(Boolean) ?? DEFAULT_LANGUAGE;
};

let latest = 0;

// Whether the language of the visitor has been settled, one way or another. Until
// then public/ui-boot.js keeps the page in the direction it is going to have.
let isSettled = false;

const settle = () => {
  if (isSettled) return;
  isSettled = true;
  delete document.documentElement.dataset.languagePending;
  listeners.forEach(listener => listener());
};

const loadTimeWords = async (code: string) => {
  if (!languageOf(code)?.ownTime) return;
  try {
    const file = await import(`../i18n/${code}/time.json`);
    setTimeWords(code, (file.default ?? file) as TimeWords);
  } catch (e) {
    // The browser writes the times then, in English at worst.
    console.error(`unable to load the '${code}' words for time`, e);
  }
};

// Shows the site in a language, and tells whether it does. Everything stays as it
// is until the texts are there, and also when they can't be fetched or something
// else was chosen in the meantime.
export const showLanguage = async (code: string): Promise<boolean> => {
  latest += 1;
  const mine = latest;
  if (!loaded[code]) {
    if (!languageOf(code)) {
      settle();
      return false;
    }
    try {
      const [file] = await Promise.all([
        import(`../i18n/${code}/translation.json`),
        loadTimeWords(code),
      ]);
      loaded[code] = withFallbackTranslations(
        (file.default ?? file) as Catalog,
        bundled.catalog,
        textDirection(code) === 'rtl' ? isolateEnglish : undefined,
      );
    } catch (e) {
      console.error(`unable to load the '${code}' translation catalog`, e);
      settle();
      return false;
    }
  }
  // A later choice was made while this one was loading.
  if (mine !== latest) return false;
  if (state.lang !== code) publish({ lang: code, catalog: loaded[code] });
  settle();
  return true;
};

// Shows the site in a language and remembers it on this device.
export const chooseLanguage = async (code: string): Promise<boolean> => {
  const shown = await showLanguage(code);
  if (shown) {
    try {
      window.localStorage.setItem(LANGUAGE_STORAGE_KEY, code);
    } catch {
      // The choice still applies for this visit when storage is blocked.
    }
  }
  return shown;
};

const HTML_CODES: Record<string, string> = {
  '&': '&amp;',
  '<': '&lt;',
  '>': '&gt;',
  '"': '&quot;',
  "'": '&#39;',
  '/': '&#x2F;',
  '`': '&#x60;',
  '=': '&#x3D;',
};

const escapeHtml = (value: unknown) =>
  String(value).replace(/[&<>"'`=/]/g, character => HTML_CODES[character]);

const lookUp = (catalog: Catalog, key: string) =>
  key
    .split('.')
    .reduce<string | Catalog | undefined>(
      (found, part) => (typeof found === 'object' ? found[part] : undefined),
      catalog,
    );

// Returns the text for a key, or the key when there is none. Values are escaped,
// because texts can hold markup.
export const translate = (catalog: Catalog, key: string, vars?: Record<string, any>): any => {
  const found = lookUp(catalog, key) || key;
  if (typeof found !== 'string') return found;
  return found.replace(/{{\s*([\w.-]+)\s*}}/g, (_, name) => escapeHtml(vars?.[name] ?? ''));
};

const useLanguageState = () =>
  useSyncExternalStore(
    subscribe,
    () => state,
    () => bundled,
  );

// For what is written outside of a component.
export const currentLanguage = () => state.lang;

export const useSelectedLanguage = () => ({ lang: useLanguageState().lang });

export const useLanguageSettled = () =>
  useSyncExternalStore(
    subscribe,
    () => isSettled,
    () => false,
  );

// For the Translation component and utils/useTranslation. Everything else uses
// one of those two.
export const useTranslation = () => {
  const { catalog, lang } = useLanguageState();
  return useMemo(
    () => ({
      lang,
      t: (key: string, vars?: Record<string, any>) => translate(catalog, key, vars),
    }),
    [catalog, lang],
  );
};
