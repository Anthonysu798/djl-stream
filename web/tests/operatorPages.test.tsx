import fs from 'fs';
import { join } from 'path';
import { ReactNode } from 'react';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { AccountsPage } from '../components/admin/platform/AccountsPage';
import { BlockedPage } from '../components/admin/platform/BlockedPage';
import { CategoriesPage } from '../components/admin/platform/CategoriesPage';
import { HistoryPage } from '../components/admin/platform/HistoryPage';
import { RecordsPage } from '../components/admin/platform/RecordsPage';
import { ReportsPage } from '../components/admin/platform/ReportsPage';
import { SettingsPage } from '../components/admin/platform/SettingsPage';
import { isSlug, slugOf } from '../components/admin/platform/slugOf';
import { ToastStack, ToastStackProvider } from '../components/arc/toast-stack/toast-stack';
import { useOpenReportCount } from '../hooks/useOpenReports';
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

// Opens the menu with what is rarely needed, and chooses from it.
const chooseMore = async (label: string) => {
  fireEvent.click(await screen.findByRole('button', { name: 'More for mara_paints' }));
  fireEvent.click(await screen.findByRole('menuitem', { name: label }));
};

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
    fireEvent.click(await screen.findByRole('button', { name: 'Suspend: mara_paints' }));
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
    await chooseMore('Delete for good');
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

  it('keeps a record of what is known', async () => {
    const requests = serve({
      [`GET ${ADMIN}/accounts`]: { body: { total: 1, accounts: [account] } },
      [`POST ${ADMIN}/accounts/a1/records`]: { body: {} },
    });
    show(<AccountsPage />);
    await chooseMore('Keep a record');
    const dialog = within(await screen.findByRole('dialog'));
    expect(dialog.getByText(/^It is kept for 30 days\./)).toBeTruthy();
    fireEvent.change(dialog.getByRole('textbox'), { target: { value: ' File 12 ' } });
    fireEvent.click(dialog.getByRole('button', { name: 'Keep a record' }));
    expect(await screen.findByText('There is a record of mara_paints now')).toBeTruthy();
    expect(requests.find(({ name }) => name.endsWith('/records')).body).toEqual({
      kind: 'safety',
      note: 'File 12',
    });
  });

  it('ends a stream and says why that failed', async () => {
    serve({
      [`GET ${ADMIN}/accounts`]: { body: { total: 1, accounts: [account] } },
      [`POST ${ADMIN}/accounts/a1/stream/end`]: {
        status: 409,
        body: { code: 'not_live', message: 'There is no stream to end.' },
      },
    });
    show(<AccountsPage />);
    await chooseMore('End stream');
    fireEvent.click(await screen.findByRole('button', { name: 'End stream' }));
    expect(await screen.findByText('There is no stream to end.')).toBeTruthy();
  });

  it('offers to end only a stream that is on', async () => {
    serve({
      [`GET ${ADMIN}/accounts`]: { body: { total: 1, accounts: [{ ...account, isLive: false }] } },
    });
    show(<AccountsPage />);
    fireEvent.click(await screen.findByRole('button', { name: 'More for mara_paints' }));
    expect(await screen.findByRole('menuitem', { name: 'Clear profile' })).toBeTruthy();
    expect(screen.queryByRole('menuitem', { name: 'End stream' })).toBeNull();
  });

  it('starts with the account that a link asks for', async () => {
    window.history.replaceState(null, '', '/admin/platform/accounts/?id=a1');
    const requests = serve({
      [`GET ${ADMIN}/accounts`]: { body: { total: 1, accounts: [account] } },
    });
    show(<AccountsPage />);
    expect(await screen.findByText('mara_paints')).toBeTruthy();
    // Nobody else was asked for, not even for a moment.
    expect(requests.map(({ query }) => query.includes('id=a1'))).toEqual([true]);
    fireEvent.click(screen.getByRole('button', { name: 'Clear filters' }));
    await waitFor(() => expect(requests.at(-1).query).not.toContain('id='));
    window.history.replaceState(null, '', '/');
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
    username: 'mara_paints',
    reporter: 'hana',
    reason: 'copyright',
    details: 'Plays a whole film.',
    createdAt: '2026-12-24T10:00:00Z',
    urgent: false,
    suspended: false,
  };

  it('suspends the account behind a channel, but not the server itself', async () => {
    let reports = [
      report,
      {
        ...report,
        id: 'r2',
        channel: 'main',
        accountId: '',
        username: '',
        details: '',
        reporter: '',
      },
    ];
    const requests = serve({
      [`GET ${ADMIN}/reports`]: () => ({ body: { total: reports.length, reports } }),
      [`POST ${ADMIN}/accounts/a1/suspend`]: { status: 204 },
      [`POST ${ADMIN}/reports/r1/resolve`]: () => {
        reports = reports.slice(1);
        return { status: 204 };
      },
    });
    show(<ReportsPage />);
    expect(await screen.findByText('Plays a whole film.')).toBeTruthy();
    expect(screen.getByText('main')).toBeTruthy();
    expect(screen.getByText('Reported by somebody who deleted their account')).toBeTruthy();
    expect(screen.getAllByRole('link', { name: /^Open account/ })).toHaveLength(1);
    fireEvent.click(screen.getByRole('button', { name: 'Suspend: mara_paints' }));
    const dialog = await screen.findByRole('dialog');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Suspend' }));
    expect(await screen.findByText('mara_paints is suspended')).toBeTruthy();
    expect(requests.some(({ name }) => name === `POST ${ADMIN}/accounts/a1/suspend`)).toBe(true);
    // That settles the report.
    await waitFor(() => expect(screen.queryByText('Plays a whole film.')).toBeNull());
    expect(screen.getByText('main')).toBeTruthy();
  });

  it('is about the author of a message, and not the owner of the channel', async () => {
    const requests = serve({
      [`GET ${ADMIN}/reports`]: {
        body: {
          total: 2,
          reports: [
            {
              ...report,
              accountId: 'a2',
              username: 'vic',
              details: 'Every day',
              message: {
                html: '<p>look <a href="https://bad.example">here</a></p>',
                sentAt: report.createdAt,
                hidden: true,
              },
            },
            {
              ...report,
              id: 'r2',
              channel: '',
              accountId: 'a3',
              username: 'tom',
              message: { html: '<p>rude</p>', hidden: false },
            },
          ],
        },
      },
      [`POST ${ADMIN}/accounts/a2/suspend`]: { status: 204 },
      [`POST ${ADMIN}/reports/r1/resolve`]: { status: 204 },
    });
    show(<ReportsPage />);
    expect(await screen.findByText('look here (https://bad.example)')).toBeTruthy();
    expect(screen.getByRole('link', { name: 'vic' })).toHaveAttribute('href', '/vic/');
    expect(screen.getByText(/^Written in the chat of mara_paints, /)).toBeTruthy();
    expect(screen.getByText(/^It was already hidden/)).toBeTruthy();
    expect(screen.getByText(/^Written in the chat of a channel that was deleted, /)).toBeTruthy();
    // The channel of the second one is gone.
    expect(screen.getAllByRole('link', { name: /^Open channel/ })).toHaveLength(1);
    expect(screen.getByRole('link', { name: 'Open channel: mara_paints' })).toHaveAttribute(
      'href',
      '/mara_paints/',
    );
    expect(screen.getByRole('link', { name: 'Open account: vic' })).toHaveAttribute(
      'href',
      '/admin/platform/accounts/?id=a2',
    );
    fireEvent.click(screen.getByRole('button', { name: 'Suspend: vic' }));
    const dialog = await screen.findByRole('dialog');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Suspend' }));
    expect(await screen.findByText('vic is suspended')).toBeTruthy();
    expect(requests.some(({ name }) => name === `POST ${ADMIN}/accounts/a2/suspend`)).toBe(true);
  });

  it('says who is suspended already instead of offering it', async () => {
    const other = { ...report, id: 'r2', accountId: 'a2', username: 'vic', suspended: false };
    serve({
      [`GET ${ADMIN}/reports`]: {
        body: { total: 2, reports: [{ ...report, suspended: true }, other] },
      },
    });
    show(<ReportsPage />);
    expect(await screen.findByRole('button', { name: 'Suspend: vic' })).toBeTruthy();
    const row = within(screen.getAllByRole('row')[1]);
    expect(row.getByText('Suspended')).toBeTruthy();
    expect(screen.queryByRole('button', { name: 'Suspend: mara_paints' })).toBeNull();
  });

  it('has pages, and nobody to suspend for a message of a deleted account', async () => {
    const requests = serve({
      [`GET ${ADMIN}/reports`]: {
        body: {
          total: 26,
          reports: [
            {
              ...report,
              accountId: '',
              username: '',
              message: { html: '<p>rude</p>', hidden: false },
            },
          ],
        },
      },
    });
    show(<ReportsPage />);
    const row = within((await screen.findByText('rude')).closest('tr'));
    expect(row.getByText('Deleted the account')).toBeTruthy();
    expect(row.getByText(/^Written in the chat of mara_paints, /)).toBeTruthy();
    expect(row.queryByRole('button', { name: /^Suspend/ })).toBeNull();
    expect(row.queryByRole('link', { name: /^Open account/ })).toBeNull();
    // Not as if it were about the owner of the channel, or about the server's own.
    expect(row.queryByText('mara_paints')).toBeNull();
    expect(row.queryByText('main')).toBeNull();
    expect(row.getByRole('button', { name: 'Mark as handled: Deleted the account' })).toBeTruthy();

    fireEvent.click(screen.getByTitle('2'));
    await waitFor(() =>
      expect(requests.filter(({ name }) => name === `GET ${ADMIN}/reports`).at(-1).query).toBe(
        'offset=25&limit=25',
      ),
    );
  });

  it('is empty after the last one was handled', async () => {
    let reports = [
      { ...report, urgent: true, broadcastTitle: 'Film', broadcastStartedAt: report.createdAt },
    ];
    const Badge = () => <output>{useOpenReportCount()} open</output>;
    const requests = serve({
      [`GET ${ADMIN}/reports/count`]: () => ({ body: { total: reports.length, urgent: 0 } }),
      [`GET ${ADMIN}/reports`]: () => ({ body: { total: reports.length, reports } }),
      [`POST ${ADMIN}/reports/r1/resolve`]: () => {
        reports = [];
        return { status: 204 };
      },
    });
    show(
      <>
        <Badge />
        <ReportsPage />
      </>,
    );
    fireEvent.click(await screen.findByRole('button', { name: 'Mark as handled: mara_paints' }));
    expect(screen.getByText('Urgent')).toBeTruthy();
    expect(screen.getByText(/^During the stream "Film", which began /)).toBeTruthy();
    expect(await screen.findByText('1 open')).toBeTruthy();
    const dialog = within(await screen.findByRole('dialog'));
    fireEvent.change(dialog.getByRole('textbox'), { target: { value: 'Told them' } });
    fireEvent.click(dialog.getByRole('button', { name: 'Mark as handled' }));
    expect(await screen.findByText('No open reports')).toBeTruthy();
    expect(await screen.findByText('0 open')).toBeTruthy();
    expect(requests.find(({ name }) => name.endsWith('/resolve')).body).toEqual({
      note: 'Told them',
    });
  });
});

