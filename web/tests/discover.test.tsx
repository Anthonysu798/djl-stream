import { act, fireEvent, render, screen, within } from '@testing-library/react';
import { Provider } from 'jotai';
import { useHydrateAtoms } from 'jotai/utils';
import { ReactElement } from 'react';
import { ToastStackProvider } from '../components/arc/toast-stack/toast-stack';
import { BrowsePage } from '../components/platform/discover/BrowsePage/BrowsePage';
import {
  languageOptions,
  searchable,
} from '../components/platform/discover/BrowsePage/languageOptions';
import { CategoryPage } from '../components/platform/discover/CategoryPage/CategoryPage';
import { keepOrder, pickFeatured } from '../components/platform/discover/Featured/keepOrder';
import { FollowingPage } from '../components/platform/discover/FollowingPage/FollowingPage';
import { HomePage } from '../components/platform/discover/HomePage/HomePage';
import { SearchPage } from '../components/platform/discover/SearchPage/SearchPage';
import { StreamCard } from '../components/platform/discover/StreamCard/StreamCard';
import { addPage } from '../components/platform/discover/useChannelPages';
import { platformInfoAtom, sessionAtom } from '../components/platform/session';
import { BottomBar } from '../components/platform/Shell/BottomBar';
import { TopBar } from '../components/platform/Shell/TopBar';
import { ChannelCard, PlatformSession } from '../interfaces/platform';

const mockRouter = {
  pathname: '/',
  asPath: '/',
  query: {} as Record<string, string>,
  isReady: true,
  push: jest.fn(),
};
jest.mock('next/router', () => ({ useRouter: () => mockRouter }));
jest.mock('next/dynamic', () => () => () => null);

const channel = (handle: string, more: Partial<ChannelCard> = {}): ChannelCard => ({
  id: handle,
  handle,
  name: handle,
  title: `The show of ${handle}`,
  category: { slug: 'music', name: 'Music', channels: 1, viewers: 5 },
  language: 'en',
  tags: [],
  mature: false,
  isLive: true,
  viewers: 1200,
  startedAt: new Date(Date.now() - 90 * 60_000).toISOString(),
  thumbnailUrl: `/media/${handle}.jpg`,
  followerCount: 10,
  ...more,
});
const off = (handle: string) =>
  channel(handle, {
    isLive: false,
    viewers: 0,
    thumbnailUrl: undefined,
    lastLiveAt: new Date(Date.now() - 2 * 86_400_000).toISOString(),
  });

const list = (channels: ChannelCard[], total = channels.length) => ({ channels, total });

// Answers by the start of the address. A number is a status to fail with.
let answers: Record<string, unknown>;
const asked: string[] = [];
const answer = (address: string) => {
  asked.push(address);
  const key = Object.keys(answers).find(start => address.startsWith(start));
  const found = key === undefined ? 404 : answers[key];
  const body =
    typeof found === 'function' ? found(new URL(address, 'http://x').searchParams) : found;
  const status = typeof body === 'number' ? body : 200;
  return Promise.resolve({
    ok: status < 400,
    status,
    statusText: '',
    json: async () => (status < 400 ? body : { code: 'internal', message: '' }),
  });
};

beforeEach(() => {
  answers = {};
  signupsOpen = true;
  asked.length = 0;
  Object.assign(mockRouter, { pathname: '/', asPath: '/', query: {}, isReady: true });
  mockRouter.push.mockReset();
  window.localStorage.clear();
  global.fetch = jest.fn(answer) as unknown as typeof fetch;
});

const anna = {
  account: { id: '1', username: 'anna' },
  isLive: false,
} as unknown as PlatformSession;

let signupsOpen = true;

const Known = ({ session, children }: { session: PlatformSession; children: ReactElement }) => {
  useHydrateAtoms([
    [sessionAtom, session],
    [platformInfoAtom, { name: 'x', signupsOpen, emailEnabled: false, streaming: 0, watching: 0 }],
  ] as never);
  return children;
};

