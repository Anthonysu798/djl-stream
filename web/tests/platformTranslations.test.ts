import fs from 'fs';
import path from 'path';
import { LANGUAGES } from '../i18n/languages';

type Texts = { [key: string]: string | Texts };

const read = (code: string): Texts =>
  JSON.parse(fs.readFileSync(path.join(__dirname, '..', 'i18n', code, 'translation.json'), 'utf8'));

const flatten = (texts: Texts, prefix = ''): [string, string][] =>
  Object.entries(texts).flatMap(([key, value]) =>
    typeof value === 'string'
      ? [[prefix + key, value] as [string, string]]
      : flatten(value, `${prefix}${key}.`),
  );

const wantedOf = (areas: [string, unknown][]) =>
  areas.flatMap(([area, texts]) => flatten(texts as Texts, `${area}.`));
const english = Object.entries(read('en').Platform);
// These are for the operator alone. The other languages show them in English.
const WITH_SAFETY = ['de', 'fr'];

const placeholders = (text: string) => [...text.matchAll(/{{\s*([\w.-]+)\s*}}/g)].map(m => m[1]);
const markup = (text: string) => (text.match(/<\/?\w+/g) ?? []).sort();

// Somebody who chooses a language gets all of the site in it.
test.each(LANGUAGES.filter(({ code }) => code !== 'en').map(({ code }) => code))(
  'the site is complete in %s',
  code => {
    const catalog = read(code);
    const texts = new Map(flatten(catalog.Platform as Texts));
    // The operator's pages are part of the admin, which has fewer languages.
    const hasAdmin = Boolean((catalog.Admin as Texts)?.PrivateStream);
    const wanted = wantedOf(
      english.filter(([area]) => {
        if (area === 'Safety') return WITH_SAFETY.includes(code);
        return area !== 'Operator' || hasAdmin;
      }),
    );
    const problems = wanted.flatMap(([key, source]) => {
      const text = texts.get(key);
      if (!text?.trim()) return [`${key} is missing`];
      const [has, needs] = [text, source].map(each => [...new Set(placeholders(each))].sort());
      if (String(has) !== String(needs)) return [`${key} has {{${has}}}, needs {{${needs}}}`];
      if (String(markup(text)) !== String(markup(source))) return [`${key} has other markup`];
      return [];
    });
    expect(problems).toEqual([]);
  },
);
