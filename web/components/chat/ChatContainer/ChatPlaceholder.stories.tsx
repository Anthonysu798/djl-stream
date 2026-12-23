import { Meta, StoryObj } from '@storybook/nextjs';
import { ChatPlaceholder } from './ChatPlaceholder';

const meta = {
  title: 'DJL Stream/Chat/Empty states',
  component: ChatPlaceholder,
  decorators: [
    Story => (
      <div style={{ position: 'relative', width: 340, height: 520 }}>
        <Story />
      </div>
    ),
  ],
} satisfies Meta<typeof ChatPlaceholder>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Empty: Story = { args: { state: 'empty' } };
export const EmptyReadonly: Story = { args: { state: 'emptyReadonly' } };
export const Connecting: Story = { args: { state: 'connecting' } };
export const Offline: Story = { args: { state: 'offline' } };
export const Disabled: Story = { args: { state: 'disabled' } };