const show = async (page: ReactElement, session: PlatformSession = { isLive: false }) => {
  const shown = render(
    <Provider>
      <ToastStackProvider>
        <Known session={session}>{page}</Known>
      </ToastStackProvider>
    </Provider>,
  );
  await act(async () => {});
  return shown;
};

describe('the order of channels', () => {
  const [a, b, c] = ['a', 'b', 'c'].map(name => channel(name));

  test('stays when others are watched more, and new ones come last', () => {
    expect(keepOrder(['a', 'b'], [c, b, a])).toEqual([a, b, c]);
  });

  test('loses the ones that stopped', () => {
    expect(keepOrder(['a', 'b'], [b])).toEqual([b]);
  });

  test('puts mature channels at the top only when there is nobody else', () => {
    const adult = channel('d', { mature: true });
    expect(pickFeatured([adult, a])).toEqual([a]);
    expect(pickFeatured([adult])).toEqual([adult]);
  });

  test('keeps who is at the top until the stream ends', () => {
    const [d, e, f] = ['d', 'e', 'f'].map(name => channel(name));
    const first = pickFeatured([a, b, c, d, e, f]);
    expect(first).toEqual([a, b, c, d, e]);
    const shown = first.map(({ handle }) => handle);
    expect(pickFeatured([f, a, b, c, d, e], shown)).toEqual(first);
    expect(pickFeatured([f, a, b, d, e], shown)).toEqual([a, b, d, e, f]);
  });

  test('shows a channel once when it moved to the next page', () => {
    expect(addPage([a, b], [b, c])).toEqual([a, b, c]);
  });
});

describe('a stream card', () => {
  test('is one link that says all that is on it', async () => {
    await show(<StreamCard channel={channel('mara', { tags: ['1', '2', '3', '4'] })} />);
    const link = screen.getByRole('link');
    expect(link).toHaveAccessibleName('The show of mara, mara, Music, Live, 1,200 viewers');
    expect(within(link).getByText('1.2K viewers')).toBeInTheDocument();
    expect(within(link).getByText('1 hr 30 min')).toBeInTheDocument();
    expect(within(link).queryByText('4')).not.toBeInTheDocument();
  });

  test('covers mature content', async () => {
    await show(<StreamCard channel={channel('mara', { mature: true })} />);
    expect(screen.getByText('Mature content')).toBeInTheDocument();
    expect(screen.getByRole('link')).toHaveAccessibleName(/Mature content/);
  });

  test('says when the channel was last live', async () => {
    await show(<StreamCard channel={off('mara')} />);
    expect(screen.getByText('Last live 2 days ago')).toBeInTheDocument();
    expect(screen.getByRole('link')).toHaveAccessibleName(/Last live 2 days ago$/);
  });
});

