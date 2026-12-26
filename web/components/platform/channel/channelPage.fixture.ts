import { ChannelPage } from '../../../interfaces/platform';

const music = { slug: 'music', name: 'Music', channels: 3, viewers: 420 };
const HOUR = 3_600_000;
const ago = (hours: number) => new Date(Date.now() - hours * HOUR).toISOString();

export const examplePage: ChannelPage = {
  channel: {
    id: 'c1',
    handle: 'nightowl',
    name: 'nightowl',
    title: 'Four hours of deep house from the rooftop, requests open',
    category: music,
    language: 'en',
    tags: ['chill', 'requests'],
    mature: false,
    isLive: true,
    viewers: 1284,
    startedAt: ago(1.4),
    followerCount: 24_000,
  },
  bio: 'Selector from Lisbon. House, disco and whatever the crate says.',
  links: [{ platform: 'example.com', url: 'https://example.com/nightowl' }],
  createdAt: '2026-01-11T12:00:00Z',
  level: 37,
  reconnecting: false,
  viewer: { isFollowing: false, isOwner: false, isModerator: false, isBanned: false },
  chat: {
    protection: 'medium',
    slowModeSeconds: 0,
    followersOnlyMinutes: -1,
    minAccountAgeMinutes: 0,
    minLevel: 0,
    allowLinks: true,
    rules: 'Be kind.',
  },
  broadcasts: [50, 98, 170].map((hours, index) => ({
    id: `b${index}`,
    title: index === 1 ? '' : 'All vinyl, no laptop',
    category: music,
    startedAt: ago(hours),
    endedAt: ago(hours - 3),
    peakViewers: 300,
    averageViewers: index === 2 ? 1 : 180,
  })),
};
