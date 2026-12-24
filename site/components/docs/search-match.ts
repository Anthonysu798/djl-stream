export type Entry = {
  page: string;
  heading: string;
  url: string;
  text: string;
  keywords?: string;
};

export type Piece = { text: string; hit: boolean };

const wordsOf = (query: string) => [...new Set(query.toLowerCase().split(/\s+/).filter(Boolean))];

// How well a word fits a piece of text: best at its start, then at the start of
// any word, then anywhere.
const fit = (text: string, word: string) => {
  const at = text.toLowerCase().indexOf(word);
  if (at < 0) return 0;
  if (at === 0) return 3;
  return new RegExp(`(^|[^\\p{L}\\p{N}])${word.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}`, 'iu').test(
    text,
  )
    ? 2
    : 1;
};

const score = (entry: Entry, word: string) =>
  fit(entry.heading || entry.page, word) * 6 +
  (entry.heading ? fit(entry.page, word) * 2 : 0) +
  fit(entry.keywords ?? '', word) * 3 +
  fit(entry.text, word);

const rank = (entries: Entry[], words: string[], all: boolean) =>
  entries
    .map(entry => {
      const scores = words.map(word => score(entry, word));
      const found = all ? scores.every(Boolean) : scores.some(Boolean);
      return { entry, total: found ? scores.reduce((sum, one) => sum + one, 0) : 0 };
    })
    .filter(({ total }) => total > 0)
    .sort((a, b) => b.total - a.total)
    .slice(0, 12)
    .map(({ entry }) => entry);

// Every word has to be there. If that finds nothing, as with a whole question,
// the longer words are enough.
export const search = (entries: Entry[], query: string) => {
  const words = wordsOf(query);
  if (!words.length) return entries.filter(entry => !entry.heading);
  const found = rank(entries, words, true);
  return found.length
    ? found
    : rank(
        entries,
        words.map(word => word.replace(/[?!.,]+$/, '')).filter(word => word.length > 3),
        false,
      );
};

// Splits text into matching and other pieces, for highlighting.
export const pieces = (text: string, query: string): Piece[] => {
  const words = wordsOf(query)
    .sort((a, b) => b.length - a.length)
    .map(word => word.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'));
  if (!words.length) return [{ text, hit: false }];
  return text
    .split(new RegExp(`(${words.join('|')})`, 'gi'))
    .map((piece, i) => ({ text: piece, hit: i % 2 === 1 }))
    .filter(piece => piece.text);
};

// The part of a long text around its first match.
export const excerpt = (text: string, query: string, length = 140) => {
  const lower = text.toLowerCase();
  const places = wordsOf(query)
    .map(word => lower.indexOf(word))
    .filter(at => at >= 0);
  const first = places.length ? Math.min(...places) : 0;
  const start = first < 60 ? 0 : text.indexOf(' ', first - 50) + 1;
  const space = text.lastIndexOf(' ', start + length);
  // Without a space in reach, such as in a long address, it ends in the word.
  const cut = space > start ? space : start + length;
  const end = start + length >= text.length ? text.length : cut;
  return `${start ? '… ' : ''}${text.slice(start, end)}${end < text.length ? ' …' : ''}`;
};
