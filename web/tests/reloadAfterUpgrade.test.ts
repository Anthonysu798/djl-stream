import { reloadAfterUpgrade } from '../utils/reloadAfterUpgrade';

const reload = jest.fn();
let stop: () => void;

function fail(src: string) {
  const script = document.createElement('script');
  script.src = src;
  document.body.appendChild(script);
  script.dispatchEvent(new Event('error'));
}

const settle = () =>
  new Promise(resolve => {
    setTimeout(resolve);
  });

beforeEach(() => {
  reload.mockClear();
  sessionStorage.clear();
  stop = reloadAfterUpgrade(reload);
});

afterEach(() => stop());

test('loads the new page once when a file of the old one is gone', async () => {
  global.fetch = jest.fn().mockResolvedValue({ status: 404 });
  fail('/_next/static/chunks/player.js');
  await settle();
  fail('/_next/static/chunks/player.js');
  await settle();
  expect(reload).toHaveBeenCalledTimes(1);
});

test('keeps the page when only the connection is gone', async () => {
  global.fetch = jest.fn().mockRejectedValue(new TypeError('Failed to fetch'));
  fail('/_next/static/chunks/player.js');
  await settle();
  expect(reload).not.toHaveBeenCalled();
});

test('keeps the page when the file is there after all, or is not ours', async () => {
  global.fetch = jest.fn().mockResolvedValue({ status: 200 });
  fail('/_next/static/chunks/player.js');
  fail('https://example.com/custom.js');
  await settle();
  expect(global.fetch).toHaveBeenCalledTimes(1);
  expect(reload).not.toHaveBeenCalled();
});
