import { Meta, StoryObj } from '@storybook/nextjs';
import translation from '../../../../i18n/en/translation.json';
import { CategoryTiles } from './CategoryTiles';

const seeded = Object.entries(translation.Platform.Discover.Categories).map(
  ([slug, name], index) => ({
    slug,
    name,
    channels: 1,
    viewers: 4000 - index * 250,
  }),
);

const meta = {
  title: 'DJL Stream/Platform/Category tiles',
  component: CategoryTiles,
} satisfies Meta<typeof CategoryTiles>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Seeded: Story = { args: { categories: seeded } };

export const Row: Story = { args: { categories: seeded.slice(0, 8), row: true } };

// Their pictures follow from the address.
export const AddedByAnOperator: Story = {
  args: {
    categories: ['chess', 'retro-club', 'gardening', 'film-club', 'news'].map(slug => ({
      slug,
      name: slug,
      channels: 0,
      viewers: 0,
    })),
  },
};
