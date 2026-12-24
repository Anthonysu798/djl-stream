import { messageText } from '../utils/messageText';

test.each([
  ['<p>it&#39;s Tom &amp; Jerry</p>', "it's Tom & Jerry"],
  ['<p>hi <img class="emoji" src="/img/emoji/wave.png" alt=":wave:"></p>', 'hi :wave:'],
  ['<p>&lt;b&gt;not bold&lt;/b&gt;</p>', '<b>not bold</b>'],
  ['', ''],
  [undefined, ''],
])('%s', (html, text) => {
  expect(messageText(html)).toBe(text);
});
