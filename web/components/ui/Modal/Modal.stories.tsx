import { useState } from 'react';
import { StoryFn, Meta } from '@storybook/nextjs';
import { Button } from 'antd';
import { Modal } from './Modal';

const meta = {
  title: 'DJL Stream/Modals/Dialog shell',
  component: Modal,
  parameters: {
    docs: {
      description: {
        component: `The shell every dialog uses: header, scrolling body and an optional footer that stays in view. On phones it is a sheet that can be dragged away. Pass content nodes, or a URL to show a page in a frame.`,
      },
    },
  },
} satisfies Meta<typeof Modal>;

export default meta;

const Template: StoryFn<typeof Modal> = args => {
  const { children } = args;
  const [open, setOpen] = useState(true);
  return (
    <>
      <Button onClick={() => setOpen(true)}>Open dialog</Button>
      <Modal {...args} open={open} handleCancel={() => setOpen(false)}>
        {children}
      </Modal>
    </>
  );
};

export const Example = {
  render: Template,

  args: {
    title: 'Leave the show?',
    children: <p>Chat stays open in the other window.</p>,
  },
};

export const WithFooter = {
  render: Template,

  args: {
    title: 'Tonight in this room',
    children: Array.from({ length: 24 }, (_, i) => (
      // eslint-disable-next-line react/no-array-index-key
      <p key={i}>The body scrolls while the header and the actions stay where they are.</p>
    )),
    footer: (
      <>
        <Button>Not now</Button>
        <Button type="primary">Save my place</Button>
      </>
    ),
  },
};

export const UrlExample = {
  render: Template,

  args: {
    title: 'A page in a frame',
    url: 'https://example.com',
  },
};
