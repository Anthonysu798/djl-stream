import { ReactNode } from 'react';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { AccountsPage } from '../components/admin/platform/AccountsPage';
import { CategoriesPage } from '../components/admin/platform/CategoriesPage';
import { ReportsPage } from '../components/admin/platform/ReportsPage';
import { SettingsPage } from '../components/admin/platform/SettingsPage';
import { isSlug, slugOf } from '../components/admin/platform/slugOf';
import { ToastStack, ToastStackProvider } from '../components/arc/toast-stack/toast-stack';
import { PlatformSettings } from '../interfaces/platform';
import { SIGNED_OUT_EVENT } from '../utils/apis';

jest.mock('next/router', () => ({ useRouter: () => ({ pathname: '/admin/platform' }) }));
jest.mock('../components/ui/Loader/Loader', () => ({ Loader: () => null }));

const ADMIN = '/admin/platform';

type Answer = { status?: number; body?: unknown };

// Answers requests by method and path, and keeps what was sent.
const serve = (answers: Record<string, Answer | ((body: any) => Answer)>) => {
  const requests: { name: string; query: string; body: any }[] = [];
  global.fetch = jest.fn(async (url: string, options: RequestInit = {}) => {
    const [path, query = ''] = String(url)
      .replace(/^\/api/, '')
      .split('?');
    const name = `${options.method ?? 'GET'} ${path}`;
    const body = options.body ? JSON.parse(options.body as string) : undefined;
    requests.push({ name, query, body });
    const answer = answers[name] ?? { status: 404, body: { code: 'not_found', message: '' } };
    const { status = 200, body: result } = typeof answer === 'function' ? answer(body) : answer;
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

const account = {
  id: 'a1',
  username: 'mara_paints',
  email: 'mara@example.com',
  emailVerified: true,
  createdAt: '2026-10-01T00:00:00Z',
  suspendedReason: '',
  isLive: true,
  followerCount: 1200,
};

describe('address of a category', () => {
  it('comes from its name', () => {
    expect(slugOf('Café & Bücher!')).toBe('cafe-bucher');
    expect(slugOf('  2 Player -- Games ')).toBe('2-player-games');
    expect(slugOf('音楽')).toBe('');
  });

  it('has small letters, digits and single dashes', () => {
    expect(['music', 'dj-sets', '8bit'].every(isSlug)).toBe(true);
    expect(['', 'DJ', 'a--b', '-a', 'a_b', 'a b'].some(isSlug)).toBe(false);
  });
});

describe('accounts', () => {
  it('suspends only with a reason', async () => {
    const requests = serve({
      [`GET ${ADMIN}/accounts`]: { body: { total: 1, accounts: [account] } },
      [`POST ${ADMIN}/accounts/a1/suspend`]: { status: 204 },
    });
    show(<AccountsPage />);
    fireEvent.click(await screen.findByRole('button', { name: 'Suspend' }));
    const dialog = await screen.findByRole('dialog');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Suspend' }));
    expect(await within(dialog).findByText('Write down a reason.')).toBeTruthy();
    expect(requests.some(({ name }) => name.startsWith('POST'))).toBe(false);

    fireEvent.change(within(dialog).getByRole('textbox'), { target: { value: ' Spam ' } });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Suspend' }));
    expect(await screen.findByText('mara_paints is suspended')).toBeTruthy();
    expect(requests.find(({ name }) => name.startsWith('POST')).body).toEqual({ reason: 'Spam' });
  });

  it('deletes for good only once the name was typed', async () => {
    let accounts = [account];
    const requests = serve({
      [`GET ${ADMIN}/accounts`]: () => ({ body: { total: accounts.length, accounts } }),
      [`DELETE ${ADMIN}/accounts/a1`]: () => {
        accounts = [];
        return { status: 204 };
      },
    });
    show(<AccountsPage />);
    fireEvent.click(await screen.findByRole('button', { name: 'Delete for good' }));
    const dialog = within(await screen.findByRole('dialog'));
    expect(
      dialog.getByText(/their followers, the channels they follow and their level/),
    ).toBeTruthy();
    const confirm = dialog.getByRole('button', { name: 'Delete for good' });
    const field = dialog.getByLabelText('Type mara_paints to confirm');
    fireEvent.change(field, { target: { value: 'mara' } });
    expect(confirm).toBeDisabled();
    fireEvent.submit(field);
    expect(requests.some(({ name }) => name.startsWith('DELETE'))).toBe(false);

    fireEvent.change(field, { target: { value: 'Mara_Paints' } });
    fireEvent.click(confirm);
    expect(await screen.findByText('mara_paints was deleted')).toBeTruthy();
    expect(await screen.findByText('Nobody signed up yet')).toBeTruthy();
  });

  it('asks for the password again when the session has ended', async () => {
    serve({
      [`GET ${ADMIN}/accounts`]: { status: 401, body: { code: 'signed_out', message: '' } },
    });
    const onSignedOut = jest.fn();
    window.addEventListener(SIGNED_OUT_EVENT, onSignedOut);
    show(<AccountsPage />);
    await waitFor(() => expect(onSignedOut).toHaveBeenCalled());
    window.removeEventListener(SIGNED_OUT_EVENT, onSignedOut);
  });
});

describe('reports', () => {
  const report = {
    id: 'r1',
    channel: 'mara_paints',
    accountId: 'a1',
    reporter: 'hana',
    reason: 'copyright',
    details: 'Plays a whole film.',
    createdAt: '2026-12-24T10:00:00Z',
  };

  it('suspends the account behind a channel, but not the server itself', async () => {
    let reports = [report, { ...report, id: 'r2', channel: 'main', accountId: '', details: '' }];
    const requests = serve({
      [`GET ${ADMIN}/reports`]: () => ({ body: reports }),
      [`POST ${ADMIN}/accounts/a1/suspend`]: { status: 204 },
      [`POST ${ADMIN}/reports/r1/resolve`]: () => {
        reports = reports.slice(1);
        return { status: 204 };
      },
    });
    show(<ReportsPage />);
    expect(await screen.findByText('Plays a whole film.')).toBeTruthy();
    expect(screen.getByText('main')).toBeTruthy();
    fireEvent.click(screen.getByRole('button', { name: 'Suspend' }));
    const dialog = await screen.findByRole('dialog');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Suspend' }));
    expect(await screen.findByText('mara_paints is suspended')).toBeTruthy();
    expect(requests.some(({ name }) => name === `POST ${ADMIN}/accounts/a1/suspend`)).toBe(true);
    // That settles the report.
    await waitFor(() => expect(screen.queryByText('Plays a whole film.')).toBeNull());
    expect(screen.getByText('main')).toBeTruthy();
  });

  it('is empty after the last one was handled', async () => {
    let reports = [report];
    serve({
      [`GET ${ADMIN}/reports`]: () => ({ body: reports }),
      [`POST ${ADMIN}/reports/r1/resolve`]: () => {
        reports = [];
        return { status: 204 };
      },
    });
    show(<ReportsPage />);
    fireEvent.click(await screen.findByRole('button', { name: 'Mark as handled' }));
    expect(await screen.findByText('No open reports')).toBeTruthy();
  });
});

describe('categories', () => {
  const music = { slug: 'music', name: 'Music', channels: 1, viewers: 2 };
  const chess = { slug: 'chess', name: 'Chess', channels: 0, viewers: 0 };

  it('renames only the ones that were added', async () => {
    serve({ 'GET /categories': { body: [music, chess] } });
    show(<CategoriesPage />);
    expect(await screen.findByRole('button', { name: 'Rename Chess' })).toBeTruthy();
    expect(screen.queryByRole('button', { name: 'Rename Music' })).toBeNull();
  });

  it('does not replace one that exists when adding', async () => {
    const requests = serve({
      'GET /categories': { body: [music, chess] },
      [`PUT ${ADMIN}/categories/chess-960`]: { body: { ...chess, slug: 'chess-960' } },
    });
    show(<CategoriesPage />);
    fireEvent.click(await screen.findByRole('button', { name: 'Add category' }));
    const dialog = within(await screen.findByRole('dialog'));
    fireEvent.change(dialog.getByLabelText('Name'), { target: { value: 'Chess' } });
    fireEvent.click(dialog.getByRole('button', { name: 'Save' }));
    expect(dialog.getByText('There is a category with this address already.')).toBeTruthy();
    expect(requests.some(({ name }) => name.startsWith('PUT'))).toBe(false);

    fireEvent.change(dialog.getByLabelText('Name'), { target: { value: 'Chess 960' } });
    fireEvent.click(dialog.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('Chess 960 is saved')).toBeTruthy();
  });
});

describe('settings', () => {
  const settings: PlatformSettings = {
    signupsOpen: true,
    maxLiveChannels: 10,
    streamServerUrl: '',
    smtpHost: 'smtp.example.com',
    smtpPort: 587,
    smtpUsername: 'site',
    smtpPasswordSet: true,
    smtpFrom: 'hello@example.com',
    smtpSecurity: 'starttls',
    operator: { name: 'Ada Example', address: '', contact: '', law: '' },
  };

  it('saves one panel and leaves the password alone', async () => {
    const requests = serve({
      [`GET ${ADMIN}/settings`]: { body: settings },
      [`PUT ${ADMIN}/settings`]: body => ({ body: { ...settings, ...body } }),
    });
    show(<SettingsPage />);
    const password = await screen.findByLabelText('Password');
    expect(password).toHaveValue('');
    expect(password).toHaveAttribute('placeholder', 'Saved. Type to replace it.');

    // An edit in the other panel stays an edit.
    fireEvent.change(screen.getByLabelText('Mail server'), { target: { value: 'other.example' } });
    fireEvent.click(screen.getByRole('switch', { name: 'Let people sign up' }));
    fireEvent.click(screen.getAllByRole('button', { name: 'Save' })[0]);
    await waitFor(() => expect(requests.at(-1)).toMatchObject({ name: `PUT ${ADMIN}/settings` }));
    expect(requests.at(-1).body).toEqual({ ...settings, signupsOpen: false });
    expect(screen.getByLabelText('Mail server')).toHaveValue('other.example');
  });

  it('saves who runs the site', async () => {
    const message = 'Enter an email address or an address that begins with https://.';
    const requests = serve({
      [`GET ${ADMIN}/settings`]: { body: settings },
      [`PUT ${ADMIN}/settings`]: body =>
        body.operator.contact.includes('@')
          ? { body: { ...settings, ...body } }
          : { status: 400, body: { code: 'invalid', message, field: 'operator.contact' } },
    });
    show(<SettingsPage />);
    const contact = await screen.findByLabelText('Contact');
    // Every panel has its own.
    const save = () => fireEvent.click(screen.getAllByRole('button', { name: 'Save' })[1]);

    fireEvent.change(contact, { target: { value: 'me' } });
    save();
    expect(await screen.findByText(message)).toBeTruthy();
    expect(contact).toHaveClass('ant-input-status-error');

    fireEvent.change(contact, { target: { value: 'me@example.com' } });
    save();
    expect(await screen.findByText('Saved')).toBeTruthy();
    expect(requests.at(-1).body.operator).toEqual({
      ...settings.operator,
      contact: 'me@example.com',
    });
  });

  it('says what the server has against it', async () => {
    const message = 'The address has to begin with rtmp:// or rtmps://.';
    serve({
      [`GET ${ADMIN}/settings`]: { body: settings },
      [`PUT ${ADMIN}/settings`]: {
        status: 400,
        body: { code: 'invalid', message, field: 'streamServerUrl' },
      },
      [`POST ${ADMIN}/settings/testemail`]: {
        status: 400,
        body: { code: 'email_failed', message: 'The email could not be sent: 535 no' },
      },
    });
    show(<SettingsPage />);
    fireEvent.change(await screen.findByLabelText('Send a test email to'), {
      target: { value: 'me@example.com' },
    });
    fireEvent.click(screen.getByRole('button', { name: 'Send' }));
    expect(await screen.findByText('The email could not be sent: 535 no')).toBeTruthy();
    expect(screen.getByText('The email could not be sent. Check the email settings.')).toBeTruthy();

    fireEvent.change(screen.getByLabelText('Stream server address'), { target: { value: 'x' } });
    fireEvent.click(screen.getAllByRole('button', { name: 'Save' })[0]);
    expect(await screen.findByText(message)).toBeTruthy();
    expect(screen.getByLabelText('Stream server address')).toHaveValue('x');
  });
});
