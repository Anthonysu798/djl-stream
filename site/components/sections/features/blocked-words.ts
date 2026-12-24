// A small stand-in for services/chat/wordfilter: whole words in upper or lower
// case, "*" for any letters, and digits and signs that look like letters.
const lookalikes: Record<string, string> = {
  '0': 'o',
  '1': 'i',
  '3': 'e',
  '4': 'a',
  '5': 's',
  '7': 't',
  $: 's',
  '@': 'a',
  '!': 'i',
};

const fold = (text: string) => text.toLowerCase().replace(/[013457$@!]/g, sign => lookalikes[sign]);

const letter = '[\\p{L}\\p{N}]';

const pattern = (entry: string) => {
  const body = fold(entry)
    .replace(/[.+?^${}()|[\]\\/-]/g, '\\$&')
    .replaceAll('*', `${letter}*`)
    .replaceAll(' ', '\\s+');
  return new RegExp(`(?<!${letter})${body}(?!${letter})`, 'u');
};

export const blocks = (entries: string[], text: string) =>
  entries.some(entry => pattern(entry).test(fold(text)));
