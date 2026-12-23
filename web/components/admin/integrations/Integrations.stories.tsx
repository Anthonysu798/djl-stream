import { Meta, StoryObj } from '@storybook/nextjs';
import { ActionDialog } from './ActionDialog';
import { TokenDialog } from './TokenDialog';
import { WebhookDialog } from './WebhookDialog';

const meta = {
  title: 'DJL Stream/Admin/Integrations',
} satisfies Meta;

export default meta;
type Story = StoryObj;

const noop = () => {};

export const NewToken: Story = {
  render: () => <TokenDialog open onClose={noop} onCreate={async () => 'example-token-not-real'} />,
};

export const NewWebhook: Story = {
  render: () => (
    <WebhookDialog
      open
      federated
      makeSecret={() => 'example-secret-not-real'}
      onClose={noop}
      onCreate={async () => {}}
    />
  ),
};

export const NewAction: Story = {
  render: () => <ActionDialog open onClose={noop} onSave={async () => undefined} />,
};

export const EditAction: Story = {
  render: () => (
    <ActionDialog
      open
      onClose={noop}
      onSave={async () => 'The server could not save this.'}
      action={{
        title: 'Support the show',
        description: 'Keeps the lights on',
        url: 'https://example.com/support',
        color: '#2a6f4e',
      }}
    />
  ),
};
