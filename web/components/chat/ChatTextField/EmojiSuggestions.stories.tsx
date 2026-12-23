import { Meta, StoryObj } from '@storybook/nextjs';
import { EmojiSuggestions } from './EmojiSuggestions';

const image = (fill: string) =>
  `data:image/svg+xml,${encodeURIComponent(
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20"><circle cx="10" cy="10" r="9" fill="${fill}"/></svg>`,
  )}`;

const meta = {
  title: 'DJL Stream/Chat/Emoji suggestions',
  component: EmojiSuggestions,
  decorators: [
    Story => (
      <div style={{ position: 'relative', width: 340, marginTop: 160 }}>
        <Story />
      </div>
    ),
  ],
} satisfies Meta<typeof EmojiSuggestions>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Matches: Story = {
  args: {
    id: 'emoji-suggestions',
    emoji: [
      { name: 'turntable', url: image('#7cbaff') },
      { name: 'turntable-heart', url: image('#f59bd9') },
      { name: 'turntable-party', url: image('#93d672') },
    ],
    active: 0,
    onHover: () => {},
    onSelect: () => {},
  },
};
