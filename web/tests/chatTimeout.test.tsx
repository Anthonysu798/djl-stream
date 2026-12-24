import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { ChatModerationActionMenu } from '../components/chat/ChatModerationActionMenu/ChatModerationActionMenu';
import { ChatTimeoutNotice } from '../components/chat/ChatTimeoutNotice/ChatTimeoutNotice';
import { formatTimeLeft, timeoutEnd } from '../utils/chatTimeout';

jest.mock('next-export-i18n', () => ({
  useTranslation: () => ({
    t: (key: string, vars?: Record<string, string>) =>
      [key.split('.').pop(), ...Object.values(vars ?? {})].join(' '),
  }),
}));

const MINUTE = 60 * 1000;

describe('timeout helpers', () => {
  test.each([
    [10 * MINUTE, '10:00'],
    [59_001, '1:00'],
    [9_000, '0:09'],
    [1, '0:01'],
  ])('shows %i milliseconds as %s', (left, text) => {
    expect(formatTimeLeft(left)).toBe(text);
  });

  it('knows when a timeout is over, whatever this clock says', () => {
    const inOneMinute = new Date(Date.now() + MINUTE).toISOString();
    expect(timeoutEnd(inOneMinute)).toBe(Date.parse(inOneMinute));
    expect(timeoutEnd(inOneMinute, 2 * MINUTE)).toBeNull();
    expect(timeoutEnd(new Date(Date.now() - 1).toISOString())).toBeNull();
    expect(timeoutEnd(undefined)).toBeNull();
  });
});

describe('ChatTimeoutNotice', () => {
  beforeEach(() => jest.useFakeTimers());
  afterEach(() => jest.useRealTimers());

  it('counts down, and announces only the start and the end', () => {
    const { container, rerender } = render(<ChatTimeoutNotice endsAt={Date.now() + MINUTE} />);
    const announced = () => screen.getByRole('status').textContent;
    expect(container).toHaveTextContent('timeoutNotice 1:00');
    expect(announced()).toBe('timeoutNotice 1:00');

    act(() => jest.advanceTimersByTime(5000));
    expect(container).toHaveTextContent('timeoutNotice 0:55');
    expect(announced()).toBe('timeoutNotice 1:00');

    act(() => jest.advanceTimersByTime(MINUTE));
    rerender(<ChatTimeoutNotice endsAt={null} />);
    expect(container.textContent).toBe('timeoutOver');
  });

  it('says nothing to somebody who was never timed out', () => {
    const { container } = render(<ChatTimeoutNotice endsAt={null} />);
    expect(container.textContent).toBe('');
  });
});

describe('ChatModerationActionMenu', () => {
  const requests: [string, unknown][] = [];
  const loaded: string[] = [];
  let timeoutUntil: string | undefined;

  beforeEach(() => {
    requests.length = 0;
    loaded.length = 0;
    timeoutUntil = undefined;
    globalThis.fetch = jest.fn(async (url: string, init?: RequestInit) => {
      const { pathname } = new URL(url, window.location.origin);
      if (init?.body) requests.push([pathname, JSON.parse(init.body as string)]);
      else loaded.push(pathname);
      return { ok: true, json: async () => ({ success: true, timeoutUntil }) };
    }) as unknown as typeof fetch;
  });

  const open = async (canTimeOut?: boolean) => {
    render(
      <ChatModerationActionMenu
        accessToken="token"
        messageID="message"
        userID="visitor"
        userDisplayName="Visitor"
        canTimeOut={canTimeOut}
      />,
    );
    fireEvent.click(screen.getByRole('button', { name: 'menuLabel Visitor' }));
    await screen.findByText('banUser');
  };

  it('times somebody out for as long as was chosen', async () => {
    await open();
    await waitFor(() =>
      expect(screen.getByText('endTimeout').closest('li')).toHaveAttribute('aria-disabled', 'true'),
    );
    fireEvent.click(screen.getByText('tenMinutes'));
    await waitFor(() =>
      expect(requests).toEqual([
        ['/api/chat/users/settimeout', { userId: 'visitor', minutes: 10 }],
      ]),
    );
  });

  it('ends a running timeout', async () => {
    timeoutUntil = new Date(Date.now() + 5 * MINUTE).toISOString();
    await open();
    await screen.findByText(/^timedOutLeft [45]:/);
    fireEvent.click(screen.getByText('endTimeout'));
    await waitFor(() =>
      expect(requests).toEqual([['/api/chat/users/settimeout', { userId: 'visitor', minutes: 0 }]]),
    );
  });

  it('asks only for the timeout, not for everything somebody wrote', async () => {
    await open();
    await waitFor(() => expect(loaded).toEqual(['/api/moderation/chat/user/visitor/timeout']));
  });

  it('can end a timeout that is over on a clock that is fast', async () => {
    timeoutUntil = new Date(Date.now() - 5 * MINUTE).toISOString();
    await open();
    await waitFor(() => expect(loaded).toHaveLength(1));
    await act(async () => {});
    expect(screen.getByText('endTimeout').closest('li')).not.toHaveAttribute(
      'aria-disabled',
      'true',
    );
  });

  it('offers no timeout for moderators and bots', async () => {
    await open(false);
    expect(screen.queryByText('tenMinutes')).toBeNull();
    expect(globalThis.fetch).not.toHaveBeenCalled();
  });
});
