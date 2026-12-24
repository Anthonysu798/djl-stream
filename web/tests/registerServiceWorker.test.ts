import { registerServiceWorker } from '../utils/registerServiceWorker';

const register = jest.fn(() => Promise.resolve());

function setReadyState(state: DocumentReadyState) {
  Object.defineProperty(document, 'readyState', { value: state, configurable: true });
}

beforeEach(() => {
  register.mockClear();
  Object.defineProperty(navigator, 'serviceWorker', { value: { register }, configurable: true });
  jest.useFakeTimers();
});

afterEach(() => {
  jest.useRealTimers();
  delete (window as any).requestIdleCallback;
});

test('waits for the page to load and the browser to be idle', () => {
  let idle: () => void = () => {};
  (window as any).requestIdleCallback = jest.fn(callback => {
    idle = callback;
  });
  setReadyState('loading');

  registerServiceWorker();
  expect((window as any).requestIdleCallback).not.toHaveBeenCalled();

  window.dispatchEvent(new Event('load'));
  expect(register).not.toHaveBeenCalled();

  idle();
  expect(register.mock.calls).toEqual([['/sw.js', { updateViaCache: 'none' }]]);
});

test('works in browsers without an idle callback', () => {
  setReadyState('complete');

  registerServiceWorker();
  expect(register).not.toHaveBeenCalled();

  jest.runAllTimers();
  expect(register).toHaveBeenCalledTimes(1);
});
