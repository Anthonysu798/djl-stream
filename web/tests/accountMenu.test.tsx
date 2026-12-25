import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { createStore, Provider } from 'jotai';
import { AccountMenu } from '../components/platform/AccountMenu/AccountMenu';
import { sessionAtom } from '../components/platform/session';
import { ToastStackProvider } from '../components/arc/toast-stack/toast-stack';
import { PlatformSession } from '../interfaces/platform';
import { showLanguage } from '../utils/i18n';

const mockRouter = {
  pathname: '/browse',
  asPath: '/browse/',
  push: jest.fn().mockResolvedValue(true),
  prefetch: jest.fn().mockResolvedValue(undefined),
};
jest.mock('next/router', () => ({ useRouter: () => mockRouter }));

const level = {
  level: 7,
  xp: 2360,
  levelStartXp: 2100,
  nextLevelXp: 2800,
  streakDays: 4,
  canClaim: true,
  nextReward: 100,
};
const session: PlatformSession = {
  isLive: false,
  chatAccessToken: 'token',
  level,
  account: {
    id: 'a1',
    username: 'anna',
    email: 'anna@example.com',
    emailVerified: true,
    bio: '',
    links: [],
    language: 'en',
    theme: 'dark',
    createdAt: '2026-01-01T00:00:00Z',
  },
};

const serve = (answers: Record<string, unknown>) => {
  global.fetch = jest.fn(async (url: string) => {
    const body = answers[url.replace('/api', '')];
    return { ok: true, status: body ? 200 : 204, json: async () => body };
  }) as unknown as typeof fetch;
};

const press = (key: string) => fireEvent.keyDown(document.activeElement, { key });
const focused = () => document.activeElement.textContent;

const show = () => {
  const store = createStore();
  store.set(sessionAtom, session);
  render(
    <Provider store={store}>
      <ToastStackProvider>
        <AccountMenu />
      </ToastStackProvider>
    </Provider>,
  );
  const button = screen.getByRole('button', { name: 'Account: anna' });
  button.focus();
  // Enter and Space click a button without a pointer.
  fireEvent.click(button, { detail: 0 });
  return { store, button };
};

beforeEach(async () => {
  jest.clearAllMocks();
  // One of the tests chooses another language.
  await showLanguage('en');
  serve({});
  // A mouse, so that the search of the languages takes the focus.
  (window.matchMedia as jest.Mock).mockImplementation((query: string) => ({
    matches: query === '(pointer: fine)',
    media: query,
    addEventListener: jest.fn(),
    removeEventListener: jest.fn(),
    addListener: jest.fn(),
    removeListener: jest.fn(),
  }));
});

