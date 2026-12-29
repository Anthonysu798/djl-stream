import { ReactElement, ReactNode, useState } from 'react';
import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
// eslint-disable-next-line import/no-extraneous-dependencies -- only tests use it
import axe from 'axe-core';
import { Provider } from 'jotai';
import { useHydrateAtoms } from 'jotai/utils';
import { TextEncoder } from 'util';
import { AccountsPage } from '../components/admin/platform/AccountsPage';
import { CopyrightPage } from '../components/admin/platform/CopyrightPage';
import { ReportsPage } from '../components/admin/platform/ReportsPage';
import { SettingsPage as OperatorSettings } from '../components/admin/platform/SettingsPage';
import { ToastStack, ToastStackProvider } from '../components/arc/toast-stack/toast-stack';
import { examplePage } from '../components/platform/channel/channelPage.fixture';
import {
  ChannelMessageMenu,
  ModerationContext,
} from '../components/platform/channel/ChannelMessageMenu';
import { ChannelView } from '../components/platform/channel/ChannelView';
import { ReportDialog } from '../components/platform/channel/ReportDialog';
import { ChatPage } from '../components/platform/creator/ChatPage';
import { StreamPage } from '../components/platform/creator/StreamPage';
import { platformInfoAtom, sessionAtom } from '../components/platform/session';
import { PlatformLayout, PlatformLayoutProps } from '../components/platform/Shell/PlatformLayout';
import { ChatMessage } from '../interfaces/chat-message.model';
import { ChannelCard, PlatformInfo, PlatformSession } from '../interfaces/platform';
import BrowsePage from '../pages/browse';
import FollowingPage from '../pages/following';
import ForgotPage from '../pages/forgot';
import HelpPage from '../pages/help/index';
import HomePage from '../pages/index';
import CopyrightNoticePage from '../pages/legal/copyright-notice';
import LegalPage from '../pages/legal/index';
import LevelPage from '../pages/level';
import SearchPage from '../pages/search';
import ProfilePage from '../pages/settings/index';
import SecurityPage from '../pages/settings/security';
import SignInPage from '../pages/signin';
import SignUpPage from '../pages/signup';
import VerifyPage from '../pages/verify';

// The rules of axe-core for WCAG 2.1 AA and its own advice, on what the most
// important pages are made of. jsdom draws nothing, so contrast is not looked at
// here: tokenContrast.test.ts has the colors.

const mockRouter = {
  isReady: true,
  pathname: '/',
  asPath: '/',
  query: {} as Record<string, string>,
  push: jest.fn().mockResolvedValue(true),
  replace: jest.fn().mockResolvedValue(true),
  prefetch: jest.fn().mockResolvedValue(undefined),
  beforePopState: jest.fn(),
  events: { on: jest.fn(), off: jest.fn() },
};
jest.mock('next/router', () => ({ useRouter: () => mockRouter }));
// The player and the chat, which come later than the page.
jest.mock('next/dynamic', () => () => () => null);
// It comes as an ES module, which jest does not load.
jest.mock('react-hotkeys-hook', () => ({ useHotkeys: jest.fn() }));
// These draw on a canvas, or bring a player and a socket.
jest.mock('../components/ui/Loader/Loader', () => ({
  Loader: ({ children }: { children?: ReactNode }) => <p>{children}</p>,
}));
jest.mock('../components/platform/creator/LivePreview', () => ({ LivePreview: () => null }));
jest.mock('../components/platform/creator/OwnChat', () => ({ OwnChat: () => null }));

const info: PlatformInfo = {
  name: 'DJL Stream',
  signupsOpen: true,
  emailEnabled: true,
  streaming: 1,
  watching: 12,
  operator: { name: '', address: '', contact: '', law: '', privacyPerson: '', privacyContact: '' },
  notice: { id: 'n1', text: 'The site is updated on Sunday.', linkUrl: '/help' },
};
const session: PlatformSession = {
  isLive: false,
  account: {
    id: 'a1',
    username: 'anna',
    email: 'anna@example.com',
    emailVerified: true,
    bio: 'Hello.',
    links: [{ platform: 'github', url: 'https://github.com/anna' }],
    language: '',
    theme: '',
    createdAt: '2026-01-01T00:00:00Z',
  },
};
const channel = (handle: string, more: Partial<ChannelCard> = {}): ChannelCard => ({
  id: handle,
  handle,
  name: handle,
  title: `The show of ${handle}`,
  category: { slug: 'music', name: 'Music', channels: 1, viewers: 5 },
  language: 'en',
  tags: ['chill'],
  mature: false,
  isLive: true,
  viewers: 1200,
  startedAt: '2026-01-01T00:00:00Z',
  followerCount: 10,
  ...more,
});
const live = [channel('bea'), channel('carl')];

