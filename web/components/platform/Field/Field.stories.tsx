import { Meta, StoryObj } from '@storybook/nextjs';
import { Field, TextInput } from './Field';

const meta = {
  title: 'DJL Stream/Platform/Field',
  component: Field,
  args: {
    label: 'Username',
    hint: 'Use 3 to 25 letters, numbers or underscores.',
    children: control => <TextInput {...control} defaultValue="nightowl" />,
  },
  decorators: [
    Story => (
      <div style={{ maxWidth: 400 }}>
        <Story />
      </div>
    ),
  ],
} satisfies Meta<typeof Field>;

export default meta;
type Story = StoryObj<typeof meta>;

export const WithHint: Story = {};

export const WithError: Story = { args: { error: 'Somebody already has this username.' } };

export const WithPrefix: Story = {
  args: { children: control => <TextInput {...control} prefix="djl.stream/" /> },
};
