import { LegalDocument } from '../types';
import { cookies } from './cookies';
import { copyright } from './copyright';
import { guidelines } from './guidelines';
import { privacy } from './privacy';
import { terms } from './terms';

// The French of the whole site, here and in i18n/fr, uses one set of words. The
// site is Canadian, so where usage differs that of Quebec wins, as long as people
// in France understand it:
//   a stream, to stream    une diffusion, diffuser, en direct
//   stream key             clé de diffusion
//   chat, to chat          clavardage, clavarder
//   email                  courriel, adresse courriel
//   the operator           l’exploitant du site
//   cookie                 témoin (cookie)
//   record                 dossier. Registre for whose channel it was, as the act says
//   open report            signalement en attente
//   spam, bot, tag         message indésirable, robot, mot-clé
//   copyright              droit d’auteur, in the singular
//   copyright notice       avis de prétendue violation du droit d’auteur, as in the
//                          act. Avis sur le droit d’auteur in short labels
//   court case             procédure judiciaire, s’adresser au tribunal
//   profile picture        photo de profil
//   Fediverse              Fédivers
//   viewer                 spectateur
//   plugin                 module d’extension, then module
//   emoji, log             émoji, journal
// The first help article about it also has the word that people may look for, as in
// "clé de stream" and "chat". What OBS writes on its buttons stays as it is there.
// There is no space before ; ! and ?, and one that does not break before a colon
// and within « ».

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
