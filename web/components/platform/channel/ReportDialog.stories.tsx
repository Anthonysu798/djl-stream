import { Meta, StoryObj } from '@storybook/nextjs';
import { useSetAtom } from 'jotai';
import { useEffect } from 'react';
import { ChatMessage } from '../../../interfaces/chat-message.model';
import { PlatformSession } from '../../../interfaces/platform';
import { sessionAtom } from '../session';
import { ReportDialog, ReportDialogProps } from './ReportDialog';

type StoryArgs = ReportDialogProps & { isGuest?: boolean };

const Dialog = ({ isGuest, ...props }: StoryArgs) => {
  const setSession = useSetAtom(sessionAtom);
  useEffect(() => {
    const account = { username: 'hana' } as PlatformSession['account'];
    setSession({ isLive: false, account: isGuest ? undefined : account });
    return () => setSession(null);
  }, [isGuest]);
  // eslint-disable-next-line react/jsx-props-no-spreading
  return <ReportDialog {...props} />;
};

const meta = {
  title: 'DJL Stream/Platform/Channel/Report',
  component: Dialog,
  args: { handle: 'nightowl', name: 'nightowl', open: true, onClose: () => undefined },
} satisfies Meta<typeof Dialog>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Channel: Story = {};

export const Message: Story = {
  args: {
    name: 'vic',
    message: { id: 'm1', body: '<p>Nobody wants you here.</p>' } as ChatMessage,
  },
};

export const Guest: Story = { args: { isGuest: true } };
