import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { createStore, Provider } from 'jotai';
import { ReactElement, ReactNode, useState } from 'react';
import { TextEncoder } from 'util';
import { CodeInput } from '../components/platform/account/CodeInput/CodeInput';
import { codeSentAtAtom } from '../components/platform/account/codeSent';
import { platformInfoAtom, sessionAtom } from '../components/platform/session';
import { ToastStackProvider } from '../components/arc/toast-stack/toast-stack';
import { PlatformInfo, PlatformSession } from '../interfaces/platform';
import ForgotPage from '../pages/forgot';
import SettingsPage from '../pages/settings/index';
import LevelPage from '../pages/level';
import ResetPage from '../pages/reset';
import SignInPage from '../pages/signin';
import SignUpPage from '../pages/signup';
import VerifyPage from '../pages/verify';

const mockRouter = {
  isReady: true,
  pathname: '/signin',
  asPath: '/signin/',
  query: {} as Record<string, string>,
  push: jest.fn().mockResolvedValue(true),
  replace: jest.fn().mockResolvedValue(true),
  prefetch: jest.fn().mockResolvedValue(undefined),
  beforePopState: jest.fn(),
  events: { on: jest.fn(), off: jest.fn() },
};
jest.mock('next/router', () => ({ useRouter: () => mockRouter }));

const info: PlatformInfo = {
  name: 'DJL Stream',
  signupsOpen: true,
  emailEnabled: true,
  streaming: 0,
  watching: 0,
  operator: { name: '', address: '', contact: '', law: '', privacyPerson: '', privacyContact: '' },
};
const signedIn: PlatformSession = {
  isLive: false,
  account: {
    id: 'a1',
    username: 'anna',
    email: 'anna@example.com',
    emailVerified: true,
    bio: '',
    links: [],
    language: '',
    theme: '',
    createdAt: '2026-01-01T00:00:00Z',
  },
};

type Answer = { status?: number; body?: unknown };
type Sent = { method: string; path: string; body: any };

// Answers requests by path. A list gives one answer after the other.
const serve = (answers: Record<string, Answer | Answer[]>) => {
  const sent: Sent[] = [];
  global.fetch = jest.fn(async (url: string, options: RequestInit = {}) => {
    const path = url.replace('/api', '').split('?')[0];
    sent.push({
      method: options.method,
      path,
      body: options.body && JSON.parse(options.body as string),
    });
    const found = answers[path];
    const { status = 200, body = {} } = (Array.isArray(found) ? found.shift() : found) ?? {};
    return { ok: status < 400, status, json: async () => body };
  }) as unknown as typeof fetch;
  return { sent, to: (path: string) => sent.filter(request => request.path === path) };
};

const challenge = { salt: 's.', challenge: 'c', maxNumber: 10, signature: 'sig' };
const proof = { salt: 's.', challenge: 'c', number: 7, signature: 'sig' };

// Finds the number at once.
class FakeWorker {
  onmessage: (event: { data: number }) => void;

  terminate = jest.fn();

  postMessage() {
    this.onmessage({ data: 7 });
  }
}

const makeStore = (session: PlatformSession | null) => {
  const store = createStore();
  store.set(sessionAtom, session);
  store.set(platformInfoAtom, info);
  return store;
};

const within = (store: ReturnType<typeof makeStore>, page: ReactNode) => (
  <Provider store={store}>
    <ToastStackProvider>{page}</ToastStackProvider>
  </Provider>
);

const show = (page: ReactNode, session: PlatformSession | null = { isLive: false }) => {
  const store = makeStore(session);
  render(within(store, page));
  return store;
};

const type = (label: RegExp, value: string) =>
  fireEvent.input(screen.getByLabelText(label), { target: { value } });

beforeEach(() => {
  jest.clearAllMocks();
  mockRouter.query = {};
  (global as any).Worker = FakeWorker;
  window.localStorage.clear();
  jest.useFakeTimers();
});
afterEach(() => jest.useRealTimers());

const pass = (milliseconds: number) =>
  act(async () => {
    await jest.advanceTimersByTimeAsync(milliseconds);
  });

