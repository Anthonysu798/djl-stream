import { LegalDocument } from '../types';
import { cookies } from './cookies';
import { copyright } from './copyright';
import { guidelines } from './guidelines';
import { privacy } from './privacy';
import { terms } from './terms';

// The French documents. Only useFrench loads them, so that they are not
// part of the page for everybody else.
export { words } from './names';

export const DOCUMENTS: Record<string, LegalDocument> = {
  terms,
  privacy,
  guidelines,
  cookies,
  copyright,
};

export const NOTE =
  'Ce texte existe aussi en anglais. Si les deux versions diffèrent, c’est celle qui vous est la plus favorable qui s’applique.';
