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
  const { chatAccount, deleteLater, deleteRecord, deleteWhat, legalLanguages, verifyWhy } = Info;
  const { acceptTerms, deleteHelp, deleteText } = Account;
  return {
    acceptTerms,
    chatAccount,
    deleteHelp,
    deleteLater,
    deleteRecord,
    deleteText,
    deleteWhat,
    legalLanguages,
    verifyWhy,
  };
};

// The sentences of a text. Thai has no full stops, only spaces between them.
const sentencesOf = (code: string, text: string) =>
  text.split(code === 'th' ? ' ' : /(?<=[.।။។።։۔。])\s*/u).filter(Boolean);
// In Thai there are also spaces around the number.
const backupsIn = (code: string, deleteLater: string) =>
  code === 'th'
    ? sentencesOf(code, deleteLater).slice(-3).join(' ')
    : sentencesOf(code, deleteLater).at(-1);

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

// The dialog must not promise that everything is gone. It says the same as the
// help about what stays, in the same words, so change them together.
test.each(LANGUAGES.map(({ code }) => code))(
  'deleting an account says what stays for a while in %s',
  code => {
    const { deleteHelp, deleteLater, deleteRecord, deleteText } = textsOf(code);
    const backups = backupsIn(code, deleteLater);
    const [record] = sentencesOf(code, deleteRecord);
    expect(numbers(backups)).toEqual([inDigitsOf(code, '30')]);
    [deleteHelp, deleteText].forEach(text => expect(text).toContain(backups));
    expect(deleteText).toContain(record);
    // Both begin by saying that there is no way back.
    expect(deleteHelp.indexOf(backups)).toBeGreaterThan(0);
    expect(deleteText.startsWith(deleteHelp)).toBe(true);
    // The list of what is lost comes after it.
    expect(deleteText).toMatch(/[:：፦៖՝-]$|^이 작업은.*사라집니다\.$/u);
  },
);
