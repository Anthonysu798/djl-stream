import { Meta } from '@storybook/nextjs';
import { SocialLinks } from './SocialLinks';

const meta = {
  title: 'DJL Stream/Components/Social links',
  component: SocialLinks,
  parameters: {},
} satisfies Meta<typeof SocialLinks>;

export default meta;

export const Populated = {
  args: {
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

export const Empty = {
  args: {
    links: [],
  },
};