describe('the home page', () => {
  test('invites guests when nobody is live, and shows who was', async () => {
    answers = {
      '/api/channels?state=live': list([]),
      '/api/channels?state=all': list([off('mara')]),
      '/api/categories': [],
    };
    await show(<HomePage />);
    expect(screen.getByRole('heading', { name: 'Nobody is live right now' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Sign up' })).toHaveAttribute('href', '/signup');
    expect(await screen.findByText('Recently live')).toBeInTheDocument();
    // They need an account first.
    expect(screen.getByText(/Create a free account/)).toBeInTheDocument();
    expect(screen.queryByText(/Go live/)).not.toBeInTheDocument();
  });

  describe('while nobody is live', () => {
    const quiet = (recent: ChannelCard[]) => {
      answers = {
        '/api/channels?state=live': list([]),
        '/api/channels?state=all': list(recent),
        '/api/categories': [],
      };
    };

    test('only points at a list that is there', async () => {
      quiet([]);
      const { unmount } = await show(<HomePage />, anna);
      expect(screen.getByRole('link', { name: 'Go live' })).toHaveAttribute('href', '/dashboard');
      expect(screen.queryByText(/were live lately/)).not.toBeInTheDocument();
      unmount();
      quiet([off('mara')]);
      await show(<HomePage />, anna);
      expect(screen.getByText(/were live lately/)).toBeInTheDocument();
    });

    test('does not promise guests what they can not do', async () => {
      signupsOpen = false;
      quiet([off('mara')]);
      await show(<HomePage />);
      expect(screen.getByRole('link', { name: 'Sign in' })).toHaveAttribute('href', '/signin');
      expect(screen.queryByText(/Go live/)).not.toBeInTheDocument();
      expect(screen.queryByText(/Create a free account/)).not.toBeInTheDocument();
    });
  });

  test('does not list the channel at the top a second time', async () => {
    answers = {
      '/api/channels?state=live': list([channel('mara'), channel('leo')]),
      '/api/channels?state=all': list([]),
      '/api/categories': [],
    };
    await show(<HomePage />);
    const below = screen.getByRole('region', { name: 'Live now' });
    expect(within(below).getByRole('link', { name: /The show of leo/ })).toBeInTheDocument();
    expect(within(below).queryByText('The show of mara')).not.toBeInTheDocument();
  });

  test('steps through the channels at the top', async () => {
    answers = {
      '/api/channels?state=live': list([channel('mara'), channel('leo')]),
      '/api/channels?state=all': list([]),
      '/api/categories': [],
    };
    await show(<HomePage />);
    const stage = screen.getByRole('region', { name: 'Featured live channels' });
    expect(within(stage).getByRole('heading', { level: 2 })).toHaveTextContent('mara');
    fireEvent.click(within(stage).getByRole('button', { name: 'Next channel' }));
    expect(within(stage).getByRole('heading', { level: 2 })).toHaveTextContent('leo');
    fireEvent.click(within(stage).getByRole('button', { name: 'Next channel' }));
    expect(within(stage).getByRole('heading', { level: 2 })).toHaveTextContent('mara');
    fireEvent.click(within(stage).getByRole('button', { name: 'leo' }));
    expect(within(stage).getByRole('button', { name: 'leo' })).toHaveAttribute(
      'aria-current',
      'true',
    );
  });

  test('does not repeat what somebody has read', async () => {
    answers = {
      '/api/channels?state=live': list([channel('mara')]),
      '/api/channels?state=all': list([]),
      '/api/categories': [],
    };
    const { unmount } = await show(<HomePage />);
    fireEvent.click(screen.getByRole('button', { name: 'Hide this message' }));
    expect(screen.queryByText(/With a free account/)).not.toBeInTheDocument();
    unmount();
    await show(<HomePage />);
    expect(screen.queryByText(/With a free account/)).not.toBeInTheDocument();
  });

  test('can be loaded again after an error', async () => {
    answers = { '/api/channels': 500, '/api/categories': [] };
    await show(<HomePage />);
    expect(screen.getByRole('alert')).toHaveTextContent('This could not be loaded');
    answers['/api/channels'] = list([channel('mara')]);
    fireEvent.click(screen.getByRole('button', { name: 'Try again' }));
    expect(await screen.findByRole('link', { name: 'Open channel' })).toHaveAttribute(
      'href',
      '/mara',
    );
  });
});

describe('browsing', () => {
  const all = Array.from({ length: 30 }, (_, index) => channel(`person_${index}`));
  const page = (query: URLSearchParams) => {
    const offset = Number(query.get('offset') ?? 0);
    return list(all.slice(offset, offset + 24), 30);
  };

  test('loads 24 channels at a time', async () => {
    mockRouter.query = { tab: 'live' };
    answers = { '/api/channels': page };
    await show(<BrowsePage />);
    expect(screen.getByRole('status')).toHaveTextContent('30 live channels');
    expect(screen.getAllByText(/The show of/)).toHaveLength(24);
    fireEvent.click(screen.getByText('Load more'));
    await act(async () => {});
    expect(screen.getAllByText(/The show of/)).toHaveLength(30);
    expect(screen.queryByText('Load more')).not.toBeInTheDocument();
    expect(screen.getByRole('link', { name: /The show of person_24,/ })).toHaveFocus();
  });

  test('asks again when somebody returns to an old list, for as much as there was', async () => {
    mockRouter.query = { tab: 'live' };
    answers = {
      '/api/channels': (query: URLSearchParams) => {
        const offset = Number(query.get('offset') ?? 0);
        return list(all.slice(offset, offset + Number(query.get('limit'))), 30);
      },
    };
    await show(<BrowsePage />);
    fireEvent.click(screen.getByText('Load more'));
    await act(async () => {});
    fireEvent(document, new Event('visibilitychange'));
    expect(asked).toHaveLength(2);

    const later = Date.now() + 10 * 60_000;
    const clock = jest.spyOn(Date, 'now').mockReturnValue(later);
    fireEvent(document, new Event('visibilitychange'));
    await act(async () => {});
    clock.mockRestore();
    expect(asked).toHaveLength(3);
    expect(asked[2]).toContain('limit=30');
    expect(screen.getAllByText(/The show of/)).toHaveLength(30);
  });

  test('finds a language by any of its names, and without accents', () => {
    const found = (words: string, lang: string) =>
      languageOptions(lang)
        .filter(({ search }) => search.includes(searchable(words)))
        .map(({ value }) => value);
    expect(found('Espanol', 'en')).toContain('es');
    expect(found('spanish', 'de')).toContain('es');
    expect(found('Japanisch', 'de')).toEqual(['ja']);
  });

  test('asks for what the address says and can clear it', async () => {
    mockRouter.query = { tab: 'live', language: 'ja', sort: 'recent' };
    answers = { '/api/channels': list([]) };
    await show(<BrowsePage />);
    expect(asked[0]).toContain('language=ja');
    expect(asked[0]).toContain('sort=recent');
    expect(screen.getByText('No live channel in this language')).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: 'Clear filters' }));
    expect(mockRouter.push.mock.calls[0][0]).toEqual({
      pathname: '/browse',
      query: { tab: 'live' },
    });
  });

  test('puts the tab in the address', async () => {
    answers = { '/api/categories': [] };
    await show(<BrowsePage />);
    fireEvent.click(screen.getByRole('button', { name: 'Live channels' }));
    expect(mockRouter.push.mock.calls[0][0].query).toEqual({ tab: 'live' });
  });
});

