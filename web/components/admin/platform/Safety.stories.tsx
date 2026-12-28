import { Meta, StoryObj } from '@storybook/nextjs';
import { AdminFixture } from '../shell/AdminFixture';
import { BlockDialog } from './BlockDialog';
import { HandleReportDialog } from './HandleReportDialog';
import { KeepLongerDialog } from './KeepLongerDialog';
import { RecordDialog } from './RecordDialog';

const meta = {
  title: 'DJL Stream/Admin/Safety of the site',
  decorators: [
    Story => (
      <AdminFixture>
        <Story />
      </AdminFixture>
    ),
  ],
} satisfies Meta;

export default meta;
type Story = StoryObj<typeof meta>;

const nothing = () => undefined;

export const KeepARecord: Story = {
  render: () => <RecordDialog name="mara_paints" onClose={nothing} onKeep={async () => false} />,
};

export const KeepItForLonger: Story = {
  render: () => (
    <KeepLongerDialog
      record={{
        id: 'x1',
        username: 'mara_paints',
        kind: 'safety',
        cause: 'suspended',
        note: 'Spam',
        createdAt: '2026-12-01T10:00:00Z',
        keepUntil: '2026-12-31T10:00:00Z',
      }}
      onClose={nothing}
      onKeep={async () => false}
    />
  ),
};

export const HandleAReport: Story = {
  render: () => <HandleReportDialog onClose={nothing} onHandle={async () => false} />,
};

export const Block: Story = {
  render: () => (
    <BlockDialog onClose={nothing} onBlock={async () => 'This is on the list already.'} />
  ),
};
