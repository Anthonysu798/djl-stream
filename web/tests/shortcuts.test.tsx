import { act, fireEvent, render, screen } from '@testing-library/react';
import { ToastStackProvider } from '../components/arc/toast-stack/toast-stack';
import { ChannelIdentity } from '../components/platform/channel/ChannelIdentity';
import { examplePage } from '../components/platform/channel/channelPage.fixture';
import { TopBar } from '../components/platform/Shell/TopBar';
import { hotkeysPaused } from '../utils/hotkeys';
import { setShortcutsOn } from '../utils/shortcuts';

jest.mock('next/router', () => ({
  useRouter: () => ({ pathname: '/channel', asPath: '/nightowl/', query: {}, isReady: true }),
}));

const follow = { isFollowing: false, busy: false, toggle: jest.fn() };
const choose = async (name: string) => {
  fireEvent.click(screen.getByRole('button', { name: 'More actions' }));
  await act(async () => fireEvent.click(await screen.findByRole('menuitem', { name })));
};

beforeEach(() => act(() => setShortcutsOn(true)));

// WCAG 2.1.4: a shortcut that is a single letter can be turned off.
test('everybody can turn the shortcuts of a channel off and on again', async () => {
  render(
    <ToastStackProvider>
      <ChannelIdentity page={examplePage} follow={follow} />
    </ToastStackProvider>,
  );
  expect(hotkeysPaused()).toBe(false);
  await choose('Turn off keyboard shortcuts');
  expect(hotkeysPaused()).toBe(true);
  await choose('Turn on keyboard shortcuts');
  expect(hotkeysPaused()).toBe(false);
});

test('"/" goes to the search only while they are on', () => {
  render(
    <ToastStackProvider>
      <TopBar />
    </ToastStackProvider>,
  );
  const search = screen.getByRole('searchbox');
  act(() => setShortcutsOn(false));
  fireEvent.keyDown(document.body, { key: '/' });
  expect(search).not.toHaveFocus();
  act(() => setShortcutsOn(true));
  fireEvent.keyDown(document.body, { key: '/' });
  expect(search).toHaveFocus();
});
