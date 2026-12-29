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

// All of the site, and of the admin what an operator of the platform needs most.
const ADMIN_AREAS = ['Announcements', 'Data', 'Nav', 'Shell', 'SignIn'];
const textsOf = (catalog: Texts) => [
  ...flatten(catalog.Platform as Texts),
  ...ADMIN_AREAS.flatMap(area =>
    flatten(((catalog.Admin as Texts)?.[area] ?? {}) as Texts, `Admin.${area}.`),
  ),
];
const wanted = textsOf(read('en'));

const placeholders = (text: string) => [...text.matchAll(/{{\s*([\w.-]+)\s*}}/g)].map(m => m[1]);
const markup = (text: string) => (text.match(/<\/?\w+/g) ?? []).sort();

// Somebody who chooses a language gets all of the site in it.
test.each(LANGUAGES.filter(({ code }) => code !== 'en').map(({ code }) => code))(
  'the site is complete in %s',
  code => {
    const texts = new Map(textsOf(read(code)));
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
