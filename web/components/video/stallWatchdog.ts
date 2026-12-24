// Gets a live player moving again after it froze.
//
// When a broadcast drops, the server closes the playlist with an offline clip.
// The player stops asking for updates, plays that clip and ends. If the
// broadcast came back in the meantime, the page never left the live view and
// nothing would start the player again. A player can also be left waiting for
// segments that no longer exist, without ever reporting an error. Loading the
// source again is what a viewer would do by hand with a page reload.
//
// The player only exists while the server is live, so one that ended here is
// always one to restart.

export const CHECK_INTERVAL_MS = 1000;

// Longer than the pause a slow connection normally needs to refill its buffer.
export const STALL_LIMIT_MS = 8000;

// An ended player has nothing left to wait for. The pause only gives the page
// time to learn that the broadcast is really over.
export const ENDED_LIMIT_MS = 3000;

// Between attempts, while the new broadcast may not have a playlist yet.
export const RETRY_LIMIT_MS = 12000;

interface WatchedPlayer {
  currentTime(): number;
  paused(): boolean;
  ended(): boolean;
}

export class StallWatchdog {
  private timer: ReturnType<typeof setInterval> | null = null;

  private lastPosition = -1;

  private stalledMs = 0;

  private retrying = false;

  constructor(
    private readonly player: WatchedPlayer,
    private readonly reload: () => void,
    // Nothing new can come while the server waits for the broadcaster. Loading
    // the source then would only play the last seconds again.
    private readonly isWaiting: () => boolean = () => false,
  ) {}

  start() {
    if (!this.timer) {
      this.timer = setInterval(() => this.check(), CHECK_INTERVAL_MS);
    }
  }

  stop() {
    if (this.timer) {
      clearInterval(this.timer);
    }
    this.timer = null;
  }

  private check() {
    const position = this.player.currentTime();
    const moved = position !== this.lastPosition;
    this.lastPosition = position;

    // Ending also pauses the player, which is not the viewer's choice.
    const ended = this.player.ended();
    if (moved || (this.player.paused() && !ended) || this.isWaiting()) {
      this.stalledMs = 0;
      this.retrying = false;
      return;
    }

    // Counting checks rather than reading the clock keeps a laptop that just
    // woke up from being taken for a stall.
    this.stalledMs += CHECK_INTERVAL_MS;
    const firstLimit = ended ? ENDED_LIMIT_MS : STALL_LIMIT_MS;
    if (this.stalledMs >= (this.retrying ? RETRY_LIMIT_MS : firstLimit)) {
      this.stalledMs = 0;
      this.retrying = true;
      this.reload();
    }
  }
}
