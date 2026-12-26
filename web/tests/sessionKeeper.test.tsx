import { act, renderHook } from '@testing-library/react';
import { createStore, Provider } from 'jotai';
import { ReactNode } from 'react';
import { useSession, useSessionKeeper } from '../components/platform/session';
import { platformApi, PlatformApiError } from '../services/platform-api';

const mockFetch = jest.fn();
global.fetch = mockFetch as unknown as typeof fetch;

const signedIn = { isLive: false, account: { id: '1', username: 'anna' } };

const answer = (status: number, body?: object) => ({
  ok: status < 400,
  status,
  statusText: '',
  json: async () => {
    if (!body) throw new SyntaxError('not JSON');
    return body;
  },
});

const setVisible = () =>
  act(async () => {
    document.dispatchEvent(new Event('visibilitychange'));
  });

const keep = () => {
  const store = createStore();
  const wrapper = ({ children }: { children: ReactNode }) => (
    <Provider store={store}>{children}</Provider>
  );
  return renderHook(
    () => {
      useSessionKeeper();
      return useSession();
    },
    { wrapper },
  );
};

beforeEach(() => {
  jest.useFakeTimers();
  mockFetch.mockReset();
});

afterEach(() => {
  jest.useRealTimers();
});

describe('who is signed in', () => {
  test('stays unknown while the server fails, and is found out once it answers', async () => {
    mockFetch
      .mockResolvedValueOnce(answer(503))
      .mockRejectedValueOnce(new TypeError('no connection'))
      .mockResolvedValue(answer(200, signedIn));
    const { result } = keep();
    await act(async () => {});
    expect(result.current.known).toBe(false);

    await act(async () => jest.advanceTimersByTimeAsync(2_000));
    expect(result.current.known).toBe(false);

    await act(async () => jest.advanceTimersByTimeAsync(4_000));
    expect(result.current.account.username).toBe('anna');
    expect(mockFetch).toHaveBeenCalledTimes(3);

    // It is settled then.
    await act(async () => jest.advanceTimersByTimeAsync(120_000));
    expect(mockFetch).toHaveBeenCalledTimes(3);
  });

  test('is a guest only when the server says so', async () => {
    mockFetch.mockResolvedValue(answer(200, { isLive: false }));
    const { result } = keep();
    await act(async () => {});
    expect(result.current).toMatchObject({ known: true, account: undefined });
  });

  test('is noticed to have ended when any request says so', async () => {
    mockFetch.mockResolvedValueOnce(answer(200, signedIn));
    const { result } = keep();
    await act(async () => {});
    expect(result.current.account.username).toBe('anna');

    mockFetch.mockResolvedValueOnce(answer(401, { code: 'wrong_password', message: '' }));
    await act(async () => {
      await platformApi.changePassword({ current: 'x', password: 'y' }).catch(() => undefined);
    });
    expect(result.current.account.username).toBe('anna');

    mockFetch.mockResolvedValueOnce(answer(401, { code: 'signed_out', message: '' }));
    await act(async () => {
      await platformApi.getLevel().catch(() => undefined);
    });
    expect(result.current).toMatchObject({ known: true, account: undefined });
  });

  test('is asked again when somebody comes back after a while, and kept if that fails', async () => {
    mockFetch.mockResolvedValueOnce(answer(200, signedIn));
    const { result } = keep();
    await act(async () => {});

    await setVisible();
    expect(mockFetch).toHaveBeenCalledTimes(1);

    await act(async () => jest.advanceTimersByTimeAsync(4 * 60_000));
    mockFetch.mockResolvedValue(answer(502));
    await setVisible();
    expect(mockFetch).toHaveBeenCalledTimes(2);
    expect(result.current.account.username).toBe('anna');
  });
});

describe('an answer that is not from our own code', () => {
  test.each([
    [429, 'too_many_attempts'],
    [413, 'too_large'],
    [502, 'offline'],
    [404, 'not_found'],
    [500, 'internal'],
  ])('%s means %s', async (status, code) => {
    mockFetch.mockResolvedValue(answer(status));
    const error = await platformApi.getCategories().catch(reason => reason);
    expect(error).toBeInstanceOf(PlatformApiError);
    expect(error).toMatchObject({ status, code });
  });
});
