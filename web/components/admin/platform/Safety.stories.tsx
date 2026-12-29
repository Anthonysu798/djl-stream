import { Meta, StoryObj } from '@storybook/nextjs';
import { AdminFixture } from '../shell/AdminFixture';
import { BlockDialog } from './BlockDialog';
import { EnterNoticeDialog } from './EnterNoticeDialog';
import { HandleReportDialog } from './HandleReportDialog';
import { KeepLongerDialog } from './KeepLongerDialog';
import { LetterText } from './LetterText';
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

export const EnterACopyrightNotice: Story = {
  render: () => <EnterNoticeDialog onClose={nothing} onEntered={nothing} />,
};

export const LetterToTheOwner: Story = {
  render: () => (
    <LetterText
      letter={{
        to: 'mara@example.com',
        subject:
          'Somebody says that your stream on DJL Stream used their work / Quelqu’un affirme que son œuvre a été utilisée dans votre diffusion sur DJL Stream',
        body: 'Le texte français se trouve plus bas.\n\nHello mara_paints,\n\nwe got the copyright notice below on 1 December 2026.\n\n----------------------------------------\n\nBonjour mara_paints,\n\nLe 1er décembre 2026, nous avons reçu l’avis de prétendue violation du droit d’auteur reproduit ci-dessous.\n\n----------------------------------------\n\n| Claimant: Rita Rights',
      }}
    />
  ),
};
