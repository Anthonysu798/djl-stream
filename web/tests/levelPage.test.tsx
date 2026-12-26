import '@testing-library/jest-dom';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { createStore, Provider } from 'jotai';
import { ToastStackProvider } from '../components/arc/toast-stack/toast-stack';
import { Avatar } from '../components/platform/Avatar/Avatar';
import { LevelBadge } from '../components/platform/LevelBadge/LevelBadge';
import { platformInfoAtom, sessionAtom } from '../components/platform/session';
import { LevelDetails, LevelSummary, PlatformSession } from '../interfaces/platform';
import LevelPage from '../pages/level';
import { showLanguage } from '../utils/i18n';

const mockRouter = { isReady: true, asPath: '/level/', query: {}, replace: jest.fn() };
jest.mock('next/router', () => ({ useRouter: () => mockRouter }));

const before: LevelSummary = {
  level: 7,
  xp: 2360,
  levelStartXp: 2100,
  nextLevelXp: 2800,
  streakDays: 4,
  canClaim: true,
  nextReward: 100,
};
const details = (summary: Partial<LevelSummary>, daily = 0): LevelDetails => ({
  summary: { ...before, ...summary },
  longestStreak: 9,
  today: [{ source: 'daily', xp: daily, limit: 100 }],
  claimedDays: [],
});
const after = details({ xp: 2460, streakDays: 5, canClaim: false, nextReward: 110 }, 100);

const session: PlatformSession = {
  isLive: false,
  level: before,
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

afterEach(cleanup);

test('the keyboard stays at the reward after claiming it', async () => {
  global.fetch = jest.fn(async (_url: string, { method }: RequestInit) => ({
    ok: true,
    status: 200,
    json: async () => (method === 'POST' ? after : details({})),
  })) as unknown as typeof fetch;
  const store = createStore();
  store.set(sessionAtom, session);
  store.set(platformInfoAtom, null);
  render(
    <Provider store={store}>
      <ToastStackProvider>
        <LevelPage />
      </ToastStackProvider>
    </Provider>,
  );

  const claim = await screen.findByRole('button', { name: 'Claim 100 XP' });
  claim.focus();
  fireEvent.click(claim);
  const note = await screen.findByText('Claimed. Tomorrow: 110 XP');
  await waitFor(() => expect(note).toHaveFocus());
  expect(screen.getByText('5 days in a row')).toBeInTheDocument();
});

test('a picture that is gone gives way to the letter', () => {
  const { container, rerender } = render(<Avatar name="anna" src="/media/avatars/old.png" />);
  fireEvent.error(container.querySelector('img'));
  expect(container).toHaveTextContent('A');
  rerender(<Avatar name="anna" src="/media/avatars/new.png" />);
  expect(container.querySelector('img')).toHaveAttribute('src', '/media/avatars/new.png');
});

test('a badge has the digits of the language', async () => {
  await showLanguage('fa');
  render(<LevelBadge level={42} />);
  expect(screen.getAllByText(/۴۲/)).toHaveLength(2);
  cleanup();
  await showLanguage('en');
});
