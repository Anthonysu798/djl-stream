import { ReactNode } from 'react';
import { Provider, createStore } from 'jotai';
import { Modal } from 'antd';
import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { CopyrightPage } from '../components/admin/platform/CopyrightPage';
import { CopyrightNoticePage } from '../components/platform/copyright/CopyrightNoticePage';
import { ToastStack, ToastStackProvider } from '../components/arc/toast-stack/toast-stack';
import { platformInfoAtom } from '../components/platform/session';
import { NOTICES_CHANGED_EVENT, useOpenNoticeCount } from '../hooks/useOpenReports';

jest.mock('next/router', () => ({ useRouter: () => ({ pathname: '/', query: {} }) }));
jest.mock('../components/ui/Loader/Loader', () => ({ Loader: () => null }));
jest.mock('../components/ui/RollingNumber/RollingNumber', () => ({
  RollingNumber: ({ value }: { value: number }) => value,
}));
jest.mock('../components/platform/account/proof', () => ({
  useProof: () => ({
    prepare: () => undefined,
    sendWithProof: (send: (proof: string) => unknown) => send('proof'),
    isChecking: false,
  }),
}));

const NOTICES = '/admin/platform/copyright-notices';

type Answer = { status?: number; body?: unknown };

// Answers requests by method and path, and keeps what was sent.
const serve = (answers: Record<string, Answer | ((body: any) => Answer)>) => {
  const requests: { name: string; body: any }[] = [];
  global.fetch = jest.fn(async (url: string, options: RequestInit = {}) => {
    const [path] = String(url)
      .replace(/^\/api/, '')
      .split('?');
    const name = `${options.method ?? 'GET'} ${path}`;
    const body = options.body ? JSON.parse(options.body as string) : undefined;
    requests.push({ name, body });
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

beforeAll(() => {
  window.scrollTo = jest.fn();
});

// A question is not part of the page that asked it.
afterEach(() => act(() => Modal.destroyAll()));

describe('the form for a copyright notice', () => {
  const FIELDS: [RegExp, string][] = [
    [/^Name$/, 'Rita Rights'],
    [/^Postal address$/, '1 Main Street'],
    [/^Email address$/, 'rita@example.com'],
    [/^Which work is it/, 'Harbour Lights'],
    [/^What right do you have/, 'I wrote it'],
    [/^Address of the channel$/, 'mara_paints'],
    [/^What was done with the work/, 'The whole song'],
    [/^Date$/, '2026-12-01'],
    [/^Time$/, '21:30'],
  ];
  const fill = () =>
    FIELDS.forEach(([label, value]) =>
      fireEvent.change(screen.getByLabelText(label), { target: { value } }),
    );
  const send = () => fireEvent.click(screen.getByRole('button', { name: 'Send the notice' }));

  it('asks for everything that the act wants, before it sends anything', async () => {
    const requests = serve({});
    show(<CopyrightNoticePage />);
    send();
    expect(await screen.findAllByText('Fill this in.')).toHaveLength(FIELDS.length);
    expect(screen.getByText('Confirm this to send the notice.')).toBeTruthy();
    fill();
    send();
    expect(screen.queryByText('Fill this in.')).toBeNull();
    expect(requests).toEqual([]);
  });

  it('gives a reference, and goes on when the channel is gone', async () => {
    const requests = serve({
      'POST /copyright-notices': body =>
        body.channelGone
          ? { status: 201, body: { reference: 'CN-7KQ4-M2XD' } }
          : { status: 400, body: { code: 'channel_unknown', field: 'channel', message: '' } },
    });
    show(<CopyrightNoticePage />);
    fill();
    fireEvent.click(screen.getByLabelText(/^This notice has no offer/));
    send();
    expect(await screen.findByText('There is no such channel. Check the address.')).toBeTruthy();
    fireEvent.click(screen.getByLabelText(/^The channel is gone/));
    send();
    expect(await screen.findByRole('heading', { name: 'We have your notice' })).toHaveFocus();
    expect(screen.getByText('CN-7KQ4-M2XD')).toBeTruthy();
    expect(screen.getByText(/rita@example\.com/)).toBeTruthy();
    expect(requests).toHaveLength(2);
    expect(requests[1].body).toMatchObject({
      name: 'Rita Rights',
      channel: 'mara_paints',
      date: '2026-12-01',
      time: '21:30',
      timeZone: Intl.DateTimeFormat().resolvedOptions().timeZone,
      noDemand: true,
      website: '',
      proof: 'proof',
    });
  });
});

describe('too many notices', () => {
  it.each([
    ['operator@example.com', 'Write to operator@example.com', /^mailto:operator@example\.com$/],
    // Without a contact there are the links on the channel of the site.
    ['', 'Open the channel of the site', /^\/main\/?$/],
  ])('ask to write in another way with the contact "%s"', async (contact, name, address) => {
    serve({ 'POST /copyright-notices': { status: 429, body: { code: 'too_many_notices' } } });
    const store = createStore();
    store.set(platformInfoAtom, {
      name: 'Site',
      signupsOpen: true,
      emailEnabled: true,
      streaming: 0,
      watching: 0,
      operator: { name: '', address: '', contact, law: '', privacyPerson: '', privacyContact: '' },
    });
    show(
      <Provider store={store}>
        <CopyrightNoticePage />
      </Provider>,
    );
    ['Name', 'Postal address', 'Address of the channel', 'Time'].forEach(label =>
      fireEvent.change(screen.getByLabelText(label), { target: { value: '10:00' } }),
    );
    fireEvent.change(screen.getByLabelText('Email address'), { target: { value: 'a@b.example' } });
    fireEvent.change(screen.getByLabelText('Date'), { target: { value: '2026-12-01' } });
    [/^Which work is it/, /^What right do you have/, /^What was done with the work/].forEach(
      label => fireEvent.change(screen.getByLabelText(label), { target: { value: 'x' } }),
    );
    fireEvent.click(screen.getByLabelText(/^This notice has no offer/));
    fireEvent.click(screen.getByRole('button', { name: 'Send the notice' }));
    expect(await screen.findByText(/^A lot of notices are coming in/)).toBeTruthy();
    expect(screen.getByRole('link', { name }).getAttribute('href')).toMatch(address);
  });
});

describe('the notices of the operator', () => {
  const notice = {
    id: 'n1',
    reference: 'CN-7KQ4-M2XD',
    source: 'form',
    receivedAt: '2026-12-01T10:00:00Z',
    claimant: 'Rita Rights',
    claimantEmail: 'rita@example.com',
    channel: 'mara_paints',
    state: 'new',
    untold: false,
    keepUntil: '2027-06-01T10:00:00Z',
  };
  const details = {
    notice,
    text: 'The whole song\nwas played',
    reason: '',
    owner: { username: 'mara_paints', accountId: 'a1', signedUpAt: '2026-10-01T00:00:00Z' },
    isNewerAccount: false,
    ownerLetter: { to: 'mara@example.com', subject: 'A claim', body: 'Hello mara_paints' },
    emailEnabled: true,
  };
  const forwarded = {
    ...details,
    notice: { ...notice, state: 'forwarded', handledAt: '2026-12-02T10:00:00Z' },
    ownerLetter: undefined,
  };
  const LIST = { [`GET ${NOTICES}`]: { body: { total: 1, notices: [notice] } } };

  const read = async () => {
    show(<CopyrightPage />);
    fireEvent.click(await screen.findByRole('button', { name: 'Read the notice CN-7KQ4-M2XD' }));
    await screen.findByRole('group', { name: 'The whole notice' });
    return within(screen.getByRole('dialog'));
  };

  it('forwards one only after showing the email', async () => {
    const requests = serve({
      ...LIST,
      [`GET ${NOTICES}/n1`]: { body: details },
      [`POST ${NOTICES}/n1/forward`]: { body: forwarded },
    });
    const dialog = await read();
    fireEvent.click(dialog.getByRole('button', { name: 'Forward' }));
    expect(await dialog.findByText('Hello mara_paints')).toBeTruthy();
    expect(dialog.getByText('mara@example.com')).toBeTruthy();
    expect(requests.some(({ name }) => name.startsWith('POST'))).toBe(false);
    fireEvent.click(dialog.getByRole('button', { name: 'Forward' }));
    expect(await dialog.findByText('Forwarded to the owner on Dec 2, 2026.')).toBeTruthy();
    expect(requests.find(({ name }) => name.startsWith('POST')).body).toEqual({ byHand: false });
    expect(dialog.queryByRole('button', { name: 'Forward' })).toBeNull();
  });

  it('gives the texts to send by hand without a mail server', async () => {
    const requests = serve({
      ...LIST,
      [`GET ${NOTICES}/n1`]: { body: { ...details, emailEnabled: false } },
      [`POST ${NOTICES}/n1/forward`]: {
        body: {
          ...forwarded,
          emailEnabled: false,
          claimantLetter: { to: 'rita@example.com', subject: 'Your notice', body: 'We did it' },
        },
      },
      [`POST ${NOTICES}/n1/tell`]: { body: { ...forwarded, emailEnabled: false } },
    });
    const dialog = await read();
    fireEvent.click(dialog.getByRole('button', { name: 'Forward' }));
    expect(dialog.queryByRole('button', { name: 'Forward' })).toBeNull();
    fireEvent.click(dialog.getByRole('button', { name: 'I sent it myself' }));
    expect(await dialog.findByText('We did it')).toBeTruthy();
    expect(dialog.queryByRole('button', { name: 'Send to the sender' })).toBeNull();
    fireEvent.click(dialog.getByRole('button', { name: 'I sent it myself' }));
    await waitFor(() => expect(dialog.queryByText('We did it')).toBeNull());
    expect(requests.filter(({ name }) => name.startsWith('POST')).map(({ body }) => body)).toEqual([
      { byHand: true },
      { byHand: true },
    ]);
  });

  it('refuses one with a reason, and says when the sender got nothing', async () => {
    const requests = serve({
      ...LIST,
      [`GET ${NOTICES}/n1`]: { body: details },
      [`POST ${NOTICES}/n1/refuse`]: {
        body: {
          ...forwarded,
          notice: { ...forwarded.notice, state: 'refused', untold: true },
          reason: 'No work',
          claimantLetter: { to: 'rita@example.com', subject: 'Your notice', body: 'We could not' },
          mailProblem: 'the SMTP server answered 550',
        },
      },
    });
    const dialog = await read();
    fireEvent.click(dialog.getByRole('button', { name: "Can't forward" }));
    fireEvent.click(await dialog.findByRole('button', { name: 'Send to the sender' }));
    expect(await dialog.findByText('Write down a reason.')).toBeTruthy();
    fireEvent.change(dialog.getByRole('textbox'), { target: { value: 'No work' } });
    fireEvent.click(dialog.getByLabelText(/^Spam/));
    expect(dialog.getByRole('button', { name: 'Done' })).toBeTruthy();
    fireEvent.click(dialog.getByLabelText(/^Spam/));
    fireEvent.click(dialog.getByRole('button', { name: 'Send to the sender' }));
    expect(await dialog.findByText(/the SMTP server answered 550/)).toBeTruthy();
    expect(dialog.getByRole('button', { name: 'Send to the sender' })).toBeTruthy();
    expect(requests.find(({ name }) => name.startsWith('POST')).body).toEqual({
      reason: 'No work',
      tellClaimant: true,
    });
  });

  it('says what is left to do when only a part worked', async () => {
    let current: unknown = details;
    serve({
      ...LIST,
      [`GET ${NOTICES}/n1`]: () => ({ body: current }),
      [`POST ${NOTICES}/n1/forward`]: () => {
        current = {
          ...forwarded,
          ownerLetter: details.ownerLetter,
          claimantLetter: { to: 'rita@example.com', subject: 'Your notice', body: 'We did it' },
        };
        return { status: 500, body: { code: 'unfinished', message: 'The sender got the email.' } };
      },
    });
    const dialog = await read();
    fireEvent.click(dialog.getByRole('button', { name: 'Forward' }));
    fireEvent.click(await dialog.findByRole('button', { name: 'Forward' }));
    expect(await dialog.findByText('Only part of this worked')).toBeTruthy();
    expect(dialog.getByText('The sender got the email.')).toBeTruthy();
    expect(dialog.getByText('Forwarded to the owner on Dec 2, 2026.')).toBeTruthy();
    expect(dialog.getByText('We did it')).toBeTruthy();
    // It may have to be sent again by hand.
    expect(dialog.getByText('Hello mara_paints')).toBeTruthy();
  });

  it('throws out several as spam, but none that was handled', async () => {
    let notices = [
      notice,
      { ...notice, id: 'n2', reference: 'CN-2222-2222' },
      { ...notice, id: 'n3', reference: 'CN-3333-3333', state: 'forwarded' },
      { ...notice, id: 'n4', reference: 'CN-4444-4444', courtAt: '2026-12-02T10:00:00Z' },
    ];
    const requests = serve({
      [`GET ${NOTICES}`]: () => ({ body: { total: notices.length, notices } }),
      [`POST ${NOTICES}/spam`]: () => {
        notices = notices.map(each => ({ ...each, state: 'refused' }));
        return { body: { count: 2 } };
      },
    });
    show(<CopyrightPage />);
    const select = (reference: string) =>
      screen.getByRole('checkbox', { name: `Select the notice ${reference}` });
    await screen.findByRole('checkbox', { name: 'Select the notice CN-2222-2222' });
    expect(select('CN-3333-3333')).toBeDisabled();
    // A court can ask for it.
    expect(select('CN-4444-4444')).toBeDisabled();
    fireEvent.click(select('CN-7KQ4-M2XD'));
    fireEvent.click(select('CN-2222-2222'));
    fireEvent.click(
      within(await screen.findByRole('toolbar')).getByRole('button', { name: 'Spam' }),
    );
    const question = within(await screen.findByRole('dialog'));
    expect(question.getAllByText('Throw out 2 notices as spam?').length).toBeGreaterThan(0);
    fireEvent.click(question.getByRole('button', { name: 'Spam' }));
    expect(await screen.findByText('2 notices were thrown out')).toBeTruthy();
    expect(requests.find(({ name }) => name.startsWith('POST')).body).toEqual({
      ids: ['n1', 'n2'],
    });
    await waitFor(() => expect(screen.queryByRole('toolbar')).toBeNull());
  });

  it('can only refuse one that is about nobody', async () => {
    serve({
      ...LIST,
      [`GET ${NOTICES}/n1`]: { body: { ...details, owner: undefined, ownerLetter: undefined } },
    });
    const dialog = await read();
    expect(dialog.getByText(/^Nobody is known who had this channel/)).toBeTruthy();
    expect(dialog.queryByRole('button', { name: 'Forward' })).toBeNull();
    expect(dialog.getByRole('button', { name: "Can't forward" })).toBeTruthy();
  });

  it('takes one that came by email', async () => {
    const requests = serve({
      ...LIST,
      [`POST ${NOTICES}`]: { body: details },
      [`GET ${NOTICES}/n1`]: { body: details },
    });
    show(<CopyrightPage />);
    fireEvent.click(await screen.findByRole('button', { name: 'Enter a notice' }));
    const dialog = within(await screen.findByRole('dialog'));
    fireEvent.click(dialog.getByRole('button', { name: 'Save' }));
    expect(await dialog.findAllByText('Fill this in.')).toHaveLength(3);
    [
      ['Name of the sender', 'Rita'],
      ['Channel', 'mara_paints'],
      ['The whole notice', 'Stop'],
    ].forEach(([label, value]) =>
      fireEvent.change(dialog.getByLabelText(label), { target: { value } }),
    );
    fireEvent.click(dialog.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('Notice CN-7KQ4-M2XD')).toBeTruthy();
    expect(requests.find(({ name }) => name === `POST ${NOTICES}`).body).toMatchObject({
      name: 'Rita',
      channel: 'mara_paints',
      text: 'Stop',
      channelGone: false,
    });
  });

  it('are counted again when one was handled', async () => {
    let open = 2;
    serve({ [`GET ${NOTICES}/count`]: () => ({ body: { open } }) });
    const Count = () => <span>{useOpenNoticeCount()}</span>;
    render(<Count />);
    expect(await screen.findByText('2')).toBeTruthy();
    open = 1;
    window.dispatchEvent(new Event(NOTICES_CHANGED_EVENT));
    expect(await screen.findByText('1')).toBeTruthy();
  });
});
