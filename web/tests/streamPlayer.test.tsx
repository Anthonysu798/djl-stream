import { act, render, screen } from '@testing-library/react';
import { createStore, Provider } from 'jotai';
import { StreamPlayer, StreamPlayerProps } from '../components/video/StreamPlayer/StreamPlayer';
import { isVideoPlayingAtom } from '../components/stores/ClientConfigStore';

type Listener = (event: { type: string }) => void;

// As much of a player as the page talks to.
const makePlayer = () => {
  const listeners: [string, Listener][] = [];
  const state = { muted: false };
  const on = (events: string | string[], listener: Listener) =>
    [events].flat().forEach(event => listeners.push([event, listener]));
  return {
    on,
    one: on,
    off: jest.fn(),
    addChild: jest.fn(),
    controlBar: { addChild: jest.fn(), children: () => [], children_: [] },
    muted: (value?: boolean) => {
      if (value !== undefined) state.muted = value;
      return state.muted;
    },
    volume: () => 1,
    paused: () => false,
    ended: () => false,
    seeking: () => false,
    playbackRate: () => 1,
    readyState: () => 4,
    // Moves on, or it would pass for stalled.
    currentTime: () => Date.now() / 1000,
    buffered: () => [],
    isDisposed: () => false,
    tech: (): unknown => undefined,
    fire: (type: string) =>
      listeners.filter(([event]) => event === type).forEach(([, listener]) => listener({ type })),
  };
};

let mockPlayer: ReturnType<typeof makePlayer>;
let mockReady: () => void;
class MockButton {
  addClass = jest.fn();

  controlText = jest.fn();

  hide = jest.fn();

  show = jest.fn();

  el = () => document.createElement('button');
}
const mockSettings = jest.fn<object, unknown[]>(() => ({}));
jest.mock('../components/video/settings-menu', () => ({
  createVideoSettingsMenuButton: (...parts: unknown[]) => mockSettings(...parts),
  LATENCY_COMPENSATION_ENABLED: 'latencyCompensatorEnabled',
}));
jest.mock('react-hotkeys-hook', () => ({ useHotkeys: jest.fn() }));
jest.mock('../components/video/VideoJS/VideoJS', () => ({
  VideoJS: ({ onReady }) => {
    mockReady = () =>
      onReady(mockPlayer, {
        getComponent: () => MockButton,
        hookOnce: jest.fn(),
        Vhs: {},
        xhr: jest.fn(),
      });
    return null;
  },
}));

const asked = () =>
  (globalThis.fetch as jest.Mock).mock.calls.map(([url]) => new URL(url, 'http://x').pathname);

const play = (props: Partial<StreamPlayerProps>) => {
  const store = createStore();
  mockPlayer = makePlayer();
  const view = render(
    <Provider store={store}>
      <StreamPlayer source="/hls/stream.m3u8" online title="Tonight" {...props} />
    </Provider>,
  );
  act(() => mockReady());
  act(() => mockPlayer.fire('playing'));
  act(() => jest.advanceTimersByTime(10_500));
  return { store, ...view };
};

beforeEach(() => {
  jest.useFakeTimers();
  jest.spyOn(console, 'debug').mockImplementation(() => {});
  globalThis.fetch = jest.fn(async () => ({ ok: true, json: async () => [] })) as jest.Mock;
});
afterEach(() => {
  jest.useRealTimers();
  jest.restoreAllMocks();
});

test("the server's own stream counts its viewers and reports how it plays", () => {
  const { store, unmount } = play({});
  expect(asked()).toEqual(expect.arrayContaining(['/api/ping', '/api/metrics/cmcd']));
  expect(store.get(isVideoPlayingAtom)).toBe(true);
  act(() => mockPlayer.fire('dispose'));
  unmount();
});

describe('a channel whose picture stands still', () => {
  const source = '/hls/channels/c1/stream.m3u8';

  test('says that the creator lost the connection, when that is so', () => {
    play({ source, reconnecting: true });
    act(() => mockPlayer.fire('waiting'));
    expect(screen.getByRole('status')).toHaveTextContent('Reconnecting');
  });

  test('blames the connection of the viewer otherwise, and only when it takes long', () => {
    const onStalled = jest.fn();
    play({ source, onStalled });
    act(() => mockPlayer.fire('waiting'));
    expect(onStalled).toHaveBeenLastCalledWith(true);
    expect(screen.queryByRole('status')).toBeNull();
    act(() => jest.advanceTimersByTime(5000));
    expect(screen.getByRole('status')).toHaveTextContent('Slow connection');

    act(() => mockPlayer.fire('timeupdate'));
    expect(screen.queryByRole('status')).toBeNull();
    expect(onStalled).toHaveBeenLastCalledWith(false);
  });
});

test('a channel asks for nothing of the own stream of the server, and does not pass for it', () => {
  const onPlayback = jest.fn();
  const { store } = play({
    source: '/hls/channels/c1/stream.m3u8',
    thumbnailUrl: '/media/channels/c1/thumbnail.jpg',
    onPlayback,
  });
  expect(asked()).toEqual([]);
  expect(document.querySelector('img[src^="/thumbnail"]')).toBeNull();
  expect(store.get(isVideoPlayingAtom)).toBe(false);

  expect(onPlayback).toHaveBeenLastCalledWith({ playing: true, audible: true });
  mockPlayer.muted(true);
  act(() => mockPlayer.fire('volumechange'));
  expect(onPlayback).toHaveBeenLastCalledWith({ playing: true, audible: false });
  act(() => mockPlayer.fire('pause'));
  expect(onPlayback).toHaveBeenLastCalledWith({ playing: false, audible: false });
});

test('offers the best quality first, whatever order the playlist has', async () => {
  jest.useRealTimers();
  const variants = [
    { height: 720, bandwidth: 2_500_000 },
    { height: 360, bandwidth: 800_000 },
    { height: 1080, bandwidth: 4_000_000 },
    { height: 1080, bandwidth: 6_000_000 },
  ];
  mockPlayer = makePlayer();
  mockPlayer.tech = () => ({ vhs: { representations: () => variants } });
  render(<StreamPlayer source="/hls/channels/c1/stream.m3u8" online title="Tonight" />);
  act(() => mockReady());
  await act(async () => mockPlayer.fire('loadedmetadata'));
  expect(mockSettings.mock.lastCall[2]).toEqual([
    { index: 3, name: '1080p 6.0 Mbps' },
    { index: 2, name: '1080p 4.0 Mbps' },
    { index: 0, name: '720p' },
    { index: 1, name: '360p' },
  ]);
});
