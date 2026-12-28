import { ReactNode } from 'react';
import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { AnnouncementsPage } from '../components/admin/platform/AnnouncementsPage';
import { ToastStack, ToastStackProvider } from '../components/arc/toast-stack/toast-stack';
import { SiteNotice } from '../components/platform/Shell/SiteNotice';
import { Announcement, AnnouncementList } from '../interfaces/platform';

jest.mock('next/router', () => ({ useRouter: () => ({ pathname: '/admin/platform' }) }));
jest.mock('../components/ui/Loader/Loader', () => ({ Loader: () => null }));

const PATH = '/admin/platform/announcements';

const list: AnnouncementList = {
  audience: { active: 120, suspended: 3, unconfirmed: 2 },
  emailEnabled: true,
  announcements: [],
};
const announcement: Announcement = {
  id: 'A1',
  subject: 'New terms',
  body: 'They change.',
  includeSuspended: false,
  perHour: 60,
  perDay: 50,
  isOver: false,
  state: 'sending',
  problem: '',
  createdAt: '2026-12-28T00:00:00Z',
  waiting: 90,
  sent: 28,
  failed: 1,
  unsure: 1,
  failures: [
    { username: 'mara', reason: 'the SMTP server answered 550: no', unsure: false },
    { username: 'theo', reason: 'it may have arrived', unsure: true },
  ],
};

type Answers = Record<string, (body: any) => { status?: number; body?: unknown }>;

const serve = (answers: Answers) => {
  const requests: { name: string; body: any }[] = [];
  const all: Answers = {
    [`GET ${PATH}`]: () => ({ body: list }),
    'GET /admin/platform/notice': () => ({ body: { text: '', linkUrl: '' } }),
    ...answers,
  };
  global.fetch = jest.fn(async (url: string, options: RequestInit = {}) => {
    const name = `${options.method ?? 'GET'} ${String(url).replace(/^\/api/, '')}`;
    const body = options.body ? JSON.parse(options.body as string) : undefined;
    requests.push({ name, body });
    const { status = 200, body: result } = all[name](body);
    return { ok: status < 400, status, json: async () => result } as Response;
  }) as unknown as typeof fetch;
  return requests;
};

const show = (page: ReactNode) =>
  render(
    <ToastStackProvider>
      {page}
      <ToastStack />
    </ToastStackProvider>,
  );
const type = (label: string, value: string) =>
  fireEvent.change(screen.getByLabelText(label), { target: { value } });