const fillSignUp = async () => {
  type(/^Email address/, 'sam@example.com');
  type(/^Username/, 'sam_plays');
  type(/^Password$/, 'lamp-over-the-decks');
  fireEvent.click(screen.getByRole('checkbox'));
  await pass(2000);
};

describe('signing up', () => {
  const page = () => <SignUpPage />;

  it('says what is missing and goes to the first field of it', async () => {
    serve({});
    show(page());
    fireEvent.click(screen.getByRole('button', { name: 'Sign up' }));
    await pass(0);
    expect(document.activeElement).toBe(screen.getByLabelText(/^Email address/));
    expect(screen.getAllByText('Fill this in.')).toHaveLength(3);
    expect(screen.getByText('Accept the terms to continue.')).toBeTruthy();
  });

  it('leads to the privacy policy without another checkbox', () => {
    serve({});
    show(page());
    const link = screen.getByRole('link', { name: 'Privacy policy' });
    expect(link.getAttribute('href')).toBe('/legal/privacy');
    // Beside the form, so that nothing typed is lost.
    expect(link.getAttribute('target')).toBe('_blank');
    expect(screen.getAllByRole('checkbox')).toHaveLength(1);
  });

  it('sends a solved challenge and goes on to the code', async () => {
    mockRouter.query = { next: '/hana' };
    const session = {
      ...signedIn,
      account: { ...signedIn.account, emailVerified: false },
    };
    const server = serve({
      '/account/challenge': { body: challenge },
      '/account/availability': { body: { available: true } },
      '/account/signup': { status: 201, body: session },
    });
    show(page());
    await fillSignUp();
    expect(screen.getByText(/localhost\/sam_plays/)).toBeTruthy();
    fireEvent.click(screen.getByRole('button', { name: 'Sign up' }));
    await pass(0);
    expect(server.to('/account/signup')[0].body).toEqual({
      email: 'sam@example.com',
      username: 'sam_plays',
      password: 'lamp-over-the-decks',
      acceptTerms: true,
      website: '',
      language: 'en',
      proof,
    });
    expect(mockRouter.replace).toHaveBeenCalledWith('/verify?next=%2Fhana');
  });

  it('shows a refusal at its field and has a new challenge ready', async () => {
    const server = serve({
      '/account/challenge': { body: challenge },
      '/account/availability': { body: { available: true } },
      '/account/signup': {
        status: 409,
        body: { code: 'email_taken', message: 'taken', field: 'email' },
      },
    });
    show(page());
    await fillSignUp();
    fireEvent.click(screen.getByRole('button', { name: 'Sign up' }));
    await pass(0);
    const email = screen.getByLabelText(/^Email address/);
    expect(email.getAttribute('aria-invalid')).toBe('true');
    expect(document.activeElement).toBe(email);
    expect(screen.getByText('There already is an account with this email address.')).toBeTruthy();
    expect(server.to('/account/challenge')).toHaveLength(2);
    expect(mockRouter.replace).not.toHaveBeenCalled();
  });

  it('tells that a username is taken while it is typed, and asks once', async () => {
    const server = serve({
      '/account/challenge': { body: challenge },
      '/account/availability': { body: { available: false, code: 'taken' } },
    });
    show(page());
    ['han', 'hana', 'hana1'].forEach(name => type(/^Username/, name));
    await pass(400);
    expect(server.to('/account/availability')).toHaveLength(1);
    expect(screen.getByText('Somebody already has this username.')).toBeTruthy();
  });

  it('hides the field for programs from people', () => {
    serve({});
    show(page());
    const trap = document.querySelector<HTMLInputElement>('input[name=website]');
    expect(trap.tabIndex).toBe(-1);
    expect(trap.closest('[aria-hidden=true]')).toBeTruthy();
    expect(screen.queryByRole('textbox', { name: 'Website' })).toBeNull();
  });
});