describe('records', () => {
  const record = {
    id: 'x1',
    username: 'mara_paints',
    kind: 'safety',
    cause: 'deleted',
    note: '',
    createdAt: new Date().toISOString(),
    keepUntil: new Date(Date.now() + 30 * 24 * 3600 * 1000).toISOString(),
  };

  it('are kept for longer, but not for any time', async () => {
    const requests = serve({
      [`GET ${ADMIN}/records`]: { body: { total: 1, records: [record] } },
      [`PUT ${ADMIN}/records/x1`]: { body: record },
    });
    show(<RecordsPage />);
    expect(await screen.findByText('Made when the account was deleted')).toBeTruthy();
    expect(
      screen.getByRole('link', { name: 'Download the record of mara_paints' }),
    ).toHaveAttribute('href', '/api/admin/platform/records/x1/download');
    fireEvent.click(
      screen.getByRole('button', { name: 'Keep the record of mara_paints for longer' }),
    );
    const dialog = within(await screen.findByRole('dialog'));
    const day = dialog.getByLabelText('Kept until');
    const save = dialog.getByRole('button', { name: 'Save' });
    const thisYear = new Date().getFullYear();
    for (const wrong of ['', `${thisYear - 1}-01-01`, `${thisYear + 3}-01-01`]) {
      fireEvent.change(day, { target: { value: wrong } });
      expect(save).toBeDisabled();
    }
    fireEvent.change(day, { target: { value: `${thisYear + 1}-12-01` } });
    fireEvent.click(save);
    expect(await screen.findByText(/^The record of mara_paints is kept until /)).toBeTruthy();
    const { keepUntil } = requests.find(({ name }) => name.startsWith('PUT')).body;
    expect(new Date(keepUntil)).toEqual(new Date(`${thisYear + 1}-12-01T23:59:59`));
  });

  it('say why one that is kept for the longest time stays so', async () => {
    const end = new Date();
    end.setFullYear(end.getFullYear() + 2);
    const longest = { ...record, keepUntil: end.toISOString() };
    serve({ [`GET ${ADMIN}/records`]: { body: { total: 1, records: [longest] } } });
    show(<RecordsPage />);
    fireEvent.click(
      await screen.findByRole('button', { name: 'Keep the record of mara_paints for longer' }),
    );
    const dialog = within(await screen.findByRole('dialog'));
    const day = dialog.getByLabelText('Kept until');
    expect(day).toBeDisabled();
    expect(day).toHaveAccessibleDescription(/^It is kept for 2 years from today already/);
    expect(dialog.getByRole('button', { name: 'Save' })).toBeDisabled();
  });

  it('are deleted after a question', async () => {
    let records = [record];
    serve({
      [`GET ${ADMIN}/records`]: () => ({ body: { total: records.length, records } }),
      [`DELETE ${ADMIN}/records/x1`]: () => {
        records = [];
        return { status: 204 };
      },
    });
    show(<RecordsPage />);
    fireEvent.click(
      await screen.findByRole('button', { name: 'Delete the record of mara_paints' }),
    );
    fireEvent.click(await screen.findByRole('button', { name: 'Delete for good' }));
    expect(await screen.findByText('No records')).toBeTruthy();
  });
});

