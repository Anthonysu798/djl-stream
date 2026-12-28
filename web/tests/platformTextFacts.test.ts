import fs from 'fs';
import path from 'path';
import { LANGUAGES } from '../i18n/languages';

const read = (code: string) =>
  JSON.parse(fs.readFileSync(path.join(__dirname, '..', 'i18n', code, 'translation.json'), 'utf8'))
    .Platform;

// The zero of the languages that write numbers with digits of their own.
const ZEROS: Record<string, string> = {
  as: '০',
  bn: '০',
  ckb: '٠',
  fa: '۰',
  mr: '०',
  my: '၀',
  ne: '०',
  ps: '۰',
};

const inDigitsOf = (code: string, number: string) =>
  number.replace(/\d/g, digit =>
    String.fromCodePoint((ZEROS[code] ?? '0').codePointAt(0) + Number(digit)),
  );
const numbers = (text: string) => text.match(/\p{Nd}+/gu) ?? [];
const marks = (text: string) => (text.match(/<\/?\w+>|{{.*?}}/g) ?? []).sort();

const textsOf = (code: string): Record<string, string> => {
  const { Account, Info } = read(code);
  const { chatAccount, deleteLater, deleteWhat, legalLanguages, verifyWhy } = Info;
  const { acceptTerms } = Account;
  return { acceptTerms, chatAccount, deleteLater, deleteWhat, legalLanguages, verifyWhy };
};

const english = textsOf('en');

// What the terms and the privacy policy promise as well. Change those too.
test.each(LANGUAGES.map(({ code }) => code))(
  'the promises of the site are the same in %s',
  code => {
    const texts = textsOf(code);
    expect(numbers(texts.acceptTerms)).toEqual([inDigitsOf(code, '14')]);
    expect(numbers(texts.deleteLater)).toContain(inDigitsOf(code, '30'));
    Object.entries(texts).forEach(([key, text]) => {
      expect([key, marks(text)]).toEqual([key, marks(english[key])]);
    });
  },
);
