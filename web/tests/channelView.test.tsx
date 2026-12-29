import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { ToastStackProvider } from '../components/arc/toast-stack/toast-stack';
import { ChannelView } from '../components/platform/channel/ChannelView';
import { Session } from '../components/platform/session';
import { StreamPlayerProps } from '../components/video/StreamPlayer/StreamPlayer';
import { ChannelPage } from '../interfaces/platform';
import { platformApi, PlatformApiError } from '../services/platform-api';

const mockSession = { known: true } as Session;
jest.mock('../components/platform/session', () => ({
  useSession: () => mockSession,
  usePlatformInfo: () => ({ name: 'DJL Stream' }),
}));
jest.mock('next/router', () => ({
  useRouter: () => ({ pathname: '/channel', asPath: '/nightowl/', query: {}, isReady: true }),
}));
jest.mock('../services/platform-api', () => ({
  ...jest.requireActual('../services/platform-api'),
  platformApi: {
    getChannel: jest.fn(),
    getChannels: jest.fn(async () => ({ total: 0, channels: [] })),
    followChannel: jest.fn(),
    unfollowChannel: jest.fn(),
    watchChannel: jest.fn(async () => ({ viewers: 12 })),
    reportChannel: jest.fn(async () => undefined),
  },
}));
// It comes as an ES module, which jest does not load.
jest.mock('react-hotkeys-hook', () => ({ useHotkeys: jest.fn() }));
jest.mock('../components/platform/channel/ChannelChat', () => ({ ChannelChat: () => null }));
let mockPlayer: StreamPlayerProps;
jest.mock('../components/video/StreamPlayer/StreamPlayer', () => ({
  StreamPlayer: (props: StreamPlayerProps) => {
    mockPlayer = props;
    return <div data-testid="player">{props.source}</div>;
  },
}));

const page = (more: Partial<ChannelPage['channel']> = {}, viewer = {}): ChannelPage => ({
  channel: {
    id: 'c1',
    handle: 'nightowl',
    name: 'nightowl',
    title: 'Deep house all night',
    language: 'en',
    tags: [],
    mature: false,
    isLive: true,
    viewers: 7,
    startedAt: new Date(Date.now() - 60_000).toISOString(),
    followerCount: 10,
    ...more,
  },
  bio: 'Hello.',
  links: [
    { platform: 'example.com', url: 'https://example.com/me' },
    { platform: 'bad', url: 'javascript:alert(1)' },
  ],
  createdAt: '2026-01-11T00:00:00Z',
  level: 4,
  reconnecting: false,
  playbackUrl: more.isLive === false ? undefined : '/hls/channels/c1/stream.m3u8',
  viewer: { isFollowing: false, isOwner: false, isModerator: false, isBanned: false, ...viewer },
  chat: {
    protection: 'medium',
    slowModeSeconds: 0,
    followersOnlyMinutes: -1,
    minAccountAgeMinutes: 0,
    minLevel: 0,
    allowLinks: true,
    rules: '',
  },
  broadcasts: [],
});

const answers = (...pages: (ChannelPage | Error)[]) => {
  const getChannel = platformApi.getChannel as jest.Mock;
  getChannel.mockReset();
  pages.forEach((answer, index) => {
    const isLast = index === pages.length - 1;
    const give = async () => {
      if (answer instanceof Error) throw answer;
      return answer;
    };
    if (isLast) getChannel.mockImplementation(give);
    else getChannel.mockImplementationOnce(give);
  });
};

const show = async () => {
  render(
    <ToastStackProvider>
      <ChannelView handle="nightowl" />
    </ToastStackProvider>,
  );
  await act(async () => {});
};

beforeEach(() => {
  localStorage.clear();
  jest.clearAllMocks();
  Object.assign(mockSession, { account: { id: 'a1', username: 'anna' } });
});

test('says that there is no such channel', async () => {
  answers(new PlatformApiError(404, 'not_found', 'gone'));
  await show();
  expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent(
    'There is no channel called nightowl',
  );
});

test('a problem on the way can be tried again', async () => {
  answers(new PlatformApiError(0, 'offline', 'no connection'), page());
  await show();
  await act(async () => fireEvent.click(screen.getByRole('button', { name: 'Try again' })));
  expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('nightowl');
});

test('counts the visitor, and shows how many there are', async () => {
  answers(page());
  await show();
  expect(platformApi.watchChannel).toHaveBeenCalledWith('nightowl');
  await waitFor(() => expect(screen.getByText('12 viewers')).toBeInTheDocument());
});

test('following changes the button and the number at once, and tells the rail', async () => {
  answers(page());
  (platformApi.followChannel as jest.Mock).mockResolvedValue(
    page({}, { isFollowing: true }).viewer,
  );
  const told = jest.fn();
  window.addEventListener('djl-follows-changed', told);
  await show();
  await act(async () => fireEvent.click(screen.getByRole('button', { name: 'Follow' })));
  expect(screen.getByRole('button', { name: 'Following' })).toHaveAttribute('aria-pressed', 'true');
  expect(screen.getByText('11')).toBeInTheDocument();
  expect(told).toHaveBeenCalled();
  window.removeEventListener('djl-follows-changed', told);
});

test('a guest follows by signing in, and comes back here', async () => {
  Object.assign(mockSession, { account: undefined });
  answers(page());
  await show();
  expect(screen.getByRole('link', { name: 'Follow' })).toHaveAttribute(
    'href',
    '/signin?next=%2Fnightowl',
  );
});

