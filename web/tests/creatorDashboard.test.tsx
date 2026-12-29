import { ReactNode } from 'react';
import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { createStore, Provider } from 'jotai';
import { AnalyticsPage } from '../components/platform/creator/AnalyticsPage';
import { ChatPage } from '../components/platform/creator/ChatPage';
import { CommunityPage } from '../components/platform/creator/CommunityPage';
import { ConnectionFields } from '../components/platform/creator/ConnectionFields';
import { DayChart, scaleEnd } from '../components/platform/creator/DayChart';
import { StreamPage } from '../components/platform/creator/StreamPage';
import { WordInput } from '../components/platform/creator/WordInput';
import { addWords } from '../components/platform/creator/addWords';
import { ToastStack, ToastStackProvider } from '../components/arc/toast-stack/toast-stack';
import { sessionAtom } from '../components/platform/session';
import { ChatSettings, CreatorStatus, PlatformSession } from '../interfaces/platform';

jest.mock('next/router', () => ({ useRouter: () => ({ pathname: '/dashboard', isReady: true }) }));
// They bring a player, a socket and an animation that this is not about.
jest.mock('../components/platform/creator/LivePreview', () => ({ LivePreview: () => null }));
jest.mock('../components/platform/creator/OwnChat', () => ({ OwnChat: () => <p>own chat</p> }));
jest.mock('../components/ui/Loader/Loader', () => ({
  Loader: ({ children }: { children?: ReactNode }) => <p>{children}</p>,
}));

const session: PlatformSession = {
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
  isLive: false,
};

const offline: CreatorStatus = {
  isLive: false,
  reconnecting: false,
  viewers: 0,
  peakViewers: 0,
  followerCount: 0,
  serverUrl: 'rtmp://live.example.com/live',
};

const channel = {
  title: 'Night four',
  categorySlug: 'music',
  language: 'en',
  tags: ['chill'],
  mature: false,
  searchEngines: false,
};

const KEY = 'djl_fixture_0123456789';

type Answer =
  { status?: number; body?: unknown } | ((body: any) => { status?: number; body?: unknown });

// Answers requests by method and the end of their path.
const serve = (answers: Record<string, Answer>) => {
  const requests: { name: string; body: any }[] = [];
  global.fetch = jest.fn(async (url: string, options: RequestInit = {}) => {
    const path = String(url)
      .replace(/^\/api/, '')
      .split('?')[0];
    const name = `${options.method ?? 'GET'} ${path}`;
    const body = options.body ? JSON.parse(options.body as string) : undefined;
    requests.push({ name, body });
    const answer = answers[name] ?? { status: 404, body: { code: 'not_found', message: '' } };
    const { status = 200, body: result } = typeof answer === 'function' ? answer(body) : answer;
    return { ok: status < 400, status, json: async () => result } as Response;
  }) as unknown as typeof fetch;
  return requests;
};

// The pages are only there once somebody is signed in.
const show = (page: ReactNode) => {
  const store = createStore();
  store.set(sessionAtom, session);
  render(
    <Provider store={store}>
      <ToastStackProvider>
        {page}
        <ToastStack />
      </ToastStackProvider>
    </Provider>,
  );
};

describe('list of words', () => {
  const limits = { maxWords: 4, maxLength: 6 };

  it('takes many at once and leaves out what is there', () => {
    expect(addWords(['one'], ' two,three;ONE\r\n\n two ', limits)).toEqual({
      words: ['one', 'two', 'three'],
      isFull: false,
    });
  });

  it('keeps to its limits and says so', () => {
    expect(addWords(['a', 'b', 'c'], 'd, e', limits)).toEqual({
      words: ['a', 'b', 'c', 'd'],
      isFull: true,
    });
    expect(addWords([], 'too long, ok', limits)).toEqual({
      words: ['ok'],
      tooLong: 'too long',
      isFull: false,
    });
  });
});

describe('field for words', () => {
  it('removes a word with Backspace, but not while the key is held down', () => {
    const onChange = jest.fn();
    render(
      <WordInput
        id="words"
        words={['one', 'two']}
        maxWords={5}
        maxLength={10}
        onChange={onChange}
      />,
    );
    const field = screen.getByRole('textbox');
    fireEvent.keyDown(field, { key: 'Backspace', repeat: true });
    expect(onChange).not.toHaveBeenCalled();
    fireEvent.keyDown(field, { key: 'Backspace' });
    expect(onChange).toHaveBeenCalledWith(['one']);
  });
});

