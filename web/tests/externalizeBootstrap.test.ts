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

test.each([
  '<script>start()</script>',
  '<SCRIPT>start()</SCRIPT >',
  '<script\n>start()</script\n x>',
])('refuses any other script in the page: %j', page => {
  expect(() => externalize(page, save)).toThrow('policy blocks');
});
