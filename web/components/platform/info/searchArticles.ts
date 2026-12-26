import { HELP_ARTICLES, HelpArticle, textsOf } from './articles';

export type FoundArticle = { article: HelpArticle; title: string; excerpt: string };

// The same for "Émail" and "email", in every script.
const plain = (text: string) => text.normalize('NFKD').replace(/\p{M}/gu, '').toLowerCase();

// A word without its ending, in whatever language it is: "banned" becomes "ban".
const LONGEST_ENDING = 3;
const SHORTEST_STEM = 3;
const stemOf = (word: string) =>
  word.slice(0, Math.max(SHORTEST_STEM, word.length - LONGEST_ENDING));

const search = (words: string[], t: (key: string) => string): FoundArticle[] =>
  HELP_ARTICLES.map(article => {
    const title = t(article.title);
    const texts = textsOf(article).map(key => t(key));
    const all = plain([title, ...texts].join('\n'));
    if (!words.every(word => all.includes(word))) return null;
    const inTitle = words.filter(word => plain(title).includes(word)).length;
    // The paragraph that has the most of what was asked for.
    const hits = texts.map(text => words.filter(word => plain(text).includes(word)).length);
    return { article, title, excerpt: texts[hits.indexOf(Math.max(...hits))], inTitle };
  })
    .filter(found => found !== null)
    .sort((a, b) => b.inTitle - a.inTitle)
    .map(({ article, title, excerpt }) => ({ article, title, excerpt }));

// Finds the articles that have every word, in the language that t returns. Those
// with a word in the title come first. When there are none, the endings of the
// words don't matter.
export const searchArticles = (query: string, t: (key: string) => string): FoundArticle[] => {
  const words = plain(query).split(/\s+/).filter(Boolean);
  if (words.length === 0) return [];
  const found = search(words, t);
  return found.length > 0 ? found : search(words.map(stemOf), t);
};