describe('chart of days', () => {
  it('ends its scale at a round number', () => {
    expect([0, 1, 2, 3, 7, 11, 118, 130, 211, 999, 18234].map(scaleEnd)).toEqual([
      2, 2, 2, 4, 8, 12, 120, 160, 400, 1000, 20000,
    ]);
  });

  it('reads a day to the keyboard and has all of them as a table', () => {
    const days = [
      { day: '2026-12-22', count: 3 },
      { day: '2026-12-23', count: 0 },
      { day: '2026-12-24', count: 1200 },
    ];
    render(<DayChart label="Viewers" days={days} tone="audience" />);
    const plot = screen.getByRole('group', { name: 'Viewers' });
    fireEvent.keyDown(plot, { key: 'End' });
    expect(screen.getByRole('status')).toHaveTextContent('1,200 Dec 24');
    fireEvent.keyDown(plot, { key: 'ArrowLeft' });
    expect(screen.getByRole('status')).toHaveTextContent('0 Dec 23');
    expect(within(screen.getByRole('table')).getAllByRole('row')).toHaveLength(4);
    fireEvent.keyDown(plot, { key: 'Escape' });
    expect(screen.getByRole('status')).toBeEmptyDOMElement();
  });

  it('puts a date under the last day, however many there are', () => {
    [7, 30, 90].forEach(count => {
      const days = Array.from({ length: count }, (_, index) => ({
        day: new Date(Date.UTC(2026, 11, 25 - count + index)).toISOString().slice(0, 10),
        count: index,
      }));
      const { container, unmount } = render(
        <DayChart label="Viewers" days={days} tone="audience" />,
      );
      // The table has it, too.
      expect(within(container).getAllByText('Dec 24')).toHaveLength(2);
      unmount();
    });
  });
});

describe('analytics', () => {
  const nothing = {
    followers: [{ day: '2026-12-24', count: 0 }],
    viewers: [{ day: '2026-12-24', count: 0 }],
    followerCount: 0,
    newFollowers: 0,
    minutesLive: 0,
    averageViewers: 0,
    peakViewers: 0,
    broadcasts: [] as unknown[],
  };

  it('lets somebody look at another time when there was no stream in this one', async () => {
    serve({
      'GET /creator/stats': { body: nothing },
      'GET /channels/anna': { body: { channel: { lastLiveAt: '2026-10-01T20:00:00Z' } } },
    });
    show(<AnalyticsPage />);
    expect(await screen.findByText('You did not stream in this time.')).toBeTruthy();
    expect(screen.getByRole('button', { name: '90 days' })).toBeTruthy();
    expect(screen.queryByText('Nothing to show yet')).toBeNull();
  });

  it('says what comes after the first stream', async () => {
    serve({
      'GET /creator/stats': { body: nothing },
      'GET /channels/anna': { body: { channel: { isLive: false } } },
    });
    show(<AnalyticsPage />);
    expect(await screen.findByText('Nothing to show yet')).toBeTruthy();
  });
});

describe('community', () => {
  const PATH = '/channels/anna/moderation';
  const since = '2026-12-01T00:00:00Z';

  it('lifts a ban and puts it back as it was', async () => {
    const banned = [
      { username: 'spammer1', level: 1, since, reason: 'Links' },
      { username: 'spammer2', level: 1, since, reason: '' },
    ];
    const requests = serve({
      'GET /creator/followers': { body: { total: 0, people: [] } },
      [`GET ${PATH}/moderators`]: { body: { total: 0, people: [] } },
      [`GET ${PATH}/bans`]: { body: { total: 2, people: banned } },
      [`DELETE ${PATH}/bans/spammer1`]: { status: 204 },
      [`PUT ${PATH}/bans/spammer1`]: { status: 204 },
    });
    show(<CommunityPage />);
    fireEvent.click(await screen.findByRole('button', { name: /^Banned/ }));
    const lift = await screen.findByRole('button', { name: 'Unban: spammer1' });
    lift.focus();
    fireEvent.click(lift);
    expect(await screen.findByText('spammer1 can chat again')).toBeTruthy();
    await waitFor(() => expect(screen.queryByText('spammer1')).toBeNull());
    // Whoever works through the list with the keyboard goes on from there.
    expect(screen.getByRole('button', { name: 'Unban: spammer2' })).toHaveFocus();

    fireEvent.click(screen.getByRole('button', { name: 'Undo' }));
    expect(await screen.findByText('spammer1 is banned')).toBeTruthy();
    expect(requests.find(({ name }) => name.startsWith('PUT')).body).toEqual({ reason: 'Links' });
    expect(await screen.findByText('spammer1')).toBeTruthy();
  });
});

