import { readableBytes } from '../../../utils/format';
import { Localization } from '../../../types/localization';
import { ServerWarning } from '../../../types/server-warning';
import { formatMoment } from '../data/formatWhen';

export type WarningText = {
  tone: 'error' | 'warning' | 'quiet';
  title: string;
  // What to do about it.
  advice: string;
  // Where to do it.
  fix?: { label: string; href: string };
};

// eslint-disable-next-line no-unused-vars
type Translate = (key: string, vars?: Record<string, string | number>) => string;

const { Warnings: W, Health, Offline } = Localization.Admin;

const SERVER = '/admin/config/server';
const VIDEO = '/admin/config-video';
const RECORDINGS = '/admin/recordings';

// The codes are listed in openapi.yaml, at ServerWarning. One that this page
// doesn't know yet is left out.
export const describeWarning = (warning: ServerWarning, t: Translate): WarningText | undefined => {
  const { code, percent = 0, freeBytes, address = '', time } = warning;
  const attempt = { address, time: time ? formatMoment(time, { timeStyle: 'short' }) : '' };

  switch (code) {
    case 'ffmpegMissing':
      return {
        tone: 'error',
        title: t(W.ffmpegMissing),
        advice: t(W.ffmpegMissingFix),
        fix: { label: t(W.setFfmpegPath), href: SERVER },
      };
    case 'storageSettings':
      return {
        tone: 'error',
        title: t(W.storageSettings),
        advice: t(W.storageSettingsFix),
        fix: { label: t(W.openStorage), href: `${SERVER}?tab=3` },
      };
    case 'refusedStreamKey':
      // Scanners try keys at every open port, so this is no alarm.
      return {
        tone: 'quiet',
        title: t(W.refusedStreamKey),
        advice: t(W.refusedStreamKeyFix, attempt),
        fix: { label: t(Offline.manageKeys), href: `${SERVER}?tab=2` },
      };
    case 'refusedVideo':
      return {
        tone: 'error',
        title: t(W.refusedVideo),
        advice: t(W.refusedVideoFix, attempt),
      };
    case 'streamHeld':
      return { tone: 'quiet', title: t(W.streamHeld), advice: t(W.streamHeldFix) };
    case 'lowDiskSpace':
      return {
        tone: 'warning',
        title: t(W.lowDiskSpace),
        advice: t(W.lowDiskSpaceFix, { free: readableBytes(freeBytes) }),
      };
    case 'recordingDiskFull':
      return {
        tone: 'warning',
        title: t(W.recordingDiskFull),
        advice: t(W.recordingDiskFullFix, { free: readableBytes(freeBytes) }),
        fix: { label: t(W.openRecordings), href: RECORDINGS },
      };
    case 'recordingFailed':
      return {
        tone: 'warning',
        title: t(W.recordingFailed),
        advice: t(W.recordingFailedFix),
        fix: { label: t(W.openRecordings), href: RECORDINGS },
      };
    case 'recordingGap':
      return {
        tone: 'warning',
        title: t(W.recordingGap),
        advice: t(W.recordingGapFix),
        fix: { label: t(W.openRecordings), href: RECORDINGS },
      };
    case 'playbackTrouble':
      return {
        tone: 'warning',
        title: t(Health.troubleTitle),
        advice: t(W.playbackTroubleFix, { percent }),
        fix: { label: t(Health.changeVideo), href: VIDEO },
      };
    case 'highCpu':
      return {
        tone: 'warning',
        title: t(W.highCpu, { percent }),
        advice: t(W.highCpuFix),
        fix: { label: t(Health.changeVideo), href: VIDEO },
      };
    case 'highMemory':
      return {
        tone: 'warning',
        title: t(W.highMemory, { percent }),
        advice: t(W.highMemoryFix),
        fix: { label: t(Health.changeVideo), href: VIDEO },
      };
    default:
      return undefined;
  }
};
