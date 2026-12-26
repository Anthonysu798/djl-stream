import { Localization } from '../../../../types/localization';
import { cookies } from './cookies';
import { copyright } from './copyright';
import { guidelines } from './guidelines';
import { privacy } from './privacy';
import { terms } from './terms';
import { LegalDocument } from './types';

const { Info, Shell } = Localization.Platform;

// The documents in the order of the navigation, with the keys of their titles.
export const LEGAL_DOCUMENTS: { document: LegalDocument; title: string }[] = [
  { document: terms, title: Info.terms },
  { document: privacy, title: Info.privacyPolicy },
  { document: guidelines, title: Shell.guidelines },
  { document: cookies, title: Info.cookies },
  { document: copyright, title: Info.copyright },
];

export const legalBySlug = (slug: string) =>
  LEGAL_DOCUMENTS.find(({ document }) => document.slug === slug);
