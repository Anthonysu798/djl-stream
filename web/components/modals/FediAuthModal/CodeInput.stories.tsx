import { useState } from 'react';
import { Meta, StoryObj } from '@storybook/nextjs';
import { CodeInput, CodeInputProps } from './CodeInput';

const Controlled = ({ value: initial, ...props }: CodeInputProps) => {
  const [value, setValue] = useState(initial);
  return (
    <div style={{ maxWidth: 412 }}>
      <CodeInput {...props} value={value} onChange={setValue} />
    </div>
  );
};

const meta = {
  title: 'DJL Stream/Modals/Code input',
  component: CodeInput,
  args: { id: 'code', value: '', onChange: () => {} },
  render: Controlled,
} satisfies Meta<typeof CodeInput>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Empty: Story = {};
export const Partial: Story = { args: { value: 'K7PM' } };
export const Invalid: Story = { args: { value: 'K7PM42XQ', invalid: true } };
