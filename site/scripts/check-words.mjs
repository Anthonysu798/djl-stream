// Holds the blocked words of the chat demo against the server. The answers are
// those of services/chat/wordfilter: the numbers of the messages below that an
// entry blocks, or why it is refused. To renew them, call Clean and New(...).Blocks
// from a Go test. Run it with: node scripts/check-words.mjs
import { blocks, refusal, tidy } from '../components/sections/features/blocked-words.ts';

// What people write in components/sections/features/chat.tsx.
const messages = [
  'evening all, the set starts in a minute',
  'that one again, that one again, that one again',
  'found this by accident, staying for the next one',
  'free pr1zes, click the link on my page',
];

const answers = [
  ['prize*', '3'],
  ['co-op', ''],
  ['x-rated', ''],
  ['a/b', ''],
  ['c++', ''],
  ['(test)', ''],
  ['a*', 'a blocked word with * needs at least 2 letters'],
  ['[', ''],
  ['\ud83d\ude00', ''],
  ['a'.repeat(50), ''],
  ['a'.repeat(51), 'a blocked word can have at most 50 characters'],
  ['wow!', ''],
  ['*', 'a blocked word needs at least one letter'],
  ['**', 'a blocked word needs at least one letter'],
  ['pr*zes', '3'],
  ['PRIZES', '3'],
  ['pr!zes', ''],
  ['$tart*', ''],
  ['by*', '2'],
  ['again', '1'],
  ['that one', '1'],
  ['one again that', '1'],
  ['fr*', '3'],
  ['free prizes', '3'],
  ['free-prizes,', '3'],
  ['free prize', ''],
  ['link my', ''],
  ['c1ick', ''],
  ['click', '3'],
  ['cl1ck', ''],
  ['min*te', '0'],
  ['m!nute', ''],
  ['*ide*', '2'],
  ['*cc*', '2'],
  ["don't", ''],
  ['can\u2019t', ''],
  ['the', '023'],
  ['th3', ''],
  ['a', '0'],
  ['l1nk', ''],
  ['pr1zes', '3'],
  ['prlzes', '3'],
  ['p', ''],
  ['\u6b7b\u306d', ''],
  ['\u6b7b*', ''],
  ['\uff46\uff52\uff45\uff45', '3'],
  ['stra\u00dfe', ''],
  ['\u200b', 'a blocked word needs at least one letter'],
  ['one\ttwo', ''],
  ['|the|', '023'],
  ['the|', '023'],
  ['t*', 'a blocked word with * needs at least 2 letters'],
  ['in a', '0'],
  ['a set', ''],
  ['*n*xt*', '2'],
  ['+free', ''],
  ['free+', ''],
  ['\\', ''],
  ['a\\b', ''],
  ['{2}', ''],
  ['^the', ''],
  ['the$', ''],
  ['?', ''],
  ['minute!', '0'],
  ['next.', '2'],
  ['\ud83d\udd95*', 'a blocked word with * needs at least 2 letters'],
  ['*!', 'a blocked word with * needs at least 2 letters'],
  ['!a*', ''],
  ['\u00e9*', 'a blocked word with * needs at least 2 letters'],
  ['1 minute', ''],
  ['set starts in', '0'],
  ['s*t', '0'],
  ['s*t st*rts', '0'],
  ['prize', ''],
  ['free\u0301', ''],
  ['i*n', '0'],
];

const wrong = answers.flatMap(([entry, expected]) => {
  let given;
  try {
    given =
      refusal(tidy(entry)) || messages.map((text, i) => (blocks([entry], text) ? i : '')).join('');
  } catch (error) {
    given = `an error: ${error.message}`;
  }
  return given === expected
    ? []
    : [`  ${JSON.stringify(entry)}: "${given}", the server says "${expected}"`];
});

if (wrong.length) {
  console.error(`${wrong.join('\n')}\n\n${wrong.length} blocked words are wrong`);
  process.exit(1);
}
console.log(`${answers.length} blocked words get the server's answer.`);
