import { Localization, LocalizationKey } from '../../../types/localization';

const { Account } = Localization.Platform;

export type PasswordStrength = {
  // From 1, which the server refuses or should, to 4. 0 while nothing is typed.
  step: 0 | 1 | 2 | 3 | 4;
  // What would make it better.
  missing?: LocalizationKey;
};

const MIN_LENGTH = 8;
// As much as the server looks at.
const MAX_BYTES = 72;
const MIN_DISTINCT = 5;

// What most guessed passwords are made of. The server knows a longer list.
const COMMON =
  /passw[o0]rd|qwert|asdfgh|letmein|welcome|iloveyou|admin|dragon|football|monkey|sunshine|princess|superman|abc123|111111|123123/g;
const ROWS = ['0123456789', '9876543210', 'abcdefghijklmnopqrstuvwxyz', 'qwertyuiop', 'asdfghjkl'];

const KINDS: [kind: RegExp, characters: number][] = [
  [/\p{Ll}/u, 26],
  [/\p{Lu}/u, 26],
  [/\p{N}/u, 10],
  [/[^\p{Ll}\p{Lu}\p{N}]/u, 33],
];

// How much is left of a password without what anybody would try first.
const withoutRows = (text: string) => {
  let rest = text;
  ROWS.forEach(row => {
    for (let start = 0; start + 4 <= row.length; start++) {
      let end = row.length;
      while (end - start >= 4 && !rest.includes(row.slice(start, end))) end--;
      if (end - start >= 4) rest = rest.replace(row.slice(start, end), '');
    }
  });
  return rest;
};

export const passwordStrength = (
  password: string,
  // The username and email address, which are guessed first.
  personal: string[] = [],
): PasswordStrength => {
  if (!password) return { step: 0 };
  const letters = Array.from(password);
  if (letters.length < MIN_LENGTH) return { step: 1, missing: Account.missingLength };
  if (new Blob([password]).size > MAX_BYTES) {
    return { step: 1, missing: Account.tooLong };
  }

  const lower = password.toLowerCase();
  const isPersonal = personal
    .flatMap(text => [text, text.split('@')[0]])
    .map(text => text.trim().toLowerCase())
    .some(text => text.length >= 3 && lower.replaceAll(text, '').length < 5);
  if (isPersonal) return { step: 1, missing: Account.missingPersonal };

  const rest = withoutRows(lower.replace(COMMON, ''));
  if (rest.length < 5 || new Set(letters).size < MIN_DISTINCT) {
    return { step: 1, missing: Account.missingVariety };
  }

  const characters = KINDS.reduce((sum, [kind, size]) => sum + (kind.test(password) ? size : 0), 0);
  const bits = rest.length * Math.log2(characters);
  if (bits < 45) return { step: 2, missing: Account.missingMore };
  return { step: bits < 62 ? 3 : 4 };
};