describe('address and key', () => {
  const details = { serverUrl: 'rtmp://live.example.com/live', streamKey: KEY };

  it('fetches the key only when it is asked for, and copies it unseen', async () => {
    const writeText = jest.fn().mockResolvedValue(undefined);
    Object.assign(navigator, { clipboard: { writeText } });
    const requests = serve({ 'GET /creator/streamkey': { body: details } });
    show(<ConnectionFields serverUrl={details.serverUrl} />);
    // The address is no secret.
    expect(screen.getByText(details.serverUrl)).toBeTruthy();
    expect(requests).toHaveLength(0);

    fireEvent.click(screen.getByRole('button', { name: 'Copy stream key' }));
    await waitFor(() => expect(writeText).toHaveBeenCalledWith(KEY));
    expect(await screen.findByText('Stream key: Copied')).toBeTruthy();
    expect(screen.queryByText(KEY)).toBeNull();

    fireEvent.click(screen.getByRole('button', { name: 'Show key' }));
    expect(await screen.findByText(KEY)).toBeTruthy();
    fireEvent.click(screen.getByRole('button', { name: 'Hide key' }));
    expect(screen.queryByText(KEY)).toBeNull();
  });

  it('sends somebody without a confirmed address to the code', async () => {
    serve({
      'GET /creator/streamkey': { status: 403, body: { code: 'email_unverified', message: '' } },
    });
    show(<ConnectionFields />);
    fireEvent.click(screen.getByRole('button', { name: 'Show key' }));
    const link = await screen.findByRole('link', { name: 'Enter the code' });
    expect(link.getAttribute('href')).toMatch(/^\/verify/);
  });

  it('asks before it replaces the key', async () => {
    const requests = serve({ 'POST /creator/streamkey': { body: details } });
    show(<ConnectionFields canReset />);
    fireEvent.click(screen.getByRole('button', { name: 'Reset key' }));
    const dialog = await screen.findByRole('dialog');
    expect(dialog).toHaveTextContent('If you are live, your stream ends');
    expect(requests).toHaveLength(0);
    fireEvent.click(within(dialog).getByRole('button', { name: 'Reset key' }));
    expect(await screen.findByText('You have a new stream key')).toBeTruthy();
    expect(screen.queryByText(KEY)).toBeNull();
  });
});