describe('writing to everybody', () => {
  it('takes a test of the same text and a confirmation with the number of people', async () => {
    let current = list;
    const requests = serve({
      [`GET ${PATH}`]: () => ({ body: current }),
      [`POST ${PATH}/test`]: () => ({ status: 204 }),
      [`POST ${PATH}`]: () => {
        current = { ...list, announcements: [announcement] };
        return { status: 201, body: announcement };
      },
    });
    show(<AnnouncementsPage />);
    const send = await screen.findByRole('button', { name: 'Send to everybody' });
    expect(screen.getByText('123 people get it, which takes about 3 days.')).toBeTruthy();
    type('Emails a day at most', '1000');
    fireEvent.blur(screen.getByLabelText('Emails a day at most'));
    expect(await screen.findByText('123 people get it, which takes about 3 hours.')).toBeTruthy();
    expect(screen.getByText(/^2 accounts have no confirmed address/)).toBeTruthy();
    expect(send).toBeDisabled();

    type('Subject', 'New terms');
    fireEvent.change(document.querySelector('textarea'), { target: { value: 'They change.' } });
    expect(send).toBeDisabled();
    type('Send a test email to', 'me@example.com');
    fireEvent.click(screen.getByRole('button', { name: 'Send' }));
    await waitFor(() => expect(send).toBeEnabled());

    // What was tested has to be what is sent.
    type('Subject', 'Newer terms');
    expect(send).toBeDisabled();
    type('Subject', 'New terms');
    expect(screen.getByRole('switch')).toBeChecked();
    fireEvent.click(send);
    const dialog = within(await screen.findByRole('dialog'));
    expect(dialog.getAllByText('Write to 123 people?')).not.toHaveLength(0);
    expect(requests.some(({ name }) => name === `POST ${PATH}`)).toBe(false);
    fireEvent.click(dialog.getByRole('button', { name: 'Send to everybody' }));

    expect(await screen.findByText('28 of 120 sent')).toBeTruthy();
    expect(requests.find(({ name }) => name === `POST ${PATH}`).body).toEqual({
      subject: 'New terms',
      body: 'They change.',
      includeSuspended: true,
      perHour: 60,
      perDay: 1000,
    });
    expect(screen.queryByLabelText('Subject')).toBeNull();
  });

  it('shows how far it is, stops, and goes on', async () => {
    let current = announcement;
    const requests = serve({
      [`GET ${PATH}`]: () => ({ body: { ...list, announcements: [current] } }),
      [`POST ${PATH}/A1/stop`]: () => {
        current = { ...current, state: 'stopped', problem: 'daily limit' };
        return { body: current };
      },
      [`POST ${PATH}/A1/resume`]: () => {
        current = { ...current, state: 'sending', problem: '' };
        return { body: current };
      },
    });
    show(<AnnouncementsPage />);
    fireEvent.click(await screen.findByRole('button', { name: 'Stop sending' }));
    expect(await screen.findByText('It stopped by itself: daily limit')).toBeTruthy();
    expect(screen.getByText('1 failed')).toBeTruthy();
    fireEvent.click(screen.getByRole('button', { name: 'Who did not get it' }));
    expect(screen.getByText('mara')).toBeTruthy();
    fireEvent.click(screen.getByRole('button', { name: 'Go on sending' }));
    expect(await screen.findByRole('button', { name: 'Stop sending' })).toBeTruthy();
    expect(requests.find(({ name }) => name.endsWith('/resume')).body).toEqual({
      perHour: 60,
      perDay: 50,
    });
  });

  it('says when it goes on, and that an old one is over', async () => {
    const paused = { ...announcement, pausedUntil: '2030-01-01T00:00:00Z' };
    const old = { ...announcement, id: 'A0', state: 'done' as const, isOver: true, waiting: 0 };
    serve({ [`GET ${PATH}`]: () => ({ body: { ...list, announcements: [paused] } }) });
    const { unmount } = show(<AnnouncementsPage />);
    expect(
      await screen.findByText(/^That was the limit for today. It goes on at .*20/),
    ).toBeTruthy();
    unmount();
    serve({ [`GET ${PATH}`]: () => ({ body: { ...list, announcements: [old] } }) });
    show(<AnnouncementsPage />);
    expect(await screen.findByText('1 failed')).toBeTruthy();
    expect(screen.queryByRole('button', { name: 'Try the failed ones again' })).toBeNull();
  });

  it('needs a mail server', async () => {
    serve({ [`GET ${PATH}`]: () => ({ body: { ...list, emailEnabled: false } }) });
    show(<AnnouncementsPage />);
    expect(await screen.findByText(/can't send email yet/)).toBeTruthy();
    expect(screen.queryByRole('button', { name: 'Send to everybody' })).toBeNull();
  });
});

describe('the notice for the site', () => {
  it('lasts until the end of the chosen day', async () => {
    const requests = serve({ 'PUT /admin/platform/notice': body => ({ body }) });
    show(<AnnouncementsPage />);
    const text = await screen.findByLabelText('Text', { selector: 'input' });
    fireEvent.change(text, { target: { value: 'New terms' } });
    type('Last day', '2030-03-01');
    fireEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('Saved')).toBeTruthy();
    const { body } = requests.find(({ name }) => name.startsWith('PUT'));
    expect(body).toEqual({
      text: 'New terms',
      linkUrl: '',
      until: new Date(2030, 2, 2).toISOString(),
    });
    expect((screen.getByLabelText('Last day') as HTMLInputElement).value).toBe('2030-03-01');
  });

  it('stays closed until it says something else', () => {
    localStorage.clear();
    const first = { id: 'one', text: 'New terms', linkUrl: '/legal/terms/' };
    const { rerender, unmount } = render(<SiteNotice notice={undefined} />);
    expect(document.querySelector('aside')).toBeNull();
    rerender(<SiteNotice notice={first} />);
    expect(screen.getByRole('link', { name: 'Learn more' })).toHaveAttribute(
      'href',
      '/legal/terms/',
    );
    act(() => screen.getByRole('button', { name: 'Close' }).click());
    expect(screen.queryByText('New terms')).toBeNull();
    unmount();

    const again = render(<SiteNotice notice={first} />);
    expect(screen.queryByText('New terms')).toBeNull();
    again.rerender(<SiteNotice notice={{ id: 'two', text: 'Closed on Sunday' }} />);
    expect(screen.getByText('Closed on Sunday')).toBeTruthy();
  });
});