describe('a page whose scripts come late', () => {
  const renderToString = (tree: ReactElement): string => {
    // Not there in jsdom, and needed as soon as the module loads.
    global.TextEncoder = TextEncoder as typeof global.TextEncoder;
    // It complains about every layout effect, and those run in the browser.
    const complaints = jest.spyOn(console, 'error').mockImplementation(() => undefined);
    /* eslint-disable-next-line @typescript-eslint/no-require-imports */
    const html = require('react-dom/server').renderToString(tree);
    complaints.mockRestore();
    return html;
  };

  // Shows what the server sent, lets somebody fill it in, and starts the scripts.
  const showLate = (page: ReactNode, fill: (form: HTMLFormElement) => void) => {
    const tree = within(makeStore({ isLive: false }), page);
    const container = document.createElement('div');
    document.body.append(container);
    container.innerHTML = renderToString(tree);
    fill(container.querySelector('form'));
    render(tree, { container, hydrate: true });
  };

  it('keeps what was typed until then', async () => {
    const server = serve({ '/account/signin': { body: signedIn } });
    showLate(<SignInPage />, form => {
      form.querySelector<HTMLInputElement>('[name=username]').value = 'anna';
      form.querySelector<HTMLInputElement>('[name=password]').value = 'secret-enough';
    });
    await pass(0);
    fireEvent.click(screen.getByRole('button', { name: 'Sign in' }));
    await pass(0);
    expect(server.to('/account/signin')[0].body).toEqual({
      login: 'anna',
      password: 'secret-enough',
    });
  });

  it('keeps the accepted terms and the code', async () => {
    serve({});
    showLate(<SignUpPage />, form => {
      form.querySelector<HTMLInputElement>('[type=checkbox]').checked = true;
    });
    await pass(0);
    expect(screen.getByRole<HTMLInputElement>('checkbox').checked).toBe(true);
    cleanup();
    showLate(<ResetPage />, form => {
      form.querySelector<HTMLInputElement>('[name=code]').value = 'K7M2Q';
    });
    await pass(0);
    expect(screen.getByLabelText<HTMLInputElement>(/^Code from/).value).toBe('K7M2Q');
  });

  it.each([
    ['sign in', <SignInPage />],
    ['sign up', <SignUpPage />],
    ['ask for a code', <ForgotPage />],
    ['choose a password', <ResetPage />],
  ])('does not put a password in the address: %s', (_, page) => {
    const html = renderToString(within(makeStore({ isLive: false }), page));
    expect(html).toContain('<form method="dialog"');
  });
});

describe('leaving while the challenge is solved', () => {
  it('ends the worker and sends nothing more', async () => {
    const workers: SlowWorker[] = [];
    class SlowWorker {
      terminate = jest.fn();

      postMessage = jest.fn();

      constructor() {
        workers.push(this);
      }
    }
    (global as any).Worker = SlowWorker;
    const server = serve({
      '/account/challenge': { body: challenge },
      '/account/availability': { body: { available: true } },
    });
    show(<SignUpPage />);
    await fillSignUp();
    fireEvent.click(screen.getByRole('button', { name: 'Sign up' }));
    await pass(0);
    expect(workers).toHaveLength(1);
    cleanup();
    await pass(5000);
    expect(workers[0].terminate).toHaveBeenCalled();
    expect(workers).toHaveLength(1);
    expect(server.to('/account/challenge')).toHaveLength(1);
    expect(server.to('/account/signup')).toHaveLength(0);
  });
});

describe('the level page', () => {
  const level = {
    level: 7,
    xp: 2360,
    levelStartXp: 2100,
    nextLevelXp: 2800,
    streakDays: 4,
    canClaim: true,
    nextReward: 100,
  };
  const details = (summary: object) => ({
    summary: { ...level, ...summary },
    longestStreak: 9,
    today: [],
    claimedDays: [],
  });

  it('gives newer numbers to the session, and follows it when that is ahead', async () => {
    const server = serve({
      '/account/level': [
        { body: details({ xp: 2400 }) },
        { body: details({ xp: 2500, canClaim: false }) },
      ],
    });
    const store = show(<LevelPage />, { ...signedIn, level });
    await pass(0);
    expect(store.get(sessionAtom).level.xp).toBe(2400);
    expect(server.to('/account/level')).toHaveLength(1);
    // Claimed in the account menu.
    await act(async () =>
      store.set(sessionAtom, { ...signedIn, level: { ...level, xp: 2500, canClaim: false } }),
    );
    await pass(0);
    expect(server.to('/account/level')).toHaveLength(2);
    expect(screen.queryByRole('button', { name: /^Claim/ })).toBeNull();
  });
});

