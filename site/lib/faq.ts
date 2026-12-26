// Every answer comes from README.md or docs/guide.md. Change it there first.
export type Question = {
  question: string;
  answer: string;
  // The page of the documentation that says more.
  more: { label: string; href: string };
};

export const faq: Question[] = [
  {
    question: 'What is DJL Stream?',
    answer:
      'It is a live streaming platform you run yourself. People sign up on your site, get a channel under their username and stream on it with their broadcasting software. One program takes the video, converts it and serves the pages, the players and the chats. You manage it from an admin on the same server. The source is open under the MIT license.',
    more: { label: 'Read the documentation', href: '/docs/' },
  },
  {
    question: 'Can other people stream on my server?',
    answer:
      'Yes. Whoever signs up gets a channel with a stream key, a chat, followers and a dashboard. You set how many channels can be live at once, 10 at first, and can suspend an account when something is wrong. If the server is only for you, turn off sign-up in the admin. Before you let strangers in, fill in who runs the site and have a lawyer look at the legal pages.',
    more: { label: 'Run a platform', href: '/docs/platform/' },
  },
  {
    question: 'How do I install it?',
    answer:
      'Download the archive for your system, unpack it into a directory of its own and start the program. It needs ffmpeg on your system. The container image already includes ffmpeg, so there one command is enough. The first start makes up an admin password and a stream key and prints them once, so save both.',
    more: { label: 'Install it', href: '/docs/install/' },
  },
  {
    question: 'Does it work with OBS?',
    answer:
      'Yes, and with any other software that can stream to a custom RTMP server. In OBS, choose Custom as the service, enter the address of your server and paste a stream key from the admin. Your channel switches to the live video after a few seconds. People who sign up find the address and their key in their dashboard. Use H.264 video, AAC audio and a keyframe interval of 2 seconds.',
    more: { label: 'Set up OBS', href: '/docs/obs/' },
  },
  {
    question: 'Which systems does it run on?',
    answer:
      'There are downloads for Linux on regular PCs and servers, on 64-bit ARM such as the Raspberry Pi, and on 32-bit machines. For macOS there are versions for Apple silicon and Intel. The container image is another way to run it. Windows is not supported directly, but the server runs there under WSL2.',
    more: { label: 'See the downloads', href: '/docs/install/' },
  },
  {
    question: 'How powerful does the server have to be?',
    answer:
      'That depends on how many video qualities you offer and how many channels are live, because each quality of each channel is encoded separately. Start with a single quality in the middle, such as 720p at 2500 kbps, and a low limit for channels. Raise them once you know that the server keeps up. 60 frames per second takes roughly twice the work of 30.',
    more: { label: 'Choose video settings', href: '/docs/video/' },
  },
  {
    question: 'How many people can watch?',
    answer:
      'That depends mostly on your connection. The server sends the video to every viewer itself, so bandwidth usually runs out before anything else. When that happens you can keep the live video on S3-compatible storage, and players fetch it from there. Try that before a show, because a wrong setting can stop playback.',
    more: { label: 'Use S3 storage', href: '/docs/storage/' },
  },
  {
    question: 'Can I stream to a private audience?',
    answer:
      'Yes, on your own channel. Set one password, and visitors have to enter it before they get the channel, its video or its chat. Or send a guest link, which opens it without the password until you replace it. The rest of the site stays open. Use HTTPS, so that nobody on the way can read along, and keep the video on your own server: files on S3-compatible storage are not protected.',
    more: { label: 'Set up a private stream', href: '/docs/private-stream/' },
  },
  {
    question: 'Does it record my streams?',
    answer:
      'Yes, if you turn it on. The server then keeps every stream of your own channel as an MP4 on its disk, in the quality your software sends. At 6000 kbps that takes about 2.7 GB an hour. Only you can list and download the files, in the admin. There are no replays, and the channels of other people are never recorded.',
    more: { label: 'Read about recordings', href: '/docs/recordings/' },
  },
  {
    question: 'How do I get HTTPS?',
    answer:
      'Put a web server that handles certificates in front of DJL Stream, which speaks plain HTTP. With Caddy that takes three lines of configuration. Then enter your https:// address as the server URL in the admin. The port for incoming video, 1935, is not HTTP and has to be reachable directly.',
    more: { label: 'Set up HTTPS', href: '/docs/https/' },
  },
  {
    question: 'Can I put the stream on my own website?',
    answer:
      'Yes. The player and the chat each have an address you can use in an iframe, so your stream can sit inside a blog post or a page you already have. There is also a version of the chat without a place to write, which works well as an overlay in your broadcast.',
    more: { label: 'Embed the player or chat', href: '/docs/embed/' },
  },
  {
    question: 'Can people follow me from Mastodon?',
    answer:
      'Yes. Turn on the social features, and people on Mastodon and other Fediverse servers can follow your own channel from the account they already have. They get a post when you go live. You need HTTPS and a server address that you will not change later, because followers are lost if it does.',
    more: { label: 'Set up the Fediverse', href: '/docs/notifications/' },
  },
];