describe('stream page', () => {
  beforeEach(() => jest.useFakeTimers());
  afterEach(() => jest.useRealTimers());

  const passSeconds = (seconds: number) =>
    act(async () => {
      await jest.advanceTimersByTimeAsync(seconds * 1000);
    });

  it('moves on by itself when the video arrives', async () => {
    let status = offline;
    serve({
      'GET /creator/status': () => ({ body: status }),
      'GET /creator/channel': { body: channel },
      'GET /categories': { body: [] },
      'GET /creator/followers': { body: { total: 0, people: [] } },
      'GET /account/session': () => ({ body: { ...session, isLive: status.isLive } }),
      'GET /channels/anna': { body: { channel: { id: 'c1', handle: 'anna' } } },
    });
    show(<StreamPage />);
    await passSeconds(0.1);
    expect(screen.getByRole('heading', { name: "You're offline" })).toBeTruthy();
    expect(screen.getByText('Waiting for your video')).toBeTruthy();

    status = {
      ...offline,
      isLive: true,
      viewers: 7,
      peakViewers: 9,
      startedAt: new Date().toISOString(),
    };
    await passSeconds(4);
    expect(screen.getByRole('heading', { name: "You're live" })).toBeTruthy();
    expect(screen.getByText('Watching now').nextSibling).toHaveTextContent('7');
    expect(screen.queryByText('Waiting for your video')).toBeNull();
  });

  it('saves by itself whether search engines may show the channel', async () => {
    let saved: Record<string, unknown> = { ...channel, title: '' };
    const requests = serve({
      'GET /creator/status': { body: offline },
      'GET /creator/channel': () => ({ body: saved }),
      'PUT /creator/channel': body => {
        saved = { ...saved, ...body };
        return { body: saved };
      },
      'GET /categories': { body: [] },
    });
    show(<StreamPage />);
    await passSeconds(0.1);
    // The form is open, because the channel has no title yet.
    const choice = screen.getByRole('switch', { name: 'Let search engines show my channel' });
    expect(choice).not.toBeChecked();
    choice.focus();
    fireEvent.click(choice);
    // It is not disabled while it saves, or the focus would be gone.
    expect(choice).toBeEnabled();
    expect(choice).toBeChecked();
    await passSeconds(0.1);
    expect(choice).toBeChecked();
    expect(choice).toHaveFocus();
    const changes = () =>
      requests.filter(({ name }) => name.startsWith('PUT')).map(({ body }) => body);
    expect(changes()).toEqual([expect.objectContaining({ title: '', searchEngines: true })]);

    // The form was opened before that and must not take it back.
    fireEvent.change(screen.getByLabelText('Title'), { target: { value: 'Night five' } });
    fireEvent.click(screen.getByRole('button', { name: 'Save' }));
    await passSeconds(0.1);
    expect(changes()[1]).toMatchObject({ title: 'Night five' });
    expect(changes()[1]).not.toHaveProperty('searchEngines');
    expect(choice).toBeChecked();
  });

  it('keeps what is typed when the stream starts meanwhile', async () => {
    let status = offline;
    serve({
      'GET /creator/status': () => ({ body: status }),
      'GET /creator/channel': { body: { ...channel, title: '' } },
      'GET /categories': { body: [] },
      'GET /creator/followers': { body: { total: 0, people: [] } },
      'GET /account/session': () => ({ body: { ...session, isLive: status.isLive } }),
      'GET /channels/anna': { body: { channel: { id: 'c1', handle: 'anna' } } },
    });
    show(<StreamPage />);
    await passSeconds(0.1);
    fireEvent.change(screen.getByRole('textbox', { name: 'Title' }), {
      target: { value: 'Night five' },
    });
    status = { ...offline, isLive: true, startedAt: new Date().toISOString() };
    await passSeconds(4);
    expect(screen.getByRole('heading', { name: "You're live" })).toBeTruthy();
    expect(screen.getByRole('textbox', { name: 'Title' })).toHaveValue('Night five');
  });

  it('does not praise the video while the connection is lost', async () => {
    const video = {
      width: 1920,
      height: 1080,
      framerate: 60,
      videoCodec: 'H.264',
      audioCodec: 'AAC',
      videoBitrate: 6000,
      audioBitrate: 160,
      encoder: '',
    };
    let reconnecting = false;
    serve({
      'GET /creator/status': () => ({
        body: { ...offline, isLive: true, startedAt: '2026-12-24T00:00:00Z', video, reconnecting },
      }),
      'GET /creator/channel': { body: channel },
      'GET /categories': { body: [] },
      'GET /creator/followers': { body: { total: 0, people: [] } },
      'GET /account/session': { body: { ...session, isLive: true } },
      'GET /channels/anna': { body: { channel: { id: 'c1', handle: 'anna' } } },
    });
    show(<StreamPage />);
    await passSeconds(0.1);
    expect(screen.getByText('Your video arrives well.')).toBeTruthy();
    reconnecting = true;
    await passSeconds(4);
    expect(screen.getByRole('heading', { name: 'Your connection was lost' })).toBeTruthy();
    expect(screen.getByText(/Most software reconnects by itself/)).toBeTruthy();
    expect(screen.queryByText('Your video arrives well.')).toBeNull();
  });

  it.each([
    ['server_full', 'The site is full'],
    ['suspended', 'Your channel is suspended'],
    ['email_unverified', 'Confirm your email address first.'],
    ['already_live', 'Somebody else tried to stream with your key'],
    ['no_video', 'Your software sends no video that can be shown'],
  ] as const)('explains %s', async (refused, title) => {
    serve({
      'GET /creator/status': { body: { ...offline, refused } },
      'GET /creator/channel': { body: channel },
      'GET /categories': { body: [] },
    });
    show(<StreamPage />);
    await passSeconds(0.1);
    expect(screen.getByText(title)).toBeTruthy();
  });

  it('says to stop the software after ending the stream here', async () => {
    let isLive = true;
    serve({
      'GET /creator/status': () => ({
        body: { ...offline, isLive, startedAt: '2026-12-24T00:00:00Z' },
      }),
      'GET /creator/channel': { body: channel },
      'GET /categories': { body: [] },
      'GET /creator/followers': { body: { total: 0, people: [] } },
      'GET /account/session': { body: session },
      'GET /channels/anna': { body: { channel: { id: 'c1', handle: 'anna' } } },
      'POST /creator/stream/end': () => {
        isLive = false;
        return { status: 204 };
      },
    });
    show(<StreamPage />);
    await passSeconds(0.1);
    fireEvent.click(screen.getByRole('button', { name: 'End stream' }));
    await passSeconds(0.5);
    fireEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'End stream' }));
    await passSeconds(1);
    expect(screen.getByRole('heading', { name: "You're offline" })).toBeTruthy();
    expect(screen.getByText(/Now stop it in your broadcasting software too/)).toBeTruthy();

    // The next stream begins, is about to be ended here and ends by itself.
    isLive = true;
    await passSeconds(4);
    fireEvent.click(screen.getByRole('button', { name: 'End stream' }));
    await passSeconds(0.5);
    isLive = false;
    await passSeconds(4);
    expect(screen.getByRole('heading', { name: "You're offline" })).toBeTruthy();
    expect(screen.queryByText(/Now stop it in your broadcasting software too/)).toBeNull();
    isLive = true;
    await passSeconds(4);
    expect(screen.queryByRole('dialog')).toBeNull();
  });
});

