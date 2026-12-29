import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { createStore, Provider } from 'jotai';
import { ReactNode, useState } from 'react';
import { CropDialog } from '../components/platform/account/pictures/CropDialog';
import { PictureField } from '../components/platform/account/pictures/PictureField';
import { ProfileSettings } from '../components/platform/account/settings/ProfileSettings';
import { SecuritySettings } from '../components/platform/account/settings/SecuritySettings';
import { platformInfoAtom, sessionAtom } from '../components/platform/session';
import { ToastStackProvider } from '../components/arc/toast-stack/toast-stack';
import { AccountSession, PlatformInfo, PlatformSession } from '../interfaces/platform';

const mockRouter = {
  isReady: true,
  pathname: '/settings',
  asPath: '/settings/',
  query: {},
  push: jest.fn().mockResolvedValue(true),
  prefetch: jest.fn().mockResolvedValue(undefined),
  beforePopState: jest.fn(),
};
jest.mock('next/router', () => ({ useRouter: () => mockRouter }));

const info: PlatformInfo = {
  name: 'DJL Stream',
  signupsOpen: true,
  emailEnabled: false,
  streaming: 0,
  watching: 0,
  operator: { name: '', address: '', contact: '', law: '', privacyPerson: '', privacyContact: '' },
};
const session: PlatformSession = {
  isLive: false,
  account: {
    id: 'a1',
    username: 'anna',
    email: 'anna@example.com',
    emailVerified: true,
    bio: '',
    links: [{ platform: 'github', url: 'https://github.com/anna' }],
    language: '',
    theme: '',
    createdAt: '2026-01-01T00:00:00Z',
  },
};
const device = (id: string, current: boolean): AccountSession => ({
  id,
  current,
  createdAt: '2026-01-01T00:00:00Z',
  lastSeenAt: '2026-01-01T00:00:00Z',
  userAgent: '',
  ipAddress: `203.0.113.${id}`,
});

const show = (page: ReactNode) => {
  const store = createStore();
  store.set(sessionAtom, session);
  store.set(platformInfoAtom, info);
  render(
    <Provider store={store}>
      <ToastStackProvider>{page}</ToastStackProvider>
    </Provider>,
  );
};
const PictureFieldOf = ({ account }: Pick<PlatformSession, 'account'>) => {
  const [hasPicture, setHasPicture] = useState(!!account.avatarUrl);
  return (
    <PictureField
      size={{ width: 1, height: 1 }}
      hasPicture={hasPicture}
      save={async () => account}
      remove={async () => {
        setHasPicture(false);
        return account;
      }}
    >
      {null}
    </PictureField>
  );
};
const button = (name: string | RegExp) => screen.getByRole('button', { name });
const press = (name: string | RegExp) =>
  act(async () => {
    fireEvent.click(button(name));
  });

beforeEach(() => {
  jest.clearAllMocks();
  global.fetch = jest.fn(async (url: string) => ({
    ok: true,
    status: 200,
    json: async () =>
      url.endsWith('/account/sessions') ? [device('2', false), device('1', true)] : session,
  })) as unknown as typeof fetch;
});

describe('the security settings', () => {
  it('take the focus into a form and back to its button', async () => {
    show(<SecuritySettings />);
    await press('Change password');
    expect(document.activeElement).toBe(screen.getByLabelText('Current password'));
    await press('Cancel');
    expect(document.activeElement).toBe(button('Change password'));

    await press('Change address');
    expect(document.activeElement).toBe(screen.getByLabelText('New email address'));
    await press('Cancel');
    expect(document.activeElement).toBe(button('Change address'));
  });

  it('keep the focus in the list when a device is signed out', async () => {
    show(<SecuritySettings />);
    await waitFor(() => expect(screen.getByText('This device')).toBeTruthy());
    await press(/^Sign out: /);
    expect(screen.queryByText('203.0.113.2')).toBeNull();
    expect(document.activeElement).toBe(
      screen.getByRole('list', { name: 'Where you are signed in' }),
    );
  });
});

test('the focus goes on at the button beside it when a picture is removed', async () => {
  const { account } = session;
  show(<PictureFieldOf account={{ ...account, avatarUrl: '/media/a.webp' }} />);
  button('Remove').focus();
  await press('Remove');
  expect(document.activeElement).toBe(button('Choose a picture'));
});

describe('the copy of the data', () => {
  it('is saved as a file', async () => {
    const saved: Blob[] = [];
    URL.createObjectURL = jest.fn((blob: Blob) => {
      saved.push(blob);
      return 'blob:copy';
    });
    URL.revokeObjectURL = jest.fn();
    let name = '';
    const click = jest
      .spyOn(HTMLAnchorElement.prototype, 'click')
      .mockImplementation(function onClick(this: HTMLAnchorElement) {
        name = this.download;
      });
    show(<SecuritySettings />);
    await press('Download your data');
    expect(global.fetch).toHaveBeenCalledWith('/api/account/export', expect.anything());
    expect(name).toMatch(/^djl-stream-anna-\d{4}-\d\d-\d\d\.json$/);
    expect(saved).toHaveLength(1);
    expect(saved[0].type).toBe('application/json');
    click.mockRestore();
  });
});

describe('the links on a profile', () => {
  it('leave the focus on the way to add one when the last is gone', async () => {
    show(<ProfileSettings />);
    await press('Remove link 1');
    await waitFor(() => expect(document.activeElement).toBe(button('Add a link')));
  });
});

describe('adjusting a picture', () => {
  const picture = { src: 'blob:a', naturalWidth: 1000, naturalHeight: 1000 } as HTMLImageElement;
  const setup = (problem?: string) => {
    const onUse = jest.fn();
    show(
      <CropDialog
        picture={picture}
        aspect={1}
        busy={false}
        problem={problem}
        onUse={onUse}
        onCancel={jest.fn()}
      />,
    );
    const frame = screen.getByRole('application');
    Object.defineProperty(frame, 'clientWidth', { value: 500 });
    frame.setPointerCapture = jest.fn();
    const pointer = (type: string, pointerId: number, clientX: number, clientY: number) => {
      const event = new MouseEvent(type, { bubbles: true, clientX, clientY });
      Object.defineProperty(event, 'pointerId', { value: pointerId });
      fireEvent(frame, event);
    };
    const crop = () => {
      fireEvent.click(button('Use picture'));
      return onUse.mock.lastCall[0];
    };
    return { pointer, crop };
  };

  it('zooms with two fingers and drags with one', () => {
    const { pointer, crop } = setup();
    pointer('pointerdown', 1, 200, 250);
    pointer('pointerdown', 2, 300, 250);
    pointer('pointermove', 1, 150, 250);
    pointer('pointermove', 2, 350, 250);
    expect(crop().zoom).toBeCloseTo(2);
    pointer('pointerup', 2, 350, 250);

    // At twice the size a pixel on the screen is one of the picture.
    const before = crop();
    pointer('pointermove', 1, 170, 240);
    expect(crop().x).toBeCloseTo(before.x - 20);
    expect(crop().y).toBeCloseTo(before.y + 10);

    pointer('pointerup', 1, 170, 240);
    pointer('pointermove', 1, 400, 400);
    expect(crop().x).toBeCloseTo(before.x - 20);
  });

  it('says why a picture could not be saved', () => {
    setup('No connection.');
    expect(screen.getByRole('alert').textContent).toBe('No connection.');
  });
});
