import { Meta, StoryObj } from '@storybook/nextjs';
import { createStore, Provider } from 'jotai';
import { PlatformSession } from '../../../interfaces/platform';
import { ToastStackProvider } from '../../arc/toast-stack/toast-stack';
import { sessionAtom } from '../session';
import { AccountMenu } from './AccountMenu';

const storeWith = (level: Partial<PlatformSession['level']>) => {
  const store = createStore();
  store.set(sessionAtom, {
    isLive: false,
    account: {
      id: 'a1',
      username: 'nightowl_dj',
      email: 'nightowl@example.com',
      emailVerified: true,
      bio: '',
      links: [],
      language: 'en',
      theme: 'dark',
      createdAt: '2026-01-01T00:00:00Z',
    },
    level: {
      level: 7,
      xp: 2360,
      levelStartXp: 2100,
      nextLevelXp: 2800,
      streakDays: 4,
      canClaim: true,
      nextReward: 100,
      ...level,
    },
  });
  return store;
};

const meta = {
  title: 'DJL Stream/Platform/Account menu',
  component: AccountMenu,
  decorators: [
    (Story, { parameters }) => (
      <Provider store={storeWith(parameters.level)}>
        <ToastStackProvider>
          <div style={{ display: 'flex', justifyContent: 'flex-end', minHeight: 680 }}>
            <Story />
          </div>
        </ToastStackProvider>
      </Provider>
    ),
  ],
} satisfies Meta<typeof AccountMenu>;

export default meta;
type Story = StoryObj<typeof meta>;

export const WithReward: Story = {};

export const Claimed: Story = { parameters: { level: { canClaim: false, streakDays: 1 } } };

export const HighestLevel: Story = {
  parameters: {
    level: { level: 100, xp: 512000, levelStartXp: 495000, nextLevelXp: 495000, canClaim: false },
  },
};