describe('blocked sources', () => {
  it('are added, and what is wrong is said in the dialog', async () => {
    let sources: unknown[] = [];
    serve({
      [`GET ${ADMIN}/blocked`]: () => ({ body: sources }),
      [`POST ${ADMIN}/blocked`]: ({ value, note }) => {
        if (value === 'nonsense') {
          return { status: 400, body: { code: 'invalid', message: 'Enter a domain.' } };
        }
        sources = [{ id: 's1', kind: 'domain', value, note, createdAt: '2026-10-01T00:00:00Z' }];
        return { body: sources[0] };
      },
    });
    show(<BlockedPage />);
    expect(await screen.findByText('Nothing is blocked')).toBeTruthy();
    fireEvent.click(screen.getByRole('button', { name: 'Block' }));
    const dialog = within(await screen.findByRole('dialog'));
    const field = dialog.getByLabelText('Email domain, address or range');
    fireEvent.change(field, { target: { value: 'nonsense' } });
    fireEvent.submit(field);
    expect(await dialog.findByText('Enter a domain.')).toBeTruthy();
    fireEvent.change(field, { target: { value: 'spam.example' } });
    fireEvent.submit(field);
    expect(await screen.findByText('spam.example is blocked')).toBeTruthy();
    expect(await screen.findByRole('button', { name: 'Unblock spam.example' })).toBeTruthy();
  });
});