describe('signing in', () => {
  const signIn = async (password = 'secret-enough') => {
    type(/^Username or email address/, 'anna');
    type(/^Password$/, password);
    fireEvent.click(screen.getByRole('button', { name: 'Sign in' }));
    await pass(0);
  };

  it('goes where the address asks, on this site only', async () => {
    mockRouter.query = { next: '/settings/' };
    serve({ '/account/signin': { body: signedIn } });
    show(<SignInPage />);
    await signIn();
    expect(mockRouter.replace).toHaveBeenCalledWith('/settings/');
  });

  it('does not go to another site', async () => {
    mockRouter.query = { next: '//evil.com' };
    serve({ '/account/signin': { body: signedIn } });
    show(<SignInPage />);
    await signIn();
    expect(mockRouter.replace).toHaveBeenCalledWith('/');
  });

  it('solves a challenge by itself when the server wants one', async () => {
    const server = serve({
      '/account/challenge': { body: challenge },
      '/account/signin': [
        { status: 403, body: { code: 'proof_required', message: '' } },
        { body: signedIn },
      ],
    });
    show(<SignInPage />);
    await signIn();
    expect(screen.getByText('Checking that you are a person')).toBeTruthy();
    // The server refuses a solution that comes at once.
    expect(server.to('/account/signin')).toHaveLength(1);
    await pass(2000);
    expect(server.to('/account/signin')[1].body.proof).toEqual(proof);
    expect(mockRouter.replace).toHaveBeenCalledWith('/');
  });

  it('gets another challenge when a solution does not count', async () => {
    const server = serve({
      '/account/challenge': { body: challenge },
      '/account/signin': [
        { status: 403, body: { code: 'proof_required', message: '' } },
        { status: 403, body: { code: 'proof_invalid', message: '' } },
        { body: signedIn },
      ],
    });
    show(<SignInPage />);
    await signIn();
    await pass(4000);
    expect(server.to('/account/challenge')).toHaveLength(2);
    expect(mockRouter.replace).toHaveBeenCalledWith('/');
  });

  it('has a solution ready for the next attempt once the server wanted one', async () => {
    const wrong = { status: 401, body: { code: 'wrong_credentials', message: '' } };
    const server = serve({
      '/account/challenge': { body: challenge },
      '/account/signin': [
        { status: 403, body: { code: 'proof_required', message: '' } },
        wrong,
        { body: signedIn },
      ],
    });
    show(<SignInPage />);
    await signIn();
    await pass(4000);
    expect(screen.getByText(/is not right/)).toBeTruthy();
    await signIn('right-this-time');
    expect(screen.queryByText('Checking that you are a person')).toBeNull();
    expect(server.to('/account/signin')).toHaveLength(3);
    expect(server.to('/account/signin')[2].body.proof).toEqual(proof);
  });

  it('takes the language and theme of the account on a new device only', async () => {
    const german = {
      ...signedIn,
      account: { ...signedIn.account, language: 'de', theme: 'light' },
    };
    serve({ '/account/signin': { body: german } });
    window.localStorage.setItem('djl-language', 'fr');
    show(<SignInPage />);
    await signIn();
    await waitFor(() => expect(window.localStorage.getItem('djl-ui-theme')).toBe('light'));
    expect(window.localStorage.getItem('djl-language')).toBe('fr');
  });
});

describe('pages for people with an account', () => {
  it('send guests to sign in, once it is known that they are', async () => {
    mockRouter.asPath = '/settings/';
    serve({});
    const store = show(<SettingsPage />, null);
    expect(mockRouter.replace).not.toHaveBeenCalled();
    expect(screen.queryByText('About you')).toBeNull();
    act(() => store.set(sessionAtom, { isLive: false }));
    expect(mockRouter.replace).toHaveBeenCalledWith('/signin?next=%2Fsettings%2F');
    mockRouter.asPath = '/signin/';
  });
});

