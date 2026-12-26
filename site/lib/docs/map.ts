// Which parts of the README and the guide make which page. The words stay in
// those two files: only titles, descriptions and short introductions live here.
export type Part = {
  file: 'README.md' | 'docs/guide.md';
  heading: string;
  // Leave the heading out, because the title of the page already says it.
  bare?: boolean;
  // Show the section under another heading.
  title?: string;
  // Take only the paragraphs that contain this text.
  only?: string;
  // Make headings of paragraphs that begin with a bold sentence.
  leads?: boolean;
  // Words that make sense in the file but not on the page.
  replace?: [from: string, to: string];
};

export type PageEntry = {
  slug: string;
  label: string;
  title: string;
  h1?: string;
  description: string;
  intro?: string;
  // Words people may search for that the page doesn't use.
  keywords?: string;
  parts: Part[];
};

const guide = (heading: string, options: Partial<Part> = {}): Part => ({
  file: 'docs/guide.md',
  heading,
  ...options,
});

export const index = {
  title: 'Documentation for your own live streaming server',
  h1: 'Documentation',
  description:
    'How to install DJL Stream, connect OBS to your own RTMP server, stream to a private audience, record your shows, and set up HTTPS, chat and backups.',
};

export const groups: { title: string; pages: PageEntry[] }[] = [
  {
    title: 'Get started',
    pages: [
      {
        slug: 'install',
        label: 'Install',
        title: 'Install a live streaming server on Linux, macOS or Docker',
        description:
          'Download one program or run the container to get your own live streaming server. For Linux, macOS, Docker and Raspberry Pi, with the first settings to change.',
        intro:
          'DJL Stream is one program that takes your video over RTMP and serves a page with a player and chat. There are downloads for Linux PCs and servers, the Raspberry Pi and macOS, and a container image for Docker.',
        keywords: 'setup download raspberry pi streaming server windows wsl',
        parts: [
          { file: 'README.md', heading: 'Run it', bare: true },
          guide('Quick start', {
            title: 'Set up your server',
            replace: [
              'as described in the [README](../README.md#run-it)',
              '[as described above](../README.md#download)',
            ],
          }),
        ],
      },
      {
        slug: 'obs',
        label: 'Go live from OBS',
        title: 'Stream from OBS to your own RTMP server',
        description:
          'Connect OBS to your own RTMP server: the address, the stream key and the settings to use, how to end the stream, and what happens when the connection drops.',
        intro:
          'DJL Stream is an RTMP server for OBS and similar software. OBS needs two things from it, the address of the server and a stream key.',
        keywords: 'obs rtmp server stream key broadcast encoder stop reconnect disconnect silent',
        parts: [guide('Going live', { bare: true })],
      },
      {
        slug: 'https',
        label: 'HTTPS',
        title: 'Put your live stream behind HTTPS',
        description:
          'Serve your live stream over HTTPS with Caddy or another reverse proxy: a complete configuration, what to pass on, and why port 1935 stays open.',
        keywords: 'ssl tls certificate domain nginx reverse proxy',
        parts: [guide('HTTPS', { bare: true })],
      },
    ],
  },
  {
    title: 'Video',
    pages: [
      {
        slug: 'video',
        label: 'Quality and latency',
        title: 'Choose video quality, latency and codecs for your stream',
        h1: 'Choose video quality, latency and codecs',
        description:
          'Pick outputs, bitrate, frame rate, latency and a codec for your live stream, and learn what each choice costs in processing power.',
        keywords: 'bitrate resolution fps delay gpu cpu transcoding',
        parts: [guide('Video', { bare: true })],
      },
      {
        slug: 'recordings',
        label: 'Recordings',
        title: 'Record your live streams on your own server',
        description:
          'Keep your live streams as MP4 files on the disk of your own server: how to turn recording on, how much space it takes, and what happens when the disk is full.',
        keywords: 'recording record archive vod replay save download mp4 file disk space',
        parts: [guide('Recordings', { bare: true })],
      },
      {
        slug: 'storage',
        label: 'S3 storage',
        title: 'Serve live video from S3-compatible storage',
        description:
          'Move live video to S3-compatible storage when many viewers use up the bandwidth of your server: the bucket, public access, CORS and keys.',
        keywords: 'cdn bucket object storage aws',
        parts: [guide('Storage', { bare: true })],
      },
    ],
  },
  {
    title: 'Page and audience',
    pages: [
      {
        slug: 'platform',
        label: 'Run a platform',
        title: 'Run your own streaming platform with many channels',
        description:
          'Let people sign up and stream on your server: what to set up first, email, how many channels can be live, protection from bots, moderation and legal pages.',
        keywords:
          'multi user accounts sign up channels creators twitch kick alternative moderation smtp',
        parts: [guide('Running a platform', { bare: true })],
      },
      {
        slug: 'private-stream',
        label: 'Private streams',
        title: 'Private live streaming with a password',
        description:
          'Stream privately from your own server: set one password for everyone you invite, share a guest link, and see what stays open to people without it.',
        keywords:
          'private live streaming password protected unlisted invite only family class guest link',
        parts: [guide('Private stream', { bare: true })],
      },
      {
        slug: 'customize',
        label: 'Page, chat and emoji',
        title: 'Customize your stream page, chat and emoji',
        description:
          'Change the name, content and colors of your stream page, set rules for chat, time people out, block words, choose moderators and upload custom emoji.',
        intro:
          'Change what your page says, how it looks, how chat works and which emoji people can use.',
        keywords: 'theme branding design css moderation mute ban filter banned words',
        parts: [guide('Your channel'), guide('Chat'), guide('Custom emoji')],
      },
      {
        slug: 'embed',
        label: 'Embed on a website',
        title: 'Embed a live stream and chat on your website',
        description:
          'Embed your live stream or its chat on any website with an iframe, use the chat as an overlay, and open the stream in a player such as VLC.',
        keywords: 'iframe overlay wordpress hls m3u8',
        parts: [
          guide('Embedding a stream', { bare: true }),
          guide('Viewers', { only: 'hls/stream.m3u8', title: 'Open the stream in another player' }),
        ],
      },
      {
        slug: 'notifications',
        label: 'Notifications and Mastodon',
        title: 'Go-live notifications and Mastodon followers',
        description:
          'Tell people when you go live with browser notifications, a Discord message, or a post to followers on Mastodon and the rest of the Fediverse.',
        intro:
          'People can hear that you are live in their browser, in a Discord channel, or on Mastodon and other Fediverse servers.',
        keywords: 'push alerts activitypub federation',
        parts: [guide('Notifications'), guide('Fediverse')],
      },
      {
        slug: 'viewers',
        label: 'Viewers',
        title: 'See who is watching your live stream',
        description:
          'Follow how many people watch your live stream now and over time, and add a free GeoLite2 database to see which countries they are in.',
        keywords: 'analytics statistics location geoip',
        parts: [guide('Viewers', { bare: true })],
      },
    ],
  },
  {
    title: 'Extend and maintain',
    pages: [
      {
        slug: 'integrations',
        label: 'Plugins and API',
        title: 'Add plugins, webhooks and API access to your stream',
        h1: 'Plugins, webhooks and the API',
        description:
          'Install plugins, add buttons to your page, send webhooks when a stream starts, and let other software use the DJL Stream API with an access token.',
        intro: 'Add features with plugins, or connect other software to your server.',
        keywords: 'bot developer rest openapi',
        parts: [guide('Plugins'), guide('Integrations')],
      },
      {
        slug: 'backups',
        label: 'Backups and upgrades',
        title: 'Back up, restore and upgrade your server',
        description:
          'Where DJL Stream keeps its data, how to back it up, how to restore the hourly database copy, and how to upgrade to a new version.',
        keywords: 'update migrate move database',
        parts: [guide('Backups and upgrades', { bare: true })],
      },
      {
        slug: 'troubleshooting',
        label: 'Troubleshooting',
        title: 'Troubleshoot your live streaming server',
        h1: 'Troubleshooting',
        description:
          'What the warnings in the admin mean, and what to check when the server does not start, OBS cannot connect, the video buffers or the page says offline.',
        intro: 'What to check when something about starting, streaming or watching goes wrong.',
        keywords: 'error problem fix broken lag warning reset forgot password',
        parts: [guide('Troubleshooting', { bare: true, leads: true })],
      },
    ],
  },
];
