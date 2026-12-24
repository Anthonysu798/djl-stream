import fs from 'fs';
import path from 'path';
import { ReactNode } from 'react';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { PrivateStream } from '../components/admin/config/general/PrivateStream';
import { IndieAuthModal } from '../components/modals/IndieAuthModal/IndieAuthModal';
import { FollowForm } from '../components/modals/FollowModal/FollowForm';
import { PrivateScreen, PrivateScreenProps } from '../components/private/PrivateScreen';
import { Localization } from '../types/localization';
import {
  checkPrivateStream,
  privateDestination,
  signInToStream,
  takeGuestKey,
} from '../utils/privateStream';
import { adminDestination } from '../utils/adminSession';
import { ServerStatusContext } from '../utils/server-status-context';

jest.mock('next-export-i18n', () => ({
  useTranslation: () => ({ t: (key: string) => key }),
  useSelectedLanguage: () => ({ lang: 'en' }),
}));

const mockFetch = jest.fn();
global.fetch = mockFetch as unknown as typeof fetch;

const answer = (status: number, body: object = {}) => {
  const response = {
    ok: status < 400,
    status,
    json: async () => body,
    text: async () => JSON.stringify(body),
    clone: () => response,
  };
  return response as unknown as Response;
};

beforeEach(() => {
  mockFetch.mockReset();
  window.history.replaceState(null, '', '/');
});

// Where a browser ends up that is sent to the destination.
const arrival = (next: string | null) => new URL(privateDestination(next), window.location.href);

test.each([
  [null, '/'],
  ['', '/'],
  ['/embed/video/?autoplay=on', '/embed/video/?autoplay=on'],
  ['/private/?next=/private/', '/'],
])('after the password, %s leads to %s', (next, destination) => {
  const { origin, pathname, search } = arrival(next);
  expect([origin, pathname + search]).toEqual([window.location.origin, destination]);
});

test.each([
  'https://evil.test/',
  '//evil.test/x',
  '///evil.test/x',
  '/.//evil.test/x',
  '/..//evil.test/x',
  './/evil.test/x',
  '/a/..//evil.test/x',
  '/%2e//evil.test/x',
  '/%2E%2e//evil.test/x',
  '/a/%2e%2e//evil.test/x',
  '/\\evil.test/x',
  '\\\\evil.test/x',
  '/.\\/evil.test/x',
  '/.\\\\evil.test/x',
  '/\t/evil.test/x',
  '/\n/evil.test/x',
  '/.\r\n//evil.test/x',
  '\t//evil.test/x',
  ' //evil.test/x',
  'http:evil.test/x',
  'http:/.//evil.test/x',
  'https:evil.test/x',
  'javascript:alert(1)',
  'java\nscript:alert(1)',
  'data:text/html,x',
  'blob:https://evil.test/x',
  'http://user:password@evil.test/',
])('no address leaves this site: %j', next => {
  expect(arrival(next).origin).toBe(window.location.origin);
});

// The rest of the app goes through these with addresses it was given.
test.each([
  '/.//evil.test/admin/',
  '/%2e//admin/',
  '/admin/..//evil.test/',
  '/admin/\t//evil.test',
])('nor after signing in to the admin: %j', next => {
  expect(new URL(adminDestination(next), window.location.href).origin).toBe(window.location.origin);
});

test.each([
  ['https://social.example/authorize?uri=x', true],
  ['javascript:alert(document.domain)', false],
  ['data:text/html,x', false],
  ['//evil.test/', false],
])('an address from another server, %s, is opened: %s', async (redirectUrl, isOpened) => {
  mockFetch.mockResolvedValue(answer(200, { redirectUrl }));
  const open = jest.spyOn(window, 'open').mockReturnValue(null);
  render(<FollowForm />);
  fireEvent.change(document.querySelector('input'), { target: { value: 'me@social.example' } });
  await act(async () => fireEvent.submit(document.querySelector('form')));
  expect(mockFetch).toHaveBeenCalled();
  expect(open.mock.calls).toEqual(isOpened ? [[redirectUrl, '_blank', 'noopener']] : []);
  open.mockRestore();
});

test('the key of a guest link leaves the address and the history state', () => {
  window.history.replaceState({ url: '/private/#secret', as: '/private/#secret' }, '');
  window.location.hash = 'secret';
  expect(takeGuestKey()).toBe('secret');
  expect(window.location.href).not.toContain('secret');
  expect(JSON.stringify(window.history.state)).not.toContain('secret');
  expect(takeGuestKey()).toBe('');
});

test.each([
  [200, 'ok'],
  [401, 'wrong'],
  [429, 'tooMany'],
  [500, 'unreachable'],
])('an answer of %d to a password means %s', async (status, result) => {
  mockFetch.mockResolvedValue(answer(status));
  expect(await signInToStream({ password: 'a family password' })).toBe(result);
  const [, options] = mockFetch.mock.calls[0];
  expect(JSON.parse(options.body)).toEqual({ password: 'a family password', embedded: false });
});