describe('confirming an address', () => {
  const waiting = {
    ...signedIn,
    account: { ...signedIn.account, pendingEmail: 'new@example.com' },
  };

  it('sends the code when the last digit is there, for the address that waits', async () => {
    mockRouter.query = { next: '/browse/' };
    const server = serve({ '/account/verify': { body: signedIn } });
    show(<VerifyPage />, waiting);
    expect(screen.getByText(/new@example\.com/)).toBeTruthy();
    type(/^Code from the email/, 'Your code: 123 456');
    await pass(0);
    expect(server.to('/account/verify')[0].body).toEqual({ code: '123456' });
    expect(mockRouter.replace).toHaveBeenCalledWith('/browse/');
  });

  it('finds out until when once the mail server took the code', async () => {
    const account = { ...signedIn.account, emailVerified: false };
    const confirmBy = '2026-01-31T12:00:00Z';
    serve({
      '/account/session': [
        { body: { ...signedIn, account } },
        { body: { ...signedIn, account: { ...account, confirmBy } } },
      ],
    });
    show(<VerifyPage />, { ...signedIn, account });
    await pass(3000);
    expect(screen.queryByText(/is deleted/)).toBeNull();
    await pass(12_000);
    expect(screen.getByText(/by January 31, 2026, your account is deleted/)).toBeTruthy();
  });

  it('says until when, if the account is deleted after that', () => {
    serve({});
    const { account } = signedIn;
    show(<VerifyPage />, { ...signedIn, account: { ...account, emailVerified: false } });
    expect(screen.queryByText(/is deleted/)).toBeNull();
    cleanup();
    const confirmBy = '2026-01-31T12:00:00Z';
    show(<VerifyPage />, { ...signedIn, account: { ...account, emailVerified: false, confirmBy } });
    expect(
      screen.getByText(/confirm the address by January 31, 2026, your account is deleted/),
    ).toBeTruthy();
  });

  it('keeps the page and says that a code is wrong', async () => {
    serve({ '/account/verify': { status: 400, body: { code: 'code_invalid', field: 'code' } } });
    show(<VerifyPage />, waiting);
    type(/^Code from the email/, '999999');
    await pass(0);
    expect(screen.getByText('The code is not right.')).toBeTruthy();
    expect(mockRouter.replace).not.toHaveBeenCalled();
  });

  it('sends a code again that did not get there', async () => {
    const server = serve({
      '/account/verify': [{ status: 503, body: null }, { body: signedIn }],
    });
    show(<VerifyPage />, waiting);
    type(/^Code from the email/, '123456');
    await pass(0);
    expect(screen.getByText(/The server can't be reached/)).toBeTruthy();
    fireEvent.click(screen.getByRole('button', { name: 'Try again' }));
    await pass(0);
    expect(server.to('/account/verify')[1].body).toEqual({ code: '123456' });
    expect(mockRouter.replace).toHaveBeenCalledWith('/');
  });

  it('comes back here after signing in', () => {
    mockRouter.asPath = '/verify/?next=/hana/';
    serve({});
    show(<VerifyPage />);
    expect(mockRouter.replace).toHaveBeenCalledWith(
      '/signin?next=%2Fverify%2F%3Fnext%3D%2Fhana%2F',
    );
    mockRouter.asPath = '/signin/';
  });

  it('offers a new code at once when none was sent lately', async () => {
    const server = serve({ '/account/verify/resend': { status: 204 } });
    show(<VerifyPage />, waiting);
    const button = screen.getByRole('button', { name: 'Send a new code' });
    fireEvent.click(button);
    fireEvent.click(button);
    await pass(0);
    expect(server.to('/account/verify/resend')).toHaveLength(1);
    expect(screen.getByRole('button', { name: /New code in 1:00/ })).toBeTruthy();
  });

  it('offers a new code a minute after the last one', async () => {
    const server = serve({ '/account/verify/resend': { status: 204 } });
    const store = makeStore(waiting);
    store.set(codeSentAtAtom, Date.now());
    render(within(store, <VerifyPage />));
    expect(screen.getByRole('button', { name: /New code in 1:00/ }).hasAttribute('disabled')).toBe(
      true,
    );
    await pass(61_000);
    fireEvent.click(screen.getByRole('button', { name: 'Send a new code' }));
    await pass(0);
    expect(server.to('/account/verify/resend')).toHaveLength(1);
    expect(screen.getByRole('button', { name: /New code in/ })).toBeTruthy();
  });
});

describe('forgetting the password', () => {
  it('takes the address along, to the code and back', async () => {
    const server = serve({
      '/account/challenge': { body: challenge },
      '/account/password/forgot': { status: 204 },
    });
    const store = makeStore({ isLive: false });
    const { rerender } = render(within(store, <SignInPage />));
    type(/^Username or email address/, ' anna@example.com ');
    fireEvent.click(screen.getByRole('link', { name: 'Forgot your password?' }));
    rerender(within(store, <ForgotPage />));
    const email = () => screen.getByLabelText<HTMLInputElement>(/^Email address/);
    expect(email().value).toBe('anna@example.com');
    fireEvent.click(screen.getByRole('button', { name: 'Send code' }));
    await pass(0);
    expect(screen.getByText('Checking that you are a person')).toBeTruthy();
    await pass(2000);
    expect(server.to('/account/password/forgot')[0].body.email).toBe('anna@example.com');
    expect(mockRouter.push).toHaveBeenCalledWith('/reset');
    rerender(within(store, <ResetPage />));
    expect(email().readOnly).toBe(true);
    rerender(within(store, <ForgotPage />));
    expect(email().value).toBe('anna@example.com');
  });

  it('sends a whole code only, however it is typed', async () => {
    const server = serve({ '/account/password/reset': { body: signedIn } });
    show(<ResetPage />);
    const code = screen.getByLabelText<HTMLInputElement>(/^Code from the email/);
    type(/^Email address/, 'anna@example.com');
    type(/^New password/, 'lamp-over-the-decks');
    const send = async () => {
      fireEvent.click(screen.getByRole('button', { name: 'Change password' }));
      await pass(0);
    };
    await send();
    expect(screen.getByText('Fill this in.')).toBeTruthy();
    type(/^Code from the email/, 'K7M2Q-9XT');
    await send();
    expect(screen.getByText('The code is not right.')).toBeTruthy();
    expect(document.activeElement).toBe(code);
    expect(server.sent).toHaveLength(0);
    type(/^Code from the email/, ' k7m2q 9xtrb ');
    await send();
    expect(server.to('/account/password/reset')[0].body).toEqual({
      email: 'anna@example.com',
      code: 'k7m2q 9xtrb',
      password: 'lamp-over-the-decks',
    });
  });

  it('does not take a username for an address', () => {
    serve({});
    const store = makeStore({ isLive: false });
    const { rerender } = render(within(store, <SignInPage />));
    type(/^Username or email address/, 'anna');
    fireEvent.click(screen.getByRole('link', { name: 'Forgot your password?' }));
    rerender(within(store, <ForgotPage />));
    expect(screen.getByLabelText<HTMLInputElement>(/^Email address/).value).toBe('');
  });
});

describe('the field for a code', () => {
  const onComplete = jest.fn();
  const Example = () => {
    const [value, setValue] = useState('');
    return <CodeInput value={value} onChange={setValue} onComplete={onComplete} />;
  };
  const field = () => screen.getByRole<HTMLInputElement>('textbox');

  it('takes digits of other scripts and nothing else', () => {
    render(<Example />);
    fireEvent.change(field(), { target: { value: 'a١٢۳b4' } });
    expect(field().value).toBe('1234');
    expect(onComplete).not.toHaveBeenCalled();
  });

  it('marks a digit with the arrow keys, so that typing replaces it', () => {
    render(<Example />);
    fireEvent.change(field(), { target: { value: '1239' } });
    fireEvent.keyDown(field(), { key: 'ArrowLeft' });
    fireEvent.keyDown(field(), { key: 'ArrowLeft' });
    expect([field().selectionStart, field().selectionEnd]).toEqual([2, 3]);
    fireEvent.keyDown(field(), { key: 'End' });
    expect(field().selectionStart).toBe(4);
  });
});
