import { render } from '@testing-library/react';
import texts from '../i18n/fr/translation.json';
import * as french from '../components/platform/info/legal/fr';
import { LegalNames } from '../components/platform/info/legal/types';

// French as it is written in Canada: no space before ? ! and ;, and one that does not
// break before a colon and within « ».
const problemsOf = (text: string) =>
  [
    /.{0,20}\s[?!;]/u,
    // Addresses and times have colons of another kind.
    /.{0,20}[^\s\d]:(?=\s|$)/u,
    /.{0,20}[ \u202f]:(?=\s|$)/u,
    /«(?!\u00a0).{0,20}/u,
    /.{0,20}(?<!\u00a0)»/u,
  ].flatMap(pattern => text.match(pattern)?.[0] ?? []);

type Texts = { [key: string]: string | Texts };
const flatten = (part: Texts, prefix = ''): [string, string][] =>
  Object.entries(part).flatMap(([key, value]) =>
    typeof value === 'string'
      ? [[prefix + key, value] as [string, string]]
      : flatten(value, `${prefix}${key}.`),
  );

test('the texts have the same spaces everywhere', () => {
  const found = flatten(texts as Texts).flatMap(([key, text]) =>
    problemsOf(text).map(problem => `${key}: ${problem}`),
  );
  expect(found).toEqual([]);
});

const names: LegalNames = {
  site: 'Exemple',
  operator: 'Exemple inc.',
  contact: 'bonjour@example.com',
  privacyContact: 'bonjour@example.com',
  privacyPerson: 'Ada Exemple',
  law: french.words.law('Quebec, Canada'),
  address: '1, rue Principale',
};

test.each(Object.values(french.DOCUMENTS).map(document => [document.slug, document] as const))(
  'so does the legal page %s',
  (_slug, document) => {
    const { container } = render(
      <>
        {document.intro(names)}
        {document.sections.map(({ id, title, body }) => (
          <section key={id}>
            <h2>{title}</h2>
            {body(names)}
          </section>
        ))}
      </>,
    );
    const blocks = [...container.querySelectorAll('p, li, h2, th, td, dt, dd')];
    expect(blocks.length).toBeGreaterThan(5);
    expect(blocks.flatMap(({ textContent }) => problemsOf(textContent))).toEqual([]);
  },
);