test('only a stream that became private leads to the password page', async () => {
  window.history.replaceState(null, '', '/embed/video/?autoplay=on');
  const leave = jest.fn();
  await checkPrivateStream(answer(200), leave);
  await checkPrivateStream(answer(401, { message: 'something in front of the server' }), leave);
  expect(leave).not.toHaveBeenCalled();

  // Both polls of the page get this answer, and it leaves once.
  checkPrivateStream(answer(401, { errorCode: 'private_stream' }), leave);
  checkPrivateStream(answer(401, { errorCode: 'private_stream' }), leave);
  await waitFor(() =>
    expect(leave).toHaveBeenCalledWith('/private/?next=%2Fembed%2Fvideo%2F%3Fautoplay%3Don'),
  );
  expect(leave).toHaveBeenCalledTimes(1);
});

describe('the password page', () => {
  const show = (props: Partial<PrivateScreenProps> = {}) => {
    const onSubmit = jest.fn(async () => 'wrong' as const);
    render(<PrivateScreen serverName="The Okafor family" onSubmit={onSubmit} {...props} />);
    return onSubmit;
  };
  const send = async (password: string) => {
    fireEvent.change(document.querySelector('input'), { target: { value: password } });
    await act(async () => fireEvent.submit(document.querySelector('form')));
  };

  test('says nothing about the stream unless the owner shows it', () => {
    show();
    expect(screen.getByRole('heading').textContent).toBe('The Okafor family');
    expect(screen.queryByRole('status')).toBeNull();
  });

  test('says whether the stream is live when the owner shows it', () => {
    show({ online: false });
    expect(screen.queryByRole('status')).not.toBeNull();
  });

  test('sends the password and explains a wrong one', async () => {
    const onSubmit = show();
    await send('  ');
    expect(onSubmit).not.toHaveBeenCalled();
    await send('let me in');
    expect(onSubmit).toHaveBeenCalledWith('let me in');
    expect(screen.getByRole('alert').textContent).not.toBe('');
  });

  test('offers a tab of its own to an embed that is not remembered', () => {
    show({ notice: 'notRemembered', embedded: true });
    expect(screen.getByRole('link').getAttribute('target')).toBe('_blank');
  });
});

describe('the setting', () => {
  const off = { enabled: false, hasPassword: false, showLiveState: false, guestKey: '' };

  const Server = ({ privateStream, children }: { privateStream: object; children: ReactNode }) => (
    <ServerStatusContext.Consumer>
      {defaults => (
        <ServerStatusContext.Provider
          // eslint-disable-next-line react/jsx-no-constructed-context-values
          value={
            {
              ...defaults,
              serverConfig: { ...defaults.serverConfig, privateStream },
            } as typeof defaults
          }
        >
          {children}
        </ServerStatusContext.Provider>
      )}
    </ServerStatusContext.Consumer>
  );
  const show = (privateStream: object) =>
    render(
      <Server privateStream={privateStream}>
        <PrivateStream />
      </Server>,
    );
  const pressEnter = async (input: Element) => {
    const enter = { key: 'Enter', keyCode: 13 };
    await act(async () => fireEvent.keyDown(input, enter));
    fireEvent.keyUp(input, enter);
  };
  const firstSwitch = () => screen.getAllByRole('switch')[0];

  test('asks for a password before the stream becomes private', async () => {
    mockFetch.mockResolvedValue(answer(200, { success: true, privateStream: off }));
    show(off);
    await act(async () => fireEvent.click(firstSwitch()));
    expect(mockFetch).not.toHaveBeenCalled();

    const input = document.querySelector('#private-stream-password');
    fireEvent.change(input, { target: { value: 'short' } });
    await pressEnter(input);
    expect(mockFetch).not.toHaveBeenCalled();

    fireEvent.change(input, { target: { value: 'a family password' } });
    await pressEnter(input);
    expect(JSON.parse(mockFetch.mock.calls[0][1].body)).toEqual({
      value: { password: 'a family password', enabled: true },
    });
  });

  test('uses the password that is there already', async () => {
    mockFetch.mockResolvedValue(answer(200, { success: true, privateStream: off }));
    show({ ...off, hasPassword: true });
    await act(async () => fireEvent.click(firstSwitch()));
    expect(JSON.parse(mockFetch.mock.calls[0][1].body)).toEqual({ value: { enabled: true } });
  });
});

const catalogs = path.join(__dirname, '../i18n');
const languages = fs
  .readdirSync(catalogs)
  .filter(name => fs.existsSync(path.join(catalogs, name, 'translation.json')));

test.each(languages)('the texts are complete in %s', language => {
  const catalog = JSON.parse(
    fs.readFileSync(path.join(catalogs, language, 'translation.json'), 'utf8'),
  );
  const keys = [
    ...Object.values(Localization.Frontend.Private),
    ...Object.values(Localization.Admin.PrivateStream),
  ];
  keys.forEach(key => {
    const text = key.split('.').reduce((part, name) => part?.[name], catalog);
    expect([key, typeof text === 'string' && text.trim() !== '']).toEqual([key, true]);
  });
});

test('a website that names a script as its sign-in page is refused', async () => {
  mockFetch.mockResolvedValue(answer(200, { redirect: 'javascript:alert(document.domain)' }));
  render(<IndieAuthModal authenticated={false} displayName="Ada" accessToken="token" />);
  fireEvent.change(document.querySelector('input'), { target: { value: 'evil.test' } });
  await act(async () => fireEvent.click(document.querySelector('.ant-input-search-btn')));
  expect(mockFetch).toHaveBeenCalled();
  expect(document.body.textContent).toContain(Localization.Frontend.IndieAuthModal.noRedirect);
});
