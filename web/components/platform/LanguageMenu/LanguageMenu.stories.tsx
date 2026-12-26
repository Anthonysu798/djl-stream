import { Meta, StoryObj } from '@storybook/nextjs';
import { ToastStackProvider } from '../../arc/toast-stack/toast-stack';
import { LanguageMenu } from './LanguageMenu';

const meta = {
  title: 'DJL Stream/Platform/Language menu',
  component: LanguageMenu,
  decorators: [
    Story => (
      <ToastStackProvider>
        <div style={{ display: 'flex', justifyContent: 'flex-end', minHeight: 480 }}>
          <Story />
        </div>
      </ToastStackProvider>
    ),
  ],
} satisfies Meta<typeof LanguageMenu>;

export default meta;
type Story = StoryObj<typeof meta>;

export const IconOnly: Story = {};

export const WithName: Story = { args: { showName: true } };

export const AsField: Story = { args: { asField: true } };