const notice = {
  id: 'n1',
  reference: 'CN-7KQ4-M2XD',
  source: 'form',
  receivedAt: '2026-12-01T10:00:00Z',
  claimant: 'Rita Rights',
  claimantEmail: 'rita@example.com',
  channel: 'mara_paints',
  state: 'new',
  untold: false,
  keepUntil: '2027-06-01T10:00:00Z',
};

const ANSWERS: Record<string, unknown> = {
  '/platform': info,
  '/channels/bea': examplePage,
  '/channels/anna/moderation/settings': {
    rules: { ...examplePage.chat, rules: 'Be kind.' },
    blockedWords: ['spoiler'],
  },
  '/channels/': { total: 0, people: [] },
  '/channels': { total: 2, channels: live },
  '/categories': [{ slug: 'music', name: 'Music', channels: 1, viewers: 5 }],
  '/search': { channels: live, categories: [] },
  '/account/following': { total: 2, channels: live },
  '/account/sessions': [
    {
      id: 's1',
      current: true,
      createdAt: '2026-01-01T00:00:00Z',
      lastSeenAt: '2026-01-01T00:00:00Z',
      userAgent: '',
      ipAddress: '203.0.113.1',
    },
  ],
  '/creator/status': {
    isLive: false,
    reconnecting: false,
    viewers: 0,
    peakViewers: 0,
    followerCount: 0,
    serverUrl: 'rtmp://live.example.com/live',
  },
  '/creator/channel': { title: '', categorySlug: '', language: '', tags: ['chill'], mature: false },
  '/admin/platform/accounts': {
    total: 1,
    accounts: [
      {
        id: 'a2',
        username: 'mara_paints',
        email: 'mara@example.com',
        emailVerified: true,
        createdAt: '2026-01-11T08:00:00Z',
        lastSeenAt: '2026-01-12T08:00:00Z',
        suspendedReason: '',
        isLive: true,
        followerCount: 1200,
      },
    ],
  },
  '/admin/platform/reports': [
    {
      id: 'r1',
      channel: 'mara_paints',
      accountId: 'a2',
      reason: 'copyright',
      details: 'Plays a whole film.',
      reporter: 'bea',
      createdAt: '2026-01-12T08:00:00Z',
    },
  ],
  '/admin/platform/copyright-notices': { total: 1, notices: [notice] },
  '/admin/platform/copyright-notices/n1': {
    notice,
    text: 'The whole song',
    reason: '',
    owner: { username: 'mara_paints', accountId: 'a2', signedUpAt: '2026-10-01T00:00:00Z' },
    isNewerAccount: false,
    ownerLetter: { to: 'mara@example.com', subject: 'A claim', body: 'Hello mara_paints' },
    emailEnabled: true,
  },
  '/admin/platform/settings': {
    signupsOpen: true,
    maxLiveChannels: 0,
    streamServerUrl: '',
    operator: info.operator,
    smtpHost: '',
    smtpPort: 587,
    smtpSecurity: 'starttls',
    smtpUsername: '',
    smtpPasswordSet: false,
    smtpFrom: '',
  },
};

beforeAll(() => {
  Object.assign(global, {
    TextEncoder,
    ResizeObserver: class {
      observe() {}

      disconnect() {}

      unobserve() {}
    },
    IntersectionObserver: class {
      observe() {}

      disconnect() {}
    },
  });
  global.fetch = jest.fn(async (url: string) => {
    const path = String(url)
      .replace(/^\/api/, '')
      .split('?')[0];
    const key = Object.keys(ANSWERS).find(start => path === start || path === `${start}/`);
    const loose = key ?? Object.keys(ANSWERS).find(start => path.startsWith(start));
    return {
      ok: !!loose,
      status: loose ? 200 : 404,
      json: async () => (loose ? ANSWERS[loose] : { code: 'not_found', message: '' }),
      headers: new Headers(),
    } as Response;
  }) as unknown as typeof fetch;
});

beforeEach(() => {
  localStorage.clear();
  Object.assign(mockRouter, { pathname: '/', asPath: '/', query: {} });
});

const Known = ({ as, children }: { as: PlatformSession; children: ReactNode }) => {
  useHydrateAtoms([
    [sessionAtom, as],
    [platformInfoAtom, info],
  ]);
  return children;
};

