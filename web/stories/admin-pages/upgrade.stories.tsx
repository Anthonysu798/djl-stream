import { Meta, StoryObj } from '@storybook/nextjs';
import { http, HttpResponse } from 'msw';
import Upgrade from '../../pages/admin/upgrade';

// Render smoke for the admin Upgrade page: a story that throws fails the
// Storybook build, catching page-level breakage on every PR. Renders with
// default (empty) server config context, no backend.
const meta = {
  title: 'DJL Stream/Admin/Pages/Upgrade',
  component: Upgrade,
} satisfies Meta<typeof Upgrade>;

export default meta;
type Story = StoryObj<typeof meta>;

const answer = (release: object) => ({
  msw: {
    handlers: [
      http.get('https://api.github.com/repos/*/releases/latest', () => HttpResponse.json(release)),
    ],
  },
});

export const Default: Story = { parameters: answer({}) };

export const WithRelease: Story = {
  parameters: answer({
    html_url: 'https://example.com/release',
    name: 'DJL Stream 1.2.0',
    tag_name: 'v1.2.0',
    created_at: '2026-07-01T12:00:00Z',
    body: '- Chat keeps your place when you scroll',
    assets: [
      {
        id: 1,
        name: 'djl-stream-1.2.0-linux-64bit.zip',
        size: 48000000,
        browser_download_url: 'https://example.com/linux.zip',
      },
    ],
  }),
};
