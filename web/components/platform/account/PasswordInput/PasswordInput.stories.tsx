import { useState } from 'react';
import { Meta, StoryObj } from '@storybook/nextjs';
import { PasswordInput } from './PasswordInput';

const Example = ({ start = '', isNew = true }: { start?: string; isNew?: boolean }) => {
  const [value, setValue] = useState(start);
  return (
    <div style={{ maxWidth: 400 }}>
      <PasswordInput
        label="Password"
        value={value}
        onChange={setValue}
        rateAgainst={isNew ? ['nightowl_dj'] : undefined}
      />
    </div>
  );
};

const meta = {
  title: 'DJL Stream/Platform/Password input',
  component: Example,
} satisfies Meta<typeof Example>;

export default meta;
type Story = StoryObj<typeof meta>;

export const New: Story = {};

export const Weak: Story = { args: { start: 'nightowl_dj' } };

export const Strong: Story = { args: { start: 'lamp-over-the-decks' } };

export const Known: Story = { args: { isNew: false } };
