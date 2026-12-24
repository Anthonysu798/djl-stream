import { format } from 'date-fns';
import Bowser from 'bowser';

// formatDateOnly renders just the calendar date (no time of day), e.g.
// "Jun 25, 2026". Used for the admin user table's "Created" column.
export function formatDateOnly(date: string | Date) {
  return format(new Date(date), 'MMM d, yyyy');
}

// The way a language is written. Arabic is the only one here that runs right to
// left.
export const textDirection = (lang: string) => (lang === 'ar' ? 'rtl' : 'ltr');

const TIME_UNITS: [unit: Intl.RelativeTimeFormatUnit, seconds: number][] = [
  ['year', 31536000],
  ['month', 2592000],
  ['week', 604800],
  ['day', 86400],
  ['hour', 3600],
  ['minute', 60],
];

// How long ago something was, in the reader's language: "2 hours ago".
export function formatTimeAgo(date: string | Date, lang: string, now = Date.now()): string {
  const seconds = Math.max(60, (now - new Date(date).getTime()) / 1000);
  const [unit, size] = TIME_UNITS.find(([, length]) => seconds >= length);
  // Our Chinese texts are in traditional characters.
  const locale = lang === 'zh' ? 'zh-TW' : lang;
  return new Intl.RelativeTimeFormat(locale).format(-Math.floor(seconds / size), unit);
}

export function formatIPAddress(ipAddress: string): string {
  const ipAddressComponents = ipAddress.split(':');

  // Wipe out the port component
  ipAddressComponents[ipAddressComponents.length - 1] = '';

  let ip = ipAddressComponents.join(':');
  ip = ip.slice(0, ip.length - 1);
  if (ip === '[::1]' || ip === '127.0.0.1') {
    return 'Localhost';
  }

  return ip;
}

// check if obj is {}
export function isEmptyObject(obj) {
  return !obj || (Object.keys(obj).length === 0 && obj.constructor === Object);
}

function padLeft(text, pad, size) {
  return String(pad.repeat(size) + text).slice(-size);
}

export function parseSecondsToDurationString(seconds = 0) {
  const finiteSeconds = Number.isFinite(+seconds) ? Math.abs(seconds) : 0;

  const days = Math.floor(finiteSeconds / 86400);
  const daysString = days > 0 ? `${days} day${days > 1 ? 's' : ''} ` : '';

  const hours = Math.floor((finiteSeconds / 3600) % 24);
  const hoursString = hours || days ? padLeft(`${hours}:`, '0', 3) : '';

  const mins = Math.floor((finiteSeconds / 60) % 60);
  const minString = padLeft(`${mins}:`, '0', 3);

  const secs = Math.floor(finiteSeconds % 60);
  const secsString = padLeft(`${secs}`, '0', 2);

  return daysString + hoursString + minString + secsString;
}

// As much of a size as it takes to compare it: whole megabytes, or one decimal
// where there are few.
export function readableBytes(bytes = 0): string {
  const gigabytes = bytes / 1024 ** 3;
  if (gigabytes >= 1000) return `${(gigabytes / 1024).toFixed(1)} TB`;
  if (gigabytes >= 1) return `${gigabytes.toFixed(1)} GB`;
  const megabytes = gigabytes * 1024;
  return `${megabytes.toFixed(megabytes > 0 && megabytes < 10 ? 1 : 0)} MB`;
}

export function formatUAstring(uaString: string) {
  const { browser, os, platform } = Bowser.parse(uaString);
  const name =
    browser.name === 'Safari' && (platform.type === 'mobile' || platform.type === 'tablet')
      ? 'Mobile Safari'
      : browser.name;
  const browserVersion = browser.version?.split('.')[0];
  const osName = os.name === 'macOS' ? 'Mac OS' : os.name;
  const osVersion = os.versionName || os.version;
  const { model, type } = platform;

  if (uaString === 'libmpv') {
    return 'mpv media player';
  }
  // Fallback to just displaying the raw agent string.
  if (!name || !browserVersion || !osName) {
    return uaString;
  }

  const device = model || (type === 'desktop' ? undefined : type);
  const deviceString = device ? ` (${device})` : '';
  return `${name} ${browserVersion} on ${osName} ${osVersion}
  ${deviceString}`;
}

// formatLinkHostname reduces an absolute URL to its hostname for use as
// compact link text (e.g. "https://github.com/x/y" -> "github.com").
// Falls back to the raw string when it doesn't parse, so a malformed
// value still renders something clickable rather than throwing.
export function formatLinkHostname(url: string): string {
  try {
    return new URL(url).hostname;
  } catch {
    return url;
  }
}
