import { ReactNode } from 'react';

// Who a document speaks of.
export type LegalNames = {
  // The name of the site.
  site: string;
  // The operator, for use within a sentence.
  operator: string;
  // How to reach the operator, for use within a sentence: "Write to ...".
  contact: ReactNode;
  // To complete "These terms are governed by ...".
  law: string;
  // Empty while the operator has not filled one in.
  address: string;
};

export type LegalSection = {
  // Part of the address of the section. Don't change it: people link to it.
  id: string;
  title: string;
  body: (names: LegalNames) => ReactNode;
};

// A document in English. It is not in the translation files, because the English
// text is the one that counts.
export type LegalDocument = {
  slug: string;
  // YYYY-MM-DD. Change it together with the text.
  effective: string;
  // For search engines and previews of a link.
  description: string;
  intro: (names: LegalNames) => ReactNode;
  sections: LegalSection[];
};
