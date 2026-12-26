import { findName } from '../components/chat/findName';

test.each([
  ['hey @anna, look', 'anna', '@anna'],
  ['Anna!', 'anna', 'Anna'],
  ['savannah and anna', 'anna', 'anna'],
  ['annaさん', 'anna', 'anna'],
  ['anna님 안녕', 'anna', 'anna'],
  ['hello rene', 'René', 'rene'],
  ['(b.c)', 'b.c', 'b.c'],
])('"%s" mentions %s', (text, name, match) => {
  const found = findName(text, name);
  expect(found.match).toBe(match);
  expect(text.slice(found.index, found.index + match.length)).toBe(match);
});

test.each([
  ['savannah', 'anna'],
  ['anna_b', 'anna'],
  ['Толян', 'Оля'],
  ['bxc', 'b.c'],
  ['anybody', ''],
])('"%s" does not mention "%s"', (text, name) => {
  expect(findName(text, name)).toBeNull();
});
