// The simple part of services/chat/wordfilter: whole words, "*", entries of
// several words, and digits and signs in place of letters. It leaves out
// stretched and spelled out words and other alphabets, which nobody in the demo
// writes. scripts/check-words.mjs holds it against answers of the real one.
// No pattern is made from what a visitor types, so nothing here can fail on it.
const lookalikes = new Map([
  ['0', 'o'],
  ['1', 'il'],
  ['3', 'e'],
  ['4', 'a'],
  ['5', 's'],
  ['7', 't'],
  ['@', 'a'],
  ['$', 's'],
  ['!', 'il'],
  ['|', 'il'],
  ['€', 'e'],
]);

export const MAX_LENGTH = 50;

const unspaced =
  /[\p{Script=Han}\p{Script=Hiragana}\p{Script=Katakana}\p{Script=Bopomofo}\p{Script=Thai}\p{Script=Lao}\p{Script=Khmer}\p{Script=Myanmar}ー]/u;
const invisible = /[\p{Cf}\u0300-\u036f\ufe00-\ufe0f\u115f\u1160\u2800]/gu;

const fold = (text: string) =>
  text
    .normalize('NFKC')
    .toLowerCase()
    .replaceAll('ß', 'ss')
    .replace(invisible, '')
    .replace(/[’‘ʼ`]/g, "'");

export const tidy = (entry: string) => entry.trim().replace(/\s+/g, ' ');

export const isSame = (a: string, b: string) => fold(a) === fold(b);

// What the server says when it does not take an entry.
export const refusal = (entry: string) => {
  const folded = [...fold(entry)];
  if ([...entry].length > MAX_LENGTH || folded.length > MAX_LENGTH) {
    return `a blocked word can have at most ${MAX_LENGTH} characters`;
  }
  const letters = folded
    .filter(sign => sign !== '*' && sign.trim())
    .reduce((count, sign) => count + (unspaced.test(sign) ? 2 : 1), 0);
  if (letters === 0) return 'a blocked word needs at least one letter';
  if (letters < 2 && folded.includes('*')) {
    return 'a blocked word with * needs at least 2 letters';
  }
  return '';
};

const plainWord = /[\p{L}\p{N}\p{M}]+(?:'[\p{L}\p{N}\p{M}]+)*/gu;
const signedWord = /[\p{L}\p{N}\p{M}@$!|€]+(?:'[\p{L}\p{N}\p{M}@$!|€]+)*/gu;
const isSign = (sign: string) => '@$!|€'.includes(sign);

// Where the words are. With signs, "$" and the like are letters too, except
// where they end a sentence or surround a word.
const wordsIn = (text: string, signs: boolean) =>
  [...text.matchAll(signs ? signedWord : plainWord)]
    .map(({ 0: word, index }) => {
      if (!signs || word.length === 1) return [index, index + word.length];
      const start = word.length - word.replace(/^\|+/, '').length;
      const length = word.slice(start).replace(/[!|]+$/, '').length;
      return [index + start, index + start + length];
    })
    .filter(([start, end]) => end > start);

const isLetter = (sign: string) => /\p{L}/u.test(sign);
const isDigit = (sign: string) => /\p{Nd}/u.test(sign);

// Whether digits and signs were put there to hide a word, going by how much of
// it is written normally.
const isDisguise = (written: string[], letters: string[]) => {
  const digits = written.filter(isDigit).length;
  const signs = written.filter(isSign).length;
  const normal = written.filter(isLetter).length;
  const atEdge = isDigit(written[0]) || isDigit(written[written.length - 1]);
  if (digits + signs === 0 || letters.length < 3 || (atEdge && letters.length < 4)) return false;
  return letters.every(isLetter) && normal >= (digits ? 2 : 1);
};

const fits = (word: string, pattern: string) => {
  const written = [...word];
  const letters = [...pattern].filter(sign => sign !== '*');
  const disguised = isDisguise(written, letters);
  const stands = (sign: string, letter: string) =>
    sign === letter || (disguised && !!lookalikes.get(sign)?.includes(letter));

  // Up to which places in the word the pattern so far can reach.
  let reached = [true, ...written.map(() => false)];
  [...pattern].forEach(letter => {
    if (letter === '*') {
      const first = reached.indexOf(true);
      reached = reached.map((_, i) => first >= 0 && i >= first);
    } else {
      reached = reached.map((_, i) => i > 0 && reached[i - 1] && stands(written[i - 1], letter));
    }
  });
  return reached[written.length];
};

const matches = (entry: string, text: string) => {
  const isWhole = [...entry].some(
    sign => unspaced.test(sign) || (/\p{S}/u.test(sign) && !isSign(sign)),
  );
  // A letter in place of the wildcard, so that it becomes part of a word.
  const signs = [...entry].some(isSign);
  const phrase = isWhole
    ? []
    : wordsIn(entry.replaceAll('*', 'x'), signs).map(([start, end]) => entry.slice(start, end));
  // Emoji, "c++" and what is written without spaces count wherever they are.
  if (!phrase.length) return text.includes(entry.replace(/^[* ]+|[* ]+$/g, ''));

  return [false, true].some(withSigns => {
    const sentence = wordsIn(text, withSigns).map(([start, end]) => text.slice(start, end));
    return sentence.some((_, at) =>
      phrase.every((part, i) => at + i < sentence.length && fits(sentence[at + i], part)),
    );
  });
};

export const blocks = (entries: string[], text: string) =>
  entries.some(entry => !refusal(entry) && matches(fold(entry), fold(text)));
