// Scripts that put no space between words, or add endings to a name. There a name
// can stand right beside other letters, as in "annaさん" or "anna님".
const UNSPACED = ['Han', 'Hiragana', 'Katakana', 'Hangul', 'Thai', 'Lao', 'Khmer', 'Myanmar']
  .map(script => `\\p{Script=${script}}`)
  .join('');

// What makes a name a part of another word: "ana" is not in "banana".
const JOINED = `(?![${UNSPACED}])[\\p{L}\\p{M}\\p{N}_]`;

const escaped = (text: string) => text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&').replace(/\s/g, '\\s');

const withoutAccents = (text: string) => text.normalize('NFD').replace(/[\u0300-\u036f]/g, '');

// Where a text mentions a name, with the @ in front of it if there is one.
export const findName = (text: string, name: string): { index: number; match: string } | null => {
  if (!name) return null;
  const spellings = [...new Set([name, withoutAccents(name)])].map(escaped).join('|');
  const found = new RegExp(`(^|(?!${JOINED})[^])(@?(?:${spellings}))(?!${JOINED})`, 'iu').exec(
    text,
  );
  return found && { index: found.index + found[1].length, match: found[2] };
};
