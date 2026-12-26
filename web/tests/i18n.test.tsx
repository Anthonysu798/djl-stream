import fs from 'fs';
import path from 'path';
import { act, render, screen } from '@testing-library/react';
import { LANGUAGES } from '../i18n/languages';
import {
  chooseLanguage,
  LANGUAGE_STORAGE_KEY,
  matchLanguage,
  preferredLanguage,
  showLanguage,
  translate,
  useSelectedLanguage,
  useTranslation,
  withFallbackTranslations,
} from '../utils/i18n';

const KEY = 'Admin.AccessTokens.selectAll';

const readCatalog = (code: string) =>
  JSON.parse(fs.readFileSync(path.join(__dirname, '..', 'i18n', code, 'translation.json'), 'utf8'));

const english = readCatalog('en').Admin.AccessTokens.selectAll;
const german = readCatalog('de').Admin.AccessTokens.selectAll;
const french = readCatalog('fr').Admin.AccessTokens.selectAll;

const setBrowserLanguages = (...languages: string[]) =>
  Object.defineProperty(window.navigator, 'languages', { value: languages, configurable: true });

const Probe = () => {
  const { t } = useTranslation();
  const { lang } = useSelectedLanguage();
  return (
    <p data-testid="probe">
      {lang}: {t(KEY)}
    </p>
  );
};

const shown = () => screen.getByTestId('probe').textContent;

beforeEach(async () => {
  window.localStorage.clear();
  window.history.replaceState(null, '', '/');
  await act(async () => {
    await showLanguage('en');
  });
});

afterEach(() => {
  Reflect.deleteProperty(window.navigator, 'languages');
});

describe('the list of languages', () => {
  test('has no code twice, and a readable file for each', () => {
    const codes = LANGUAGES.map(({ code }) => code);
    expect(new Set(codes).size).toBe(codes.length);
    codes.forEach(code => expect(typeof readCatalog(code)).toBe('object'));
  });

  test('has codes that browsers understand', () => {
    LANGUAGES.forEach(({ code }) => expect(() => new Intl.Locale(code)).not.toThrow());
  });
});

describe('matchLanguage', () => {
  test.each([
    ['de-AT', 'de'],
    ['DE', 'de'],
    ['zh', 'zh-Hans'],
    ['zh-CN', 'zh-Hans'],
    ['zh-TW', 'zh'],
    ['zh-HK', 'zh'],
    ['pt', 'pt'],
    ['pt-PT', 'pt'],
    ['pt-BR', 'pt-BR'],
    ['es-ES', 'es'],
    ['es', 'es'],
    ['es-MX', 'es-419'],
    ['nb-NO', 'no'],
    ['tl', 'fil'],
    ['fil-PH', 'fil'],
    ['ckb', 'ckb'],
    ['tlh', null],
    ['not a tag', null],
    ['', null],
    [undefined, null],
  ])('%s is shown in %s', (tag, expected) => {
    expect(matchLanguage(tag)).toBe(expected);
  });
});

describe('preferredLanguage', () => {
  test('takes the address first, then the choice, then the browser', () => {
    setBrowserLanguages('fr-CA', 'en');
    expect(preferredLanguage()).toBe('fr');

    window.localStorage.setItem(LANGUAGE_STORAGE_KEY, 'ja');
    expect(preferredLanguage()).toBe('ja');

    window.history.replaceState(null, '', '/?lang=de');
    expect(preferredLanguage()).toBe('de');
  });

  test('goes on to the next language of the browser when it has not got the first', () => {
    setBrowserLanguages('tlh', 'sv-SE');
    expect(preferredLanguage()).toBe('sv');
  });

  test('knows that zh is Traditional Chinese when it is our own code', () => {
    window.localStorage.setItem(LANGUAGE_STORAGE_KEY, 'zh');
    expect(preferredLanguage()).toBe('zh');
  });

  test('ends at English', () => {
    setBrowserLanguages('tlh');
    window.history.replaceState(null, '', '/?lang=nonsense!');
    expect(preferredLanguage()).toBe('en');
  });
});

describe('showing a language', () => {
  test('changes what is on the page, and back', async () => {
    render(<Probe />);
    expect(shown()).toBe(`en: ${english}`);

    await act(async () => {
      expect(await showLanguage('de')).toBe(true);
    });
    expect(shown()).toBe(`de: ${german}`);

    await act(async () => {
      await showLanguage('en');
    });
    expect(shown()).toBe(`en: ${english}`);
  });

  test('ends with the latest choice, whichever file arrives first', async () => {
    render(<Probe />);
    await act(async () => {
      await Promise.all([showLanguage('de'), showLanguage('fr')]);
    });
    expect(shown()).toBe(`fr: ${french}`);
  });

  test('changes nothing for a language that does not exist', async () => {
    render(<Probe />);
    await act(async () => {
      expect(await showLanguage('../en')).toBe(false);
    });
    expect(shown()).toBe(`en: ${english}`);
  });

  test('never remembers a choice that another one overtook', async () => {
    const setItem = jest.spyOn(Storage.prototype, 'setItem');
    await act(async () => {
      expect(await Promise.all([chooseLanguage('it'), chooseLanguage('fr')])).toEqual([
        false,
        true,
      ]);
    });
    expect(setItem.mock.calls).toEqual([[LANGUAGE_STORAGE_KEY, 'fr']]);
    setItem.mockRestore();
  });

  test('is remembered only when somebody chose it', async () => {
    await act(async () => {
      await showLanguage('de');
    });
    expect(window.localStorage.getItem(LANGUAGE_STORAGE_KEY)).toBeNull();

    await act(async () => {
      await chooseLanguage('fr');
    });
    expect(window.localStorage.getItem(LANGUAGE_STORAGE_KEY)).toBe('fr');
  });
});

describe('texts', () => {
  test('a missing or blank one is English', () => {
    expect(
      withFallbackTranslations(
        { done: 'Fertig', blank: ' ', nested: { empty: '' } },
        { done: 'Done', blank: 'Blank', missing: 'Missing', nested: { empty: 'Empty' } },
      ),
    ).toEqual({ done: 'Fertig', blank: 'Blank', missing: 'Missing', nested: { empty: 'Empty' } });
  });

  test('values are put in and escaped, and an unknown key is shown as it is', () => {
    const catalog = { a: { hello: 'Hello {{ name }}, {{count}} <b>new</b>{{gone}}' } };
    expect(translate(catalog, 'a.hello', { name: `<Tom & "Jerry's">`, count: 0 })).toBe(
      'Hello &lt;Tom &amp; &quot;Jerry&#39;s&quot;&gt;, 0 <b>new</b>',
    );
    expect(translate(catalog, 'a.nothing')).toBe('a.nothing');
    expect(translate(catalog, 'Not a key. Really')).toBe('Not a key. Really');
  });
});