describe('chat settings', () => {
  const settings: ChatSettings = {
    rules: {
      protection: 'medium',
      slowModeSeconds: 0,
      followersOnlyMinutes: -1,
      minAccountAgeMinutes: 0,
      minLevel: 0,
      allowLinks: true,
      rules: 'Be kind.',
    },
    blockedWords: [],
  };
  const PATH = '/channels/anna/moderation/settings';

  it('saves a change at once, with the ones before it', async () => {
    const requests = serve({
      [`GET ${PATH}`]: { body: settings },
      [`PUT ${PATH}`]: body => ({ body }),
    });
    show(<ChatPage />);
    fireEvent.click(await screen.findByRole('radio', { name: /^High/ }));
    fireEvent.click(screen.getByRole('switch', { name: 'Allow links' }));
    await waitFor(() => {
      const saves = requests.filter(({ name }) => name.startsWith('PUT'));
      expect(saves).toHaveLength(2);
      expect(saves[1].body.rules).toMatchObject({ protection: 'high', allowLinks: false });
    });
  });

  it('takes a change back that the server refuses', async () => {
    serve({
      [`GET ${PATH}`]: { body: settings },
      [`PUT ${PATH}`]: { status: 403, body: { code: 'forbidden', message: '' } },
    });
    show(<ChatPage />);
    fireEvent.click(await screen.findByRole('radio', { name: /^High/ }));
    expect(await screen.findByText('You are not allowed to do that.')).toBeTruthy();
    expect(screen.getByRole('radio', { name: /^Medium/ })).toBeChecked();
  });

  it('saves the rules with a button', async () => {
    const requests = serve({
      [`GET ${PATH}`]: { body: settings },
      [`PUT ${PATH}`]: body => ({ body }),
    });
    show(<ChatPage />);
    const field = await screen.findByRole('textbox', { name: 'Chat rules' });
    fireEvent.change(field, { target: { value: 'No spoilers.' } });
    expect(requests.some(({ name }) => name.startsWith('PUT'))).toBe(false);
    fireEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => expect(requests.at(-1).body.rules.rules).toBe('No spoilers.'));
  });
});