describe('history', () => {
  it('says what was done in words', async () => {
    const action = {
      target: '',
      note: '',
      ipAddress: '192.0.2.1',
      createdAt: '2026-10-01T00:00:00Z',
    };
    serve({
      [`GET ${ADMIN}/actions`]: {
        body: {
          total: 3,
          actions: [
            { ...action, id: 3, action: 'settings_changed', note: 'smtpHost, operator.law, later' },
            { ...action, id: 2, action: 'account_suspended', target: 'mara_paints', note: 'Spam' },
            { ...action, id: 1, action: 'something_later' },
          ],
        },
      },
    });
    show(<HistoryPage />);
    expect(await screen.findByText('Changed the settings')).toBeTruthy();
    expect(screen.getByText('Mail server, Whose law applies, later')).toBeTruthy();
    expect(screen.getByText('Suspended')).toBeTruthy();
    expect(screen.getByText('something_later')).toBeTruthy();
  });

  it('has a label for every setting that the server can name', async () => {
    const source = (file: string) =>
      fs.readFileSync(join(__dirname, '../../webserver/handlers/platform', `${file}.go`), 'utf8');
    const constants = Object.fromEntries(
      [...source('adminAccounts').matchAll(/^\t(field\w+)\s*= "([^"]+)"/gm)].map(match =>
        match.slice(1, 3),
      ),
    );
    const [, list] = source('adminSafety').split('func changedSettings(');
    const names = [...list.split('\n}')[0].matchAll(/^\t\t\{("?)([\w.]+)\1, before/gm)].map(
      ([, quote, name]) => (quote ? name : constants[name]),
    );
    expect(names).toEqual(expect.arrayContaining(['signupsOpen', 'operator.privacyContact']));
    expect(names).toHaveLength(list.split('\n}')[0].match(/before\..* != after\./g).length);

    const entry = { id: 1, action: 'settings_changed', target: '', ipAddress: '' };
    const actions = [{ ...entry, note: names.join(', '), createdAt: '2026-10-01T00:00:00Z' }];
    serve({ [`GET ${ADMIN}/actions`]: { body: { total: 1, actions } } });
    show(<HistoryPage />);
    const labels = (await screen.findByText('Changed the settings')).nextSibling.textContent.split(
      ', ',
    );
    expect(labels).toHaveLength(names.length);
    expect(labels.filter(label => names.includes(label))).toEqual([]);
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
    operator: {
      name: 'Ada Example',
      address: '',
      contact: '',
      law: '',
      privacyPerson: '',
      privacyContact: '',
    },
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
