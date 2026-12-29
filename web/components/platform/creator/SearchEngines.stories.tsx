import { Meta, StoryObj } from '@storybook/nextjs';
import { SearchEngines } from './SearchEngines';

const details = { title: 'Night four', categorySlug: '', language: 'en', tags: [], mature: false };

const meta = {
  title: 'DJL Stream/Platform/Creator/Search engines',
  component: SearchEngines,
  args: { details: { ...details, searchEngines: false }, onSaved: () => undefined },
} satisfies Meta<typeof SearchEngines>;

export default meta;

type Story = StoryObj<typeof meta>;

export const NewChannel: Story = {};

export const Shown: Story = { args: { details: { ...details, searchEngines: true } } };
