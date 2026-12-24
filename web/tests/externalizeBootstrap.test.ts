import { externalize } from '../build-scripts/externalize-bootstrap';

const bootstrap = '(globalThis["TURBOPACK"] || (globalThis["TURBOPACK"] = [])).push({"a":1})';
const save = jest.fn(() => '/_next/static/chunks/bootstrap-1.js');

test('moves the startup code into a file', () => {
  expect(externalize(`<p>a</p><script>${bootstrap}</script><p>b</p>`, save)).toBe(
    '<p>a</p><script src="/_next/static/chunks/bootstrap-1.js" async=""></script><p>b</p>',
  );
  expect(save).toHaveBeenCalledWith(bootstrap);
});

test('leaves what the policy allows', () => {
  const page = [
    '<script src="/a.js" defer=""></script>',
    '<script id="x" nonce="{{.Nonce}}">window.a = 1</script>',
    '<script id="__NEXT_DATA__" type="application/json">{"page":"/"}</script>',
  ].join('');
  expect(externalize(page, save)).toBe(page);
});

test('refuses any other script in the page', () => {
  expect(() => externalize('<script>start()</script>', save)).toThrow('policy blocks');
});
