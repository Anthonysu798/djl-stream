import { render } from '@testing-library/react';
import { LinkedText } from '../components/ui/LinkedText/LinkedText';

const linksIn = (text: string) => {
  const { container } = render(<LinkedText>{text}</LinkedText>);
  expect(container.textContent).toBe(text ?? '');
  return [...container.querySelectorAll('a')].map(a => a.getAttribute('href'));
};

test.each([
  ['Nothing to link here', []],
  ['', []],
  [undefined, []],
  ['See https://example.com/a?b=1&c=2.', ['https://example.com/a?b=1&c=2']],
  ['example.com and www.example.org', ['http://example.com', 'http://www.example.org']],
  ['Write to hello@example.com', ['mailto:hello@example.com']],
  ['javascript:alert(1) data:text/html,x ftp://example.com/x', []],
])('%s', (text, expected) => {
  expect(linksIn(text)).toEqual(expected);
});

test('markup stays text', () => {
  const { container } = render(
    <LinkedText>{'<img src=x onerror=alert(1)> https://a.com'}</LinkedText>,
  );
  expect(container.querySelector('img')).toBeNull();
});

test('a very long message is handled quickly', () => {
  const started = Date.now();
  linksIn('mailto:'.repeat(20000));
  linksIn('a@'.repeat(20000));
  expect(Date.now() - started).toBeLessThan(4000);
});