describe('a category', () => {
  const categories = [
    { slug: 'music', name: 'Music', channels: 1, viewers: 1200 },
    { slug: 'chess', name: 'Schach', channels: 0, viewers: 0 },
  ];

  test('shows its live channels', async () => {
    Object.assign(mockRouter, { pathname: '/category', asPath: '/category/music/' });
    answers = { '/api/categories': categories, '/api/channels': list([channel('mara')]) };
    await show(<CategoryPage />);
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('Music');
    expect(screen.getByText('1 live channel')).toBeInTheDocument();
    expect(await screen.findByRole('link', { name: /The show of mara/ })).toBeInTheDocument();
    expect(asked.some(address => address.includes('category=music'))).toBe(true);
  });

  test('counts what the list shows, not what the category said before', async () => {
    Object.assign(mockRouter, { pathname: '/category', asPath: '/category/chess/' });
    answers = { '/api/categories': categories, '/api/channels': list([channel('mara')]) };
    await show(<CategoryPage />);
    expect(await screen.findByText('1 live channel')).toBeInTheDocument();
    expect(screen.getByText('1,200 viewers')).toBeInTheDocument();
  });

  test('tells guests that they need an account to go live', async () => {
    Object.assign(mockRouter, { pathname: '/category', asPath: '/category/chess/' });
    answers = { '/api/categories': categories, '/api/channels': list([]) };
    const { unmount } = await show(<CategoryPage />);
    expect(await screen.findByRole('link', { name: 'Sign up' })).toHaveAttribute('href', '/signup');
    expect(screen.queryByText(/Go live/)).not.toBeInTheDocument();
    unmount();
    await show(<CategoryPage />, anna);
    expect(await screen.findByRole('link', { name: 'Go live' })).toBeInTheDocument();
  });

  test('keeps the name an operator gave it', async () => {
    Object.assign(mockRouter, { pathname: '/category', asPath: '/category/chess/' });
    answers = { '/api/categories': categories, '/api/channels': list([]) };
    await show(<CategoryPage />);
    expect(await screen.findByText('Nobody is live in Schach')).toBeInTheDocument();
  });

  test('says so when there is none', async () => {
    Object.assign(mockRouter, { pathname: '/category', asPath: '/category/nothing/' });
    answers = { '/api/categories': categories };
    await show(<CategoryPage />);
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent(
      'This category does not exist',
    );
    expect(asked.some(address => address.startsWith('/api/channels'))).toBe(false);
  });
});

