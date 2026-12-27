export type Shot = {
  file: string;
  width: number;
  height: number;
  title: string;
  text: string;
  alt: string;
};

// The version in the pictures. Change it only when they are taken again.
export const takenFrom = '0.6.0';

// Taken with test streams, made-up people and a script for an audience.
export const shots: Shot[] = [
  {
    file: 'start.webp',
    width: 1920,
    height: 1200,
    title: 'The start page',
    text: 'Who is live right now, with the video and the chat of one channel at the top.',
    alt: 'The start page of a site with six live channels. A DJ set plays in the middle with its chat beside it, the channels are listed on the left, and cards of more live channels follow below.',
  },
  {
    file: 'viewer.webp',
    width: 1920,
    height: 1200,
    title: 'A channel',
    text: 'The picture, the chat, and what the creator says about the channel.',
    alt: 'The channel neonmira while it is live. A DJ set plays under colored lights, with the title, the category and a button to follow below it, and a chat on the right.',
  },
  {
    file: 'dashboard.webp',
    width: 1920,
    height: 1200,
    title: 'Creator dashboard',
    text: 'Every creator sees how many people watch, whether the video arrives well, and the chat.',
    alt: 'The dashboard of a creator during a stream, with a still of the video, five people watching, a line that says the video arrives well, the latest followers and the chat.',
  },
  {
    file: 'phone.webp',
    width: 780,
    height: 1688,
    title: 'On a phone',
    text: 'The same channel on a small screen. Nothing to install.',
    alt: 'The channel on a phone, with the video at the top and the title and the chat below it.',
  },
  {
    file: 'accounts.webp',
    width: 1920,
    height: 1200,
    title: 'Accounts, in the admin',
    text: 'Everybody who signed up. Open a channel, suspend an account or restore it.',
    alt: 'The accounts page in the admin, with a search field and a list of accounts that shows who is live, when they joined and buttons to open, suspend or delete each.',
  },
  {
    file: 'recordings.webp',
    width: 1920,
    height: 1200,
    title: 'Recordings of your own channel',
    text: 'Turn them on, see how much space is left, and download or delete what you have kept.',
    alt: 'The recordings page in the admin, with a switch to record streams, the space left on the disk and a recording that is still running.',
  },
];
