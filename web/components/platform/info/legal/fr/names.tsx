import { ChannelLink } from '../../../links';
import { LegalWords } from '../types';

const PLACES: Record<string, string> = {
  alberta: 'de l’Alberta',
  'british columbia': 'de la Colombie-Britannique',
  canada: 'du Canada',
  manitoba: 'du Manitoba',
  'new brunswick': 'du Nouveau-Brunswick',
  'newfoundland and labrador': 'de Terre-Neuve-et-Labrador',
  'northwest territories': 'des Territoires du Nord-Ouest',
  'nova scotia': 'de la Nouvelle-Écosse',
  nunavut: 'du Nunavut',
  ontario: 'de l’Ontario',
  'prince edward island': 'de l’Île-du-Prince-Édouard',
  quebec: 'du Québec',
  québec: 'du Québec',
  saskatchewan: 'de la Saskatchewan',
  yukon: 'du Yukon',
};

const LAWS = /^(?:the )?laws? of (?:the )?(?:province of )?(.+?)(, canada)?\.?$/i;

// The operator writes the law in English, as in "the laws of Ontario, Canada".
// What has no known place in it is quoted as it is.
export const lawInFrench = (law: string): string => {
  const [, place = '', country] = law.trim().match(LAWS) ?? [];
  const known = PLACES[place.toLowerCase()];
  if (!known) return `le droit que l’exploitant du site indique ainsi\u00a0: «\u00a0${law}\u00a0»`;
  return `les lois ${known}${country ? ' (Canada)' : ''}`;
};

export const words: LegalWords = {
  operator: 'l’exploitant de ce site',
  contact: (
    <>
      l’exploitant de ce site au moyen des liens qui se trouvent sur{' '}
      <ChannelLink handle="main">la chaîne du site</ChannelLink>
    </>
  ),
  law: law =>
    law ? lawInFrench(law) : 'le droit de l’endroit où l’exploitant de ce site est établi',
};
