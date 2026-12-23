import { StoryFn, Meta } from '@storybook/nextjs';
import { Button } from 'antd';
import { EmptyState, PageHeader, Panel } from './AdminPage';

const meta = {
  title: 'DJL Stream/Admin/Page building blocks',
  parameters: {},
} satisfies Meta;

export default meta;

const Template: StoryFn = () => (
  <>
    <PageHeader
      title="Access tokens"
      description="Tokens let other software act on this server."
      actions={<Button type="primary">Create token</Button>}
    />
    <Panel title="Tokens" description="Revoke any token you no longer use.">
      <EmptyState title="No tokens yet" action={<Button>Create token</Button>}>
        Create one to connect a chat bot or an automation.
      </EmptyState>
    </Panel>
  </>
);

export const Page = {
  render: Template,
};
