import { useState } from 'react';
import { Meta, StoryObj } from '@storybook/nextjs';
import { CodeInput } from './CodeInput';

const Example = ({ start = '', isWrong = false }: { start?: string; isWrong?: boolean }) => {
  const [value, setValue] = useState(start);
  return (
    <CodeInput
      aria-label="Code"
      aria-invalid={isWrong || undefined}
      value={value}
      onChange={setValue}
    />
  );
};

const meta = {
  title: 'DJL Stream/Platform/Code input',
  component: Example,
} satisfies Meta<typeof Example>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Empty: Story = {};

export const HalfFilled: Story = { args: { start: '481' } };

export const Wrong: Story = { args: { start: '481516', isWrong: true } };