test('the owner gets the dashboard, and nothing to follow or report', async () => {
  answers(page({}, { isOwner: true }));
  await show();
  expect(screen.getByRole('link', { name: 'Creator dashboard' })).toBeInTheDocument();
  expect(screen.queryByRole('button', { name: 'Follow' })).toBeNull();
  fireEvent.click(screen.getByRole('button', { name: 'More actions' }));
  expect(await screen.findAllByRole('menuitem')).toHaveLength(1);
  expect(screen.queryByRole('menuitem', { name: 'Report channel' })).toBeNull();
});

test('the chat has its place before it is there', async () => {
  Object.assign(mockSession, { known: false });
  localStorage.setItem('djl-chat-width', '420');
  answers(page());
  await show();
  const chat = screen.getByRole('complementary', { name: 'Chat' });
  expect(chat.firstElementChild).toHaveStyle({ width: '420px' });
  Object.assign(mockSession, { known: true });
});

test('asks once on a device before it shows a stream for adults', async () => {
  answers(page({ mature: true }));
  await show();
  expect(screen.queryByTestId('player')).toBeNull();
  await act(async () => fireEvent.click(screen.getByRole('button', { name: 'I am 18 or older' })));
  expect(await screen.findByTestId('player')).toHaveTextContent('/hls/channels/c1/stream.m3u8');
  expect(localStorage.getItem('djl-adult')).toBe('1');
});

test('goes live without a reload', async () => {
  jest.useFakeTimers();
  answers(page({ isLive: false, startedAt: undefined }), page());
  await show();
  expect(screen.getByText('nightowl is offline')).toBeInTheDocument();
  expect(platformApi.watchChannel).not.toHaveBeenCalled();
  await act(async () => jest.advanceTimersByTimeAsync(30_000));
  jest.useRealTimers();
  expect(await screen.findByTestId('player')).toBeInTheDocument();
});

describe('with a slow server', () => {
  const pending: ((answer: ChannelPage) => void)[] = [];
  beforeEach(() => {
    pending.length = 0;
    jest.useFakeTimers();
    (platformApi.getChannel as jest.Mock).mockReset().mockImplementation(
      () =>
        new Promise(resolve => {
          pending.push(resolve);
        }),
    );
  });
  afterEach(() => jest.useRealTimers());

  test('waits for the answer instead of asking again and again', async () => {
    await show();
    await act(async () => jest.advanceTimersByTimeAsync(95_000));
    expect(pending).toHaveLength(1);
    await act(async () => pending[0](page()));
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('nightowl');

    await act(async () => jest.advanceTimersByTimeAsync(30_000));
    expect(pending).toHaveLength(2);
  });

  test('an answer from before a follow does not take it back', async () => {
    await show();
    await act(async () => pending[0](page()));
    await act(async () => jest.advanceTimersByTimeAsync(30_000));

    (platformApi.followChannel as jest.Mock).mockResolvedValue(
      page({}, { isFollowing: true }).viewer,
    );
    await act(async () => fireEvent.click(screen.getByRole('button', { name: 'Follow' })));
    await act(async () => pending[1](page()));
    expect(screen.getByRole('button', { name: 'Following' })).toBeInTheDocument();

    // The next one is asked for as usual.
    await act(async () => jest.advanceTimersByTimeAsync(30_000));
    expect(pending).toHaveLength(3);
  });
});

test('finds out why the picture stopped, and when the creator is back', async () => {
  answers(page(), { ...page(), reconnecting: true }, page());
  await show();
  await screen.findByTestId('player');
  expect(mockPlayer.reconnecting).toBe(false);

  jest.useFakeTimers();
  await act(async () => mockPlayer.onStalled(true));
  expect(mockPlayer.reconnecting).toBe(true);
  // Not after the usual half a minute.
  await act(async () => jest.advanceTimersByTimeAsync(5000));
  expect(mockPlayer.reconnecting).toBe(false);
  jest.useRealTimers();
});

describe('on a phone', () => {
  const { matchMedia } = window;
  beforeEach(() => {
    window.matchMedia = jest.fn(query => ({
      ...matchMedia(query),
      matches: query.includes('portrait'),
    }));
    Object.assign(navigator, { clipboard: { writeText: jest.fn(async () => undefined) } });
  });
  afterEach(() => {
    window.matchMedia = matchMedia;
  });

  test('following is a picture with a name, and sharing is in the menu', async () => {
    answers(page({}, { isFollowing: true }));
    await show();
    const following = screen.getByRole('button', { name: 'Following' });
    expect(following).toHaveAttribute('aria-pressed', 'true');
    expect(following.textContent).toBe('');

    fireEvent.click(screen.getByRole('button', { name: 'More actions' }));
    await act(async () => fireEvent.click(await screen.findByText('Share')));
    expect(navigator.clipboard.writeText).toHaveBeenCalledWith(window.location.href);
  });

  test('following keeps its word until it is done', async () => {
    answers(page());
    await show();
    expect(screen.getByRole('button', { name: 'Follow' })).toHaveTextContent('Follow');
  });
});

test('links of a profile are only ever addresses of web pages', async () => {
  answers(page());
  await show();
  expect(screen.getByRole('link', { name: 'example.com/me' })).toHaveAttribute(
    'rel',
    'noopener noreferrer nofollow ugc',
  );
  expect(document.querySelector('a[href^="javascript"]')).toBeNull();
});

test('the end of a stream is read out to whoever is there', async () => {
  jest.useFakeTimers();
  answers(page(), page({ isLive: false }));
  await show();
  const news = () => screen.getAllByRole('status').map(({ textContent }) => textContent);
  expect(news()).not.toContain('nightowl is offline');
  await act(async () => jest.advanceTimersByTimeAsync(30_000));
  expect(news()).toContain('nightowl is offline');
  jest.useRealTimers();
});
