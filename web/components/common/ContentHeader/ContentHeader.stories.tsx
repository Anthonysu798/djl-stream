import { Meta } from '@storybook/nextjs';
import { ContentHeader } from './ContentHeader';

const meta = {
  title: 'DJL Stream/Components/Content Header',
  component: ContentHeader,
  parameters: {},
} satisfies Meta<typeof ContentHeader>;

export default meta;

export const Example = {
  args: {
    name: 'My Awesome DJL Stream Stream',
    summary: 'A calvacade of glorious sights and sounds',
    tags: ['word', 'tag with spaces', 'music'],
    logo: '/img/djl-mark-on-dark.png',
    links: [
      {
        platform: 'github',
        url: 'https://github.com/Anthonysu798/djl-stream',
        icon: '/img/platformlogos/github.svg',
      },
      {
        platform: 'Documentation',
        url: 'https://github.com/Anthonysu798/djl-stream',
        icon: '/img/platformlogos/link.svg',
      },
      {
        platform: 'mastodon',
        url: 'https://mastodon.example.com/users/nightshift',
        icon: '/img/platformlogos/mastodon.svg',
      },
    ],
  },
};

export const LongContent = {
  args: {
    name: 'My Awesome DJL Stream Stream, streaming the best of streams and some lorem ipsum too',
    summary:
      'A calvacade of glorious sights and sounds. Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua.',
    tags: [
      'word',
      'tag with spaces',
      'music',
      'more tags',
      'a bunch',
      'keep going',
      'and more',
      'just a few more',
      'video games',
      'things',
      'stuff',
      'ok some more',
      'this should do it',
    ],
    logo: '/img/djl-mark-on-dark.png',
    links: [
      {
        platform: 'github',
        url: 'https://github.com/Anthonysu798/djl-stream',
        icon: '/img/platformlogos/github.svg',
      },
      {
        platform: 'Documentation',
        url: 'https://github.com/Anthonysu798/djl-stream',
        icon: '/img/platformlogos/link.svg',
      },
      {
        platform: 'mastodon',
        url: 'https://mastodon.example.com/users/nightshift',
        icon: '/img/platformlogos/mastodon.svg',
      },
    ],
  },
};
