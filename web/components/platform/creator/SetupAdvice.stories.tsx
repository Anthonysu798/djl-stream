import { Meta, StoryObj } from '@storybook/nextjs';
import { SetupAdvice } from './SetupAdvice';

const meta = {
  title: 'DJL Stream/Platform/Creator/Setup advice',
  component: SetupAdvice,
  decorators: [
    Story => (
      <div style={{ maxWidth: '19rem' }}>
        <Story />
      </div>
    ),
  ],
} satisfies Meta<typeof SetupAdvice>;

export default meta;

export const Default: StoryObj<typeof meta> = {};
