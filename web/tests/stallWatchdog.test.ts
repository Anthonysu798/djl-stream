import {
  CHECK_INTERVAL_MS,
  ENDED_LIMIT_MS,
  RETRY_LIMIT_MS,
  STALL_LIMIT_MS,
  StallWatchdog,
} from '../components/video/stallWatchdog';

const setup = () => {
  const state = { time: 5, paused: false, ended: false, waiting: false };
  const reload = jest.fn();
  const watchdog = new StallWatchdog(
    { currentTime: () => state.time, paused: () => state.paused, ended: () => state.ended },
    reload,
    () => state.waiting,
  );
  watchdog.start();
  // The first check only records where playback is.
  jest.advanceTimersByTime(CHECK_INTERVAL_MS);
  return { state, reload, watchdog };
};

describe('StallWatchdog', () => {
  beforeEach(() => jest.useFakeTimers());
  afterEach(() => jest.useRealTimers());

  it('reloads a frozen player once the limit has passed', () => {
    const { reload } = setup();
    jest.advanceTimersByTime(STALL_LIMIT_MS - CHECK_INTERVAL_MS);
    expect(reload).not.toHaveBeenCalled();
    jest.advanceTimersByTime(CHECK_INTERVAL_MS);
    expect(reload).toHaveBeenCalledTimes(1);
  });

  it('waits longer before each further attempt', () => {
    const { reload } = setup();
    jest.advanceTimersByTime(STALL_LIMIT_MS + RETRY_LIMIT_MS - CHECK_INTERVAL_MS);
    expect(reload).toHaveBeenCalledTimes(1);
    jest.advanceTimersByTime(CHECK_INTERVAL_MS);
    expect(reload).toHaveBeenCalledTimes(2);
  });

  it('does not load the last seconds again while the broadcaster is away', () => {
    const { state, reload } = setup();
    state.waiting = true;
    jest.advanceTimersByTime(STALL_LIMIT_MS * 5);
    expect(reload).not.toHaveBeenCalled();

    // Back, but the player did not notice.
    state.waiting = false;
    jest.advanceTimersByTime(STALL_LIMIT_MS);
    expect(reload).toHaveBeenCalledTimes(1);
  });

  it('leaves a playing player alone', () => {
    const { state, reload } = setup();
    for (let i = 0; i < 60; i += 1) {
      state.time += 1;
      jest.advanceTimersByTime(CHECK_INTERVAL_MS);
    }
    expect(reload).not.toHaveBeenCalled();
  });

  it('leaves a player the viewer paused alone', () => {
    const { state, reload } = setup();
    state.paused = true;
    jest.advanceTimersByTime(STALL_LIMIT_MS * 5);
    expect(reload).not.toHaveBeenCalled();
  });

  it('restarts a player that ended although the server is live', () => {
    const { state, reload } = setup();
    state.paused = true;
    state.ended = true;
    jest.advanceTimersByTime(ENDED_LIMIT_MS - CHECK_INTERVAL_MS);
    expect(reload).not.toHaveBeenCalled();
    jest.advanceTimersByTime(CHECK_INTERVAL_MS);
    expect(reload).toHaveBeenCalledTimes(1);
  });

  it('does nothing after it was stopped', () => {
    const { reload, watchdog } = setup();
    watchdog.stop();
    jest.advanceTimersByTime(STALL_LIMIT_MS * 5);
    expect(reload).not.toHaveBeenCalled();
  });
});
