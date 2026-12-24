export type Shot = {
  file: string;
  width: number;
  height: number;
  title: string;
  text: string;
  alt: string;
};

// The version in the pictures. Change it only when they are taken again.
export const takenFrom = '0.5.0';

// Taken with a test stream, made-up people and a script for an audience.
export const shots: Shot[] = [
  {
    file: 'viewer.webp',
    width: 1920,
    height: 1200,
    title: 'Your page',
    text: 'What viewers see while you are live: picture, title, chat, and what you write about yourself.',
    alt: 'The public page of a server called Lamplight Radio. A sunset over hills plays under a Live badge, with chat messages on the right and the name, summary and tags below.',
  },
  {
    file: 'home.webp',
    width: 1920,
    height: 1200,
    title: 'Admin, while live',
    text: 'The latest still, who is watching, how playback goes, and a button that ends the stream.',
    alt: 'The overview in the admin during a stream, with a still of the video, the number of people watching and the state of the stream.',
  },
  {
    file: 'recordings.webp',
    width: 1920,
    height: 1200,
    title: 'Recordings',
    text: 'Turn them on, see how much space is left, and download or delete what you have kept.',
    alt: 'The recordings page in the admin, with a switch to record streams, the space left on the disk and a list of four recordings, one of them still running.',
  },
  {
    file: 'health.webp',
    width: 1920,
    height: 1200,
    title: 'Stream health',
    text: 'Reports from the players of your viewers, with a line that says what to do about each chart.',
    alt: 'The stream health page with charts of viewer connection speed and segment download time over the last minutes.',
  },
  {
    file: 'phone.webp',
    width: 780,
    height: 1688,
    title: 'On a phone',
    text: 'The same page on a small screen. Nothing to install.',
    alt: 'The public page on a phone, with the video at the top and the title and chat below it.',
  },
  {
    file: 'appearance.webp',
    width: 1920,
    height: 1200,
    title: 'Appearance',
    text: 'Change colors and corners next to a preview. Nothing is public until you save.',
    alt: 'The appearance settings with color fields for the page and a preview beside them.',
  },
];
