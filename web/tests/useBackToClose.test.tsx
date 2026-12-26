import { act, renderHook } from '@testing-library/react';
import { useBackToClose } from '../utils/useBackToClose';

const watchers: { onclose: (() => void) | null; destroy: jest.Mock }[] = [];
class CloseWatcherMock {
  onclose = null;

  destroy = jest.fn();

  constructor() {
    watchers.push(this);
  }
}

const usePointer = (kind: string) =>
  (window.matchMedia as jest.Mock).mockImplementation((query: string) => ({
    matches: query === `(pointer: ${kind})`,
  }));

beforeEach(() => {
  watchers.length = 0;
  Object.assign(window, { CloseWatcher: CloseWatcherMock });
  usePointer('coarse');
});

test('the back button of a phone closes what is open', () => {
  const close = jest.fn();
  const { rerender } = renderHook(({ isOpen }) => useBackToClose(isOpen, close), {
    initialProps: { isOpen: false },
  });
  expect(watchers).toHaveLength(0);

  rerender({ isOpen: true });
  act(() => watchers[0].onclose());
  expect(close).toHaveBeenCalledTimes(1);

  rerender({ isOpen: false });
  expect(watchers[0].destroy).toHaveBeenCalled();
  expect(watchers).toHaveLength(1);
});

test('a keyboard and browsers without it are left alone', () => {
  usePointer('fine');
  renderHook(() => useBackToClose(true, jest.fn()));
  expect(watchers).toHaveLength(0);

  usePointer('coarse');
  Object.assign(window, { CloseWatcher: undefined });
  expect(() => renderHook(() => useBackToClose(true, jest.fn()))).not.toThrow();
});