// What axe-core has to say, short enough to read in a failed test.
const problems = async (without: string[] = []) => {
  const { violations } = await axe.run(document.body, {
    resultTypes: ['violations'],
    rules: {
      'color-contrast': { enabled: false },
      // The styles show either the links in the top bar or the bar for phones.
      'landmark-unique': { enabled: false },
    },
    runOnly: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'best-practice'],
  });
  return violations
    .filter(({ id }) => !without.includes(id))
    .flatMap(({ id, nodes }) => nodes.map(({ html }) => `${id}: ${html}`));
};

const show = async (page: ReactElement, as: PlatformSession = session) => {
  render(
    <Provider>
      <Known as={as}>{page}</Known>
    </Provider>,
  );
  await act(async () => {
    await new Promise(resolve => {
      setTimeout(resolve, 50);
    });
  });
};

type Page = { (): ReactElement; getLayout?: (page: ReactElement) => ReactNode };
const whole = (ThePage: Page) => <>{ThePage.getLayout(<ThePage />)}</>;
const inFrame = (page: ReactNode, frame?: PlatformLayoutProps['frame']) => (
  <PlatformLayout frame={frame}>{page}</PlatformLayout>
);
const inAdmin = (page: ReactNode) => (
  <ToastStackProvider>
    <main>{page}</main>
    <ToastStack />
  </ToastStackProvider>
);
const GUEST: PlatformSession = { isLive: false, account: null };

describe('pages without a finding', () => {
  test.each<[string, string, () => ReactElement, PlatformSession]>([
    ['start', '/', () => whole(HomePage as Page), GUEST],
    ['browse', '/browse', () => whole(BrowsePage as Page), GUEST],
    ['search', '/search', () => whole(SearchPage as Page), GUEST],
    ['following', '/following', () => whole(FollowingPage as Page), session],
    ['channel', '/channel', () => inFrame(<ChannelView handle="bea" />, 'wide'), session],
    ['sign up', '/signup', () => whole(SignUpPage as Page), GUEST],
    ['sign in', '/signin', () => whole(SignInPage as Page), GUEST],
    ['forgotten password', '/forgot', () => whole(ForgotPage as Page), GUEST],
    [
      'code from the email',
      '/verify',
      () => whole(VerifyPage as Page),
      { ...session, account: { ...session.account, emailVerified: false } },
    ],
    ['profile', '/settings', () => whole(ProfilePage as Page), session],
    ['security', '/settings/security', () => whole(SecurityPage as Page), session],
    ['level', '/level', () => whole(LevelPage as Page), session],
    ['dashboard', '/dashboard', () => inFrame(<StreamPage />), session],
    ['chat settings', '/dashboard/chat', () => inFrame(<ChatPage />), session],
    ['help', '/help', () => whole(HelpPage as Page), GUEST],
    ['legal', '/legal', () => whole(LegalPage as Page), GUEST],
    [
      'copyright notice',
      '/legal/copyright-notice',
      () => whole(CopyrightNoticePage as Page),
      GUEST,
    ],
    ['copyright notices', '/admin/platform/copyright', () => inAdmin(<CopyrightPage />), session],
    ['accounts', '/admin/platform/accounts', () => inAdmin(<AccountsPage />), session],
    ['reports', '/admin/platform/reports', () => inAdmin(<ReportsPage />), session],
    ['settings', '/admin/platform/settings', () => inAdmin(<OperatorSettings />), session],
  ])('%s', async (_name, pathname, page, as) => {
    Object.assign(mockRouter, {
      pathname,
      asPath: pathname,
      query: pathname === '/search' ? { q: 'show' } : {},
    });
    await show(page(), as);
    expect(screen.getAllByRole('heading', { level: 1 })).toHaveLength(1);
    expect(await problems()).toEqual([]);
  });
});

test('a form that is not filled in says so at each field', async () => {
  Object.assign(mockRouter, { pathname: '/signin', asPath: '/signin' });
  await show(whole(SignInPage as Page), GUEST);
  fireEvent.click(within(screen.getByRole('main')).getByRole('button', { name: 'Sign in' }));
  const main = within(screen.getByRole('main'));
  const fields = [...main.getAllByRole('textbox'), main.getByLabelText('Password')];
  expect(fields).toHaveLength(2);
  fields.forEach(field => {
    expect(field).toBeInvalid();
    expect(field).toHaveAccessibleDescription(/\w/);
  });
  // The first one has the focus, so that it is read out.
  expect(fields[0]).toHaveFocus();
  expect(await problems()).toEqual([]);
});

