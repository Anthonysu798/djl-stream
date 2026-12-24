import { useState } from 'react';
import { Meta, StoryObj } from '@storybook/nextjs';
import { PasswordField, PasswordFieldProps } from './PasswordField';

const Demo = (args: PasswordFieldProps) => {
  const { value: initial } = args;
  const [value, setValue] = useState(initial);
  return (
    <div style={{ maxWidth: '22rem' }}>
      <PasswordField {...args} value={value} onChange={setValue} />
    </div>
  );
};

const meta = {
  title: 'DJL Stream/Components/Password field',
  component: PasswordField,
  render: args => <Demo {...args} />,
  args: { label: 'Password', value: '', capsLockHint: 'Caps Lock is on', onChange: () => {} },
} satisfies Meta<typeof PasswordField>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Empty: Story = {};
export const Wrong: Story = { args: { value: 'let me in', problem: 'That is not the password.' } };
