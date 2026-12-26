// The sites that have a name of their own in the pictures of
// public/img/platformlogos.
const PLATFORMS: Record<string, string> = {
  'bandcamp.com': 'bandcamp',
  'bsky.app': 'bluesky',
  'discord.com': 'discord',
  'discord.gg': 'discord',
  'facebook.com': 'facebook',
  'github.com': 'github',
  'instagram.com': 'instagram',
  'ko-fi.com': 'ko-fi',
  'linkedin.com': 'linkedin',
  'mastodon.social': 'mastodon',
  'patreon.com': 'patreon',
  'snapchat.com': 'snapchat',
  'soundcloud.com': 'soundcloud',
  'spotify.com': 'spotify',
  'steamcommunity.com': 'steam',
  'tiktok.com': 'tiktok',
  'tumblr.com': 'tumblr',
  'twitch.tv': 'twitch',
  'twitter.com': 'twitter',
  'x.com': 'twitter',
  'youtu.be': 'youtube',
  'youtube.com': 'youtube',
};

const MAX_PLATFORM = 40;
const MAX_ADDRESS = 300;

// Reads what somebody typed as the address of a page. People leave the
// "https://" out. Null when it is not an address.
export const parseLink = (typed: string): { platform: string; url: string } | null => {
  const text = typed.trim();
  let url: URL;
  try {
    url = new URL(/^[a-z][a-z\d+.-]*:/i.test(text) ? text : `https://${text}`);
  } catch {
    return null;
  }
  const isPage = url.protocol === 'https:' || url.protocol === 'http:';
  if (!isPage || !url.hostname.includes('.') || url.username || url.password) return null;
  if (url.href.length > MAX_ADDRESS) return null;

  const host = url.hostname.replace(/^www\./, '');
  const known = Object.keys(PLATFORMS).find(site => host === site || host.endsWith(`.${site}`));
  return { platform: known ? PLATFORMS[known] : host.slice(0, MAX_PLATFORM), url: url.href };
};
