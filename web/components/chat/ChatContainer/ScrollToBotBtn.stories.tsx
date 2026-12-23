import { useEffect, useState } from 'react';
import { Meta, StoryObj } from '@storybook/nextjs';
import { ScrollToBotBtn } from './ScrollToBotBtn';

const Counting = () => {
  const [unread, setUnread] = useState(0);
  useEffect(() => {
    const timer = setInterval(() => setUnread(count => count + 1), 1500);
    return () => clearInterval(timer);
  }, []);
  return <ScrollToBotBtn unread={unread} onClick={() => setUnread(0)} />;
};

const meta = {
  title: 'DJL Stream/Chat/Jump to latest',
  component: ScrollToBotBtn,
  args: { unread: 0, onClick: () => {} },
  decorators: [
    Story => (
      <div style={{ position: 'relative', width: 340, height: 80 }}>
        <Story />
      </div>
    ),
  ],
} satisfies Meta<typeof ScrollToBotBtn>;

export default meta;
type Story = StoryObj<typeof meta>;

export const NothingNew: Story = {};
export const OneMessage: Story = { args: { unread: 1 } };
export const Rolling: Story = { render: () => <Counting /> };
