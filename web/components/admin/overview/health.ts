import { Localization } from '../../../types/localization';

export type Health = {
  healthy: boolean;
  healthPercentage: number;
  message: string;
  representation: number;
};

export type Verdict = {
  tone: 'ok' | 'warning' | 'error' | 'quiet';
  title: string;
  reason: string;
  // Where the reason given can be put right.
  fix?: { label: string; href: string };
};

// eslint-disable-next-line no-unused-vars
type Translate = (key: string, vars?: Record<string, string | number>) => string;

const { Health: H } = Localization.Admin;

const VIDEO = '/admin/config-video';
const HARDWARE = '/admin/hardware-info';

// The server explains problems in English sentences without a code, so the
// place to fix them is read from the wording in metrics/healthOverview.go.
const fixFor = (message: string, t: Translate): Verdict['fix'] => {
  if (/cpu usage/i.test(message)) return { label: t(H.checkHardware), href: HARDWARE };
  if (/kbps|passthrough|latency/i.test(message)) return { label: t(H.changeVideo), href: VIDEO };
  return undefined;
};

export const readVerdict = (
  health: Health | null,
  online: boolean,
  t: Translate,
  viewers = 0,
  // How long the stream still waits for a lost connection. Zero once there is one
  // again and only the picture is missing, undefined when nothing was lost.
  secondsLeft?: number,
): Verdict => {
  if (secondsLeft === 0) {
    return {
      tone: 'warning',
      title: t(Localization.Admin.Shell.reconnecting),
      reason: t(H.reconnectingBack),
    };
  }
  if (secondsLeft) {
    return {
      tone: 'warning',
      title: t(H.reconnectingTitle),
      reason: t(H.reconnecting, { count: secondsLeft }),
    };
  }
  if (!online) return { tone: 'quiet', title: t(H.offAirTitle), reason: t(H.offAir) };
  if (!health && viewers > 0) {
    return { tone: 'quiet', title: t(H.measuringTitle), reason: t(H.measuring) };
  }
  if (!health) return { tone: 'quiet', title: t(H.waitingTitle), reason: t(H.waiting) };

  const { healthy, healthPercentage: percent, message } = health;
  const fix = message ? fixFor(message, t) : undefined;
  if (!healthy) {
    return {
      tone: 'error',
      title: t(H.troubleTitle),
      reason: message || t(H.trouble, { percent }),
      fix,
    };
  }
  if (message) return { tone: 'warning', title: t(H.watchTitle), reason: message, fix };
  return { tone: 'ok', title: t(H.steadyTitle), reason: t(H.steady, { percent }) };
};
