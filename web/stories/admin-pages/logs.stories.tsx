import { Meta, StoryObj } from '@storybook/nextjs';
import { http, HttpResponse } from 'msw';
import Logs from '../../pages/admin/logs';

// Render smoke for the admin Logs page. The story feeds a few entries
// through msw so the levels, counts and rows are visible.
const logs = [
  {
    level: 'info',
    time: '2026-07-01T18:00:00Z',
    message: 'DJL Stream v0.4.0 started. Web server is listening on port 8080.',
  },
  {
    level: 'warning',
    time: '2026-07-01T18:05:12Z',
    message: 'The stream is using a video codec that some devices may not support.',
  },
  {
    level: 'error',
    time: '2026-07-01T18:07:45Z',
    message: 'Unable to connect to the directory at https://directory.example.com.',
  },
];

const meta = {
  title: 'DJL Stream/Admin/Pages/Logs',
  component: Logs,
  parameters: {
    msw: {
      handlers: [http.get('*/api/admin/logs', () => HttpResponse.json(logs))],
    },
  },
} satisfies Meta<typeof Logs>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