describe('the account menu', () => {
  it('goes through its items with the keyboard, and gives the focus back', async () => {
    const { button } = show();
    expect(screen.getByRole('dialog', { name: 'Account' })).toBeTruthy();
    expect(focused()).toBe('Claim 100 XP');
    press('ArrowDown');
    expect(focused()).toBe('Your channel');
    press('End');
    expect(focused()).toBe('Sign out');
    press('ArrowDown');
    expect(focused()).toBe('Claim 100 XP');
    press('ArrowUp');
    expect(focused()).toBe('Sign out');
    press('Home');
    expect(focused()).toBe('Claim 100 XP');
    press('Escape');
    expect(document.activeElement).toBe(button);
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull(), { timeout: 4000 });
  });

  it('opens with the arrow key', () => {
    const { button } = show();
    press('Escape');
    fireEvent.keyDown(button, { key: 'ArrowDown' });
    expect(button.getAttribute('aria-expanded')).toBe('true');
  });

  it('moves the focus into the languages and back', async () => {
    show();
    fireEvent.click(screen.getByRole('button', { name: /^Language/ }));
    const search = screen.getByRole('combobox', { name: 'Search languages' });
    expect(document.activeElement).toBe(search);
    expect(screen.getByRole('option', { name: 'English', selected: true })).toBeTruthy();
    press('Escape');
    expect(document.activeElement).toBe(screen.getByRole('button', { name: /^Language/ }));
  });

  it('finds a language, shows the site in it and keeps it with the account', async () => {
    show();
    fireEvent.click(screen.getByRole('button', { name: /^Language/ }));
    const search = screen.getByRole('combobox', { name: 'Search languages' });
    fireEvent.change(search, { target: { value: 'espanol' } });
    const options = screen.getAllByRole('option');
    expect(options.map(option => option.querySelector('bdi').lang)).toEqual(['es', 'es-419']);
    await act(async () => {
      press('Enter');
    });
    await waitFor(() => expect(window.localStorage.getItem('djl-language')).toBe('es'));
    await waitFor(() =>
      expect(global.fetch).toHaveBeenCalledWith(
        '/api/account/preferences',
        expect.objectContaining({ method: 'PUT', body: '{"language":"es"}' }),
      ),
    );
  });

  it('marks each name with its own language, also where the browser has no data for it', () => {
    const known = jest.spyOn(Intl.DateTimeFormat, 'supportedLocalesOf').mockReturnValue([]);
    show();
    fireEvent.click(screen.getByRole('button', { name: /^Language/ }));
    expect(screen.getByText('Shqip').lang).toBe('sq');
    expect(screen.getByText('繁體中文').lang).toBe('zh-TW');
    known.mockRestore();
  });

  it('leaves Enter and Escape to a character that is being composed', () => {
    show();
    fireEvent.click(screen.getByRole('button', { name: /^Language/ }));
    const search = screen.getByRole('combobox', { name: 'Search languages' });
    fireEvent.change(search, { target: { value: '한국' } });
    fireEvent.keyDown(search, { key: 'Enter', isComposing: true });
    fireEvent.keyDown(search, { key: 'Escape', isComposing: true });
    expect(document.activeElement).toBe(search);
    expect(global.fetch).not.toHaveBeenCalled();
  });

  it('claims the reward in place', async () => {
    // Some XP came from watching since the page was opened.
    serve({
      '/account/level/claim': {
        summary: { ...level, xp: 2540, streakDays: 5, canClaim: false, nextReward: 110 },
        longestStreak: 5,
        today: [{ source: 'daily', xp: 100, limit: 100 }],
        claimedDays: [],
      },
    });
    const { store } = show();
    await act(async () => {
      fireEvent.click(screen.getByRole('button', { name: /100 XP/ }));
    });
    expect(screen.getByRole('dialog')).toBeTruthy();
    expect(screen.queryByRole('button', { name: /100 XP/ })).toBeNull();
    expect(store.get(sessionAtom).level.xp).toBe(2540);
    expect(store.get(sessionAtom).chatAccessToken).toBe('token');
  });

  it('sends quick choices one after the other, and only the latest', async () => {
    const { store } = show();
    const answers: ((account: object) => void)[] = [];
    const bodies: string[] = [];
    global.fetch = jest.fn((_url: string, { body }: { body: string }) => {
      bodies.push(body);
      return new Promise(resolve => {
        answers.push(account => resolve({ ok: true, status: 200, json: async () => account }));
      });
    }) as unknown as typeof fetch;
    const theme = () => screen.getByRole('button', { name: /^Theme/ });
    const answer = (value: string) =>
      act(async () => answers.shift()({ ...session.account, theme: value }));

    await act(async () => {
      fireEvent.click(theme());
    });
    await act(async () => {
      fireEvent.click(theme());
    });
    await act(async () => {
      fireEvent.click(theme());
    });
    expect(bodies).toHaveLength(1);
    const last = document.documentElement.dataset.theme;
    await answer('dark');
    expect(bodies).toHaveLength(2);
    expect(JSON.parse(bodies[1])).toEqual({ theme: last });
    await answer(last);
    expect(bodies).toHaveLength(2);
    expect(store.get(sessionAtom).account.theme).toBe(last);
  });

  it('changes the theme at once', async () => {
    const { store } = show();
    serve({ '/account/preferences': { ...session.account, theme: 'light' } });
    await act(async () => {
      fireEvent.click(screen.getByRole('button', { name: /^Theme/ }));
    });
    expect(document.documentElement.dataset.theme).toBe('light');
    expect(store.get(sessionAtom).account.theme).toBe('light');
  });

  it('signs out last and forgets who it was', async () => {
    const { store } = show();
    await act(async () => {
      fireEvent.click(screen.getAllByRole('button').at(-1));
    });
    expect(global.fetch).toHaveBeenCalledWith('/api/account/signout', expect.anything());
    expect(store.get(sessionAtom)).toEqual({ isLive: false });
    expect(mockRouter.push).not.toHaveBeenCalled();
  });
});
