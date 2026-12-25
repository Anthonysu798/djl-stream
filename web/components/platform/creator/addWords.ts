export type AddedWords = {
  words: string[];
  // The first one that is too long, which is left out.
  tooLong?: string;
  // Whether some were left out because there is no room.
  isFull: boolean;
};

// Adds what was typed or pasted to a list of words: split at commas and lines,
// without the ones that are there already in other capitals.
export const addWords = (
  words: string[],
  text: string,
  { maxWords, maxLength }: { maxWords: number; maxLength: number },
): AddedWords => {
  const result: AddedWords = { words: [...words], isFull: false };
  const seen = new Set(words.map(word => word.toLowerCase()));

  text
    .split(/[,;\n]+/)
    .map(word => word.replace(/\s+/g, ' ').trim())
    .filter(Boolean)
    .forEach(word => {
      if (seen.has(word.toLowerCase())) return;
      // Characters, the way the server counts them.
      if (Array.from(word).length > maxLength) {
        result.tooLong ??= word;
      } else if (result.words.length >= maxWords) {
        result.isFull = true;
      } else {
        seen.add(word.toLowerCase());
        result.words.push(word);
      }
    });
  return result;
};
