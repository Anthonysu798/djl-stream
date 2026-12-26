import { useState } from 'react';
import { Meta, StoryObj } from '@storybook/nextjs';
import { Field } from '../Field/Field';
import { WordInput, WordInputProps } from './WordInput';

const Example = ({ words, ...rest }: WordInputProps) => {
  const [value, setValue] = useState(words);
  return (
    <div style={{ maxWidth: '28rem' }}>
      <Field label="Tags">
        {control => <WordInput {...rest} {...control} words={value} onChange={setValue} />}
      </Field>
    </div>
  );
};

const meta = {
  title: 'DJL Stream/Platform/Creator/Word input',
  component: WordInput,
  render: args => <Example {...args} />,
  args: { id: 'words', words: [], maxWords: 5, maxLength: 25, onChange: () => undefined },
} satisfies Meta<typeof WordInput>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Empty: Story = {};

export const Full: Story = {
  args: { words: ['vinyl', 'deep house', 'request', 'late night', 'chill'] },
};

export const Many: Story = {
  args: {
    maxWords: 500,
    words: Array.from({ length: 120 }, (_, index) => `blocked word ${index + 1}`),
  },
};