describe('searching', () => {
  test('waits for two characters', async () => {
    mockRouter.query = { q: ' a ' };
    await show(<SearchPage />);
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('at least 2 characters');
    expect(asked).toHaveLength(0);
  });

  test('shows live channels first, then categories, then the others', async () => {
    mockRouter.query = { q: 'mu' };
    answers = {
      '/api/search': {
        channels: [off('mute'), channel('muse')],
        categories: [{ slug: 'music', name: 'Music', channels: 1, viewers: 2 }],
      },
    };
    await show(<SearchPage />);
    expect(screen.getAllByRole('heading', { level: 2 }).map(node => node.textContent)).toEqual([
      'Live now',
      'Categories',
      'Offline',
    ]);
  });

  test('finds a category by the name that the visitor sees', async () => {
    answers = {
      '/api/search': { channels: [], categories: [] },
      '/api/categories': [
        { slug: 'music', name: 'Music', channels: 1, viewers: 2 },
        { slug: 'chess', name: 'Schach', channels: 0, viewers: 0 },
      ],
    };
    mockRouter.query = { q: 'SCHÁ' };
    await show(<SearchPage />);
    expect(screen.getByRole('link', { name: /Schach/ })).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: /Music/ })).not.toBeInTheDocument();
  });

  test('says when nothing was found', async () => {
    mockRouter.query = { q: '<b>zz' };
    answers = { '/api/search': { channels: [], categories: [] } };
    await show(<SearchPage />);
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('Nothing found for <b>zz');
  });

  test('starts in the bar at the top, with "/" as a shortcut', async () => {
    await show(<TopBar />);
    fireEvent.keyDown(window, { key: '/' });
    const field = screen.getByRole('searchbox');
    expect(field).toHaveFocus();
    fireEvent.change(field, { target: { value: '  late piano ' } });
    fireEvent.submit(field);
    expect(mockRouter.push).toHaveBeenCalledWith({
      pathname: '/search',
      query: { q: 'late piano' },
    });
  });
});

test('the bar of phones leads somebody who is live to the dashboard', async () => {
  const { unmount } = await show(<BottomBar />, anna);
  expect(screen.getByRole('link', { name: 'Go live' })).toHaveAttribute('href', '/dashboard');
  unmount();
  await show(<BottomBar />, { ...anna, isLive: true });
  expect(screen.getByRole('link', { name: 'Stream' })).toHaveAttribute('href', '/dashboard');
  expect(screen.queryByRole('link', { name: 'Go live' })).not.toBeInTheDocument();
});

describe('following', () => {
  test('asks guests to sign in and comes back here', async () => {
    answers = { '/api/channels': list([channel('mara')]) };
    await show(<FollowingPage />);
    expect(screen.getByRole('link', { name: 'Sign in' })).toHaveAttribute(
      'href',
      '/signin?next=/following',
    );
    expect(asked.some(address => address.startsWith('/api/account'))).toBe(false);
    expect(screen.getByRole('link', { name: /The show of mara/ })).toBeInTheDocument();
  });

  test('suggests live channels to somebody who follows nobody', async () => {
    answers = { '/api/account/following': list([]), '/api/channels': list([channel('mara')]) };
    await show(<FollowingPage />, anna);
    expect(await screen.findByText('You do not follow a channel yet')).toBeInTheDocument();
    expect(await screen.findByRole('link', { name: /The show of mara/ })).toBeInTheDocument();
  });

  test('lists who is live, and when the others were', async () => {
    answers = { '/api/account/following': list([channel('mara'), off('leo')]) };
    await show(<FollowingPage />, anna);
    expect(await screen.findByRole('link', { name: /The show of mara/ })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: /leo.*Last live 2 days ago/ })).toBeInTheDocument();
  });
});
