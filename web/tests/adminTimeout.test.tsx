import { fireEvent, render, screen } from '@testing-library/react';
import { UserActionsDropdown } from '../components/admin/UserActionsDropdown';
import { UserDetailsModal } from '../components/admin/UserDetailsModal';
import { UserPills } from '../components/admin/data/UserPills';
import { ToastStackProvider } from '../components/arc/toast-stack/toast-stack';
import { User } from '../types/chat';

jest.mock('../utils/i18n', () => ({
  currentLanguage: () => 'en',
  useTranslation: () => ({
    t: (key: string, vars?: Record<string, string>) =>
      [key.split('.').pop(), ...Object.values(vars ?? {})].join(' '),
  }),
}));

const MINUTE = 60 * 1000;

// This computer's clock is an hour ahead of the server's.
const serverNow = () => Date.now() - 60 * MINUTE;

const visitor = {
  id: 'visitor',
  displayName: 'Visitor',
  createdAt: new Date(),
  previousNames: ['Visitor'],
  timeoutUntil: new Date(serverNow() + 10 * MINUTE).toISOString(),
} as unknown as User;

beforeEach(() => {
  globalThis.fetch = jest.fn(async () => ({
    ok: true,
    status: 200,
    text: async () => JSON.stringify({ serverTime: new Date(serverNow()).toISOString() }),
  })) as unknown as typeof fetch;
});

describe('a timeout on a computer whose clock is fast', () => {
  it('shows how long it still takes', async () => {
    render(<UserPills user={visitor} />);
    expect(await screen.findByText(/^timedOutLeft (10:00|9:5\d)$/)).toBeInTheDocument();
  });

  it('can be ended from the menu', async () => {
    render(<UserActionsDropdown user={visitor} />, { wrapper: ToastStackProvider });
    fireEvent.click(screen.getByRole('button', { name: 'actionsFor Visitor' }));
    const end = await screen.findByText('endTimeout');
    expect(end.closest('li')).not.toHaveAttribute('aria-disabled', 'true');
  });

  it('can be ended from the details', async () => {
    render(<UserDetailsModal open user={visitor} onClose={() => {}} />, {
      wrapper: ToastStackProvider,
    });
    expect(await screen.findByRole('button', { name: 'endTimeout' })).toBeEnabled();
  });
});

it('leads from somebody with an account to it, instead of deleting them', async () => {
  render(<UserActionsDropdown user={{ ...visitor, account: { id: 'a1', username: 'mara' } }} />, {
    wrapper: ToastStackProvider,
  });
  fireEvent.click(screen.getByRole('button', { name: 'actionsFor Visitor (mara)' }));
  expect(await screen.findByRole('link', { name: 'manageAccount' })).toHaveAttribute(
    'href',
    '/admin/platform/accounts/?id=a1',
  );
  expect(screen.queryByText('delete')).toBeNull();
});

it('offers nothing to end without a timeout', async () => {
  render(<UserActionsDropdown user={{ ...visitor, timeoutUntil: undefined }} />, {
    wrapper: ToastStackProvider,
  });
  fireEvent.click(screen.getByRole('button', { name: 'actionsFor Visitor' }));
  const end = await screen.findByText('endTimeout');
  expect(end.closest('li')).toHaveAttribute('aria-disabled', 'true');
  expect(globalThis.fetch).not.toHaveBeenCalled();
});