test('a dialog has a name, nothing to complain about, and gives the focus back', async () => {
  await show(inAdmin(<AccountsPage />));
  const opener = await screen.findByRole('button', { name: 'Suspend: mara_paints' });
  opener.focus();
  fireEvent.click(opener);
  const dialog = await screen.findByRole('dialog', { name: /mara_paints/ });
  fireEvent.click(within(dialog).getByRole('button', { name: 'Suspend' }));
  const reason = within(dialog).getByRole('textbox');
  expect(reason).toBeInvalid();
  expect(reason).toHaveAccessibleDescription('Write down a reason.');
  expect(await problems()).toEqual([]);
  fireEvent.click(within(dialog).getByRole('button', { name: 'Cancel' }));
  await waitFor(() => expect(opener).toHaveFocus());
});

test('a setting of the operator is explained to screen readers', async () => {
  await show(inAdmin(<OperatorSettings />));
  expect(screen.getByRole('switch', { name: 'Let people sign up' })).toHaveAccessibleDescription(
    /\w/,
  );
  expect(screen.getByLabelText('Channels live at once')).toHaveAccessibleDescription(/\w/);
});

test('each step with a copyright notice is read out, and the focus comes back', async () => {
  await show(inAdmin(<CopyrightPage />));
  const opener = await screen.findByRole('button', { name: 'Read the notice CN-7KQ4-M2XD' });
  opener.focus();
  fireEvent.click(opener);
  await screen.findByRole('group', { name: 'The whole notice' });
  expect(await problems()).toEqual([]);
  const dialog = within(screen.getByRole('dialog'));
  const press = (name: string) => {
    const button = dialog.getByRole('button', { name });
    button.focus();
    fireEvent.click(button);
  };
  press('Forward');
  expect(dialog.getByText('Forward to the owner')).toHaveFocus();
  expect(await problems()).toEqual([]);
  press('Back');
  expect(dialog.getByText('Notice CN-7KQ4-M2XD')).toHaveFocus();
  press("Can't forward");
  expect(dialog.getByRole('textbox')).toHaveFocus();
  expect(await problems()).toEqual([]);
  fireEvent.click(dialog.getByRole('button', { name: 'Close' }));
  await waitFor(() => expect(opener).toHaveFocus());
});

test('entering a copyright notice stops at the first field that is missing', async () => {
  await show(inAdmin(<CopyrightPage />));
  fireEvent.click(await screen.findByRole('button', { name: 'Enter a notice' }));
  const dialog = within(await screen.findByRole('dialog'));
  fireEvent.change(dialog.getAllByRole('textbox')[0], { target: { value: 'Rita' } });
  fireEvent.click(dialog.getByRole('button', { name: 'Save' }));
  const field = document.activeElement as HTMLElement;
  expect(field.id).toBe('enter-channel');
  expect(field).toBeInvalid();
  expect(field).toHaveAccessibleDescription('Fill this in.');
  expect(await problems()).toEqual([]);
});

test('the menu of a message leads to a report, which asks for a reason', async () => {
  const message = {
    id: 'm1',
    body: 'rude words',
    timestamp: new Date(),
    user: { id: 'u1', displayName: 'bea', displayColor: 1 },
  } as unknown as ChatMessage;
  const Chat = () => {
    const [reported, setReported] = useState<ChatMessage>();
    return (
      <ModerationContext.Provider
        value={{ handle: 'carl', role: undefined, userId: 'u2', onReport: setReported }}
      >
        <h1>carl</h1>
        <ChannelMessageMenu message={message} />
        <ReportDialog
          handle="carl"
          name="bea"
          message={reported}
          open={!!reported}
          onClose={() => setReported(undefined)}
        />
      </ModerationContext.Provider>
    );
  };
  await show(inAdmin(<Chat />));
  fireEvent.click(screen.getByRole('button', { name: 'More about the message from bea' }));
  const item = await screen.findByRole('menuitem', { name: 'Report message' });
  // An open menu is at the end of the page, outside of its landmarks.
  expect(await problems(['region'])).toEqual([]);
  fireEvent.click(item);
  const dialog = within(await screen.findByRole('dialog', { name: /bea/ }));
  fireEvent.click(dialog.getByRole('button', { name: 'Send report' }));
  const reasons = dialog.getByRole('radiogroup');
  expect(reasons).toHaveAccessibleName();
  expect(reasons).toHaveAccessibleDescription('Fill this in.');
  expect(dialog.getAllByRole('radio')[0]).toHaveFocus();
  expect(await problems()).toEqual([]);
});
