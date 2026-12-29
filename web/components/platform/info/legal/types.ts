import { ReactNode } from 'react';

// Who a document speaks of.
export type LegalNames = {
  // The name of the site.
  site: string;
  // The operator, for use within a sentence.
  operator: string;
  // How to reach the operator, for use within a sentence: "Write to ...".
  contact: ReactNode;
  // The same for what is about personal data. The operator can have another
  // address for that.
  privacyContact: ReactNode;
  // Name or title of who is in charge of personal data. Empty while the operator
  // has not filled it in.
  privacyPerson: string;
  // To complete "These terms are governed by ...".
  law: string;
  // Empty while the operator has not filled one in.
  address: string;
};

// What a language calls an operator who has not filled in everything.
export type LegalWords = {
  operator: string;
  contact: ReactNode;
  // Gets what the operator wrote, or an empty string.
  law: (law: string) => string;
};

export type LegalSection = {
  // Part of the address of the section. Don't change it: people link to it.
  id: string;
  title: string;
  body: (names: LegalNames) => ReactNode;
};

// A document. It is not in the translation files, because there is no more than
// English and French. Change both together: tests compare their sections and dates.
export type LegalDocument = {
  slug: string;
  // YYYY-MM-DD. Change it together with the text.
  effective: string;
  // For search engines and previews of a link.
  description: string;
  intro: (names: LegalNames) => ReactNode;
  sections: LegalSection[];
};
