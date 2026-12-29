import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { AdminFixture } from '../components/admin/shell/AdminFixture';
import { describeWarning } from '../components/admin/warnings/describeWarning';
import {
  RefusedKeyNote,
  ServerWarningBanner,
  ServerWarningList,
} from '../components/admin/warnings/ServerWarnings';
import { ServerWarning } from '../types/server-warning';

jest.mock('next/router', () => ({ useRouter: () => ({ push: jest.fn() }) }));
jest.mock('../utils/i18n', () => {
  const t = (key: string) => key;
  return { currentLanguage: () => 'en', useTranslation: () => ({ t }) };
});

const time = '2026-07-01T18:00:00Z';
const warnings: ServerWarning[] = [
  { code: 'refusedStreamKey', address: '203.0.113.7', time },
  { code: 'lowDiskSpace', percent: 96, freeBytes: 512 * 1024 ** 2 },
  { code: 'streamHeld' },
];

describe('describeWarning', () => {
  it('says how much space is left', () => {
    const t = (key: string, vars?: Record<string, string | number>) => `${key} ${vars?.free ?? ''}`;
    expect(describeWarning(warnings[1], t)?.advice).toContain('512 MB');
    expect(
      describeWarning({ code: 'lowDiskSpace', freeBytes: 1.5 * 1024 ** 3 }, t)?.advice,
    ).toContain('1.5 GB');
  });

  it('leaves out a code it does not know', () => {
    const unknown = { code: 'somethingNew' } as unknown as ServerWarning;
    expect(describeWarning(unknown, key => key)).toBeUndefined();
  });
});

describe('server warnings', () => {
  it('shows the first in the banner and how many more there are', () => {
    render(
      <AdminFixture warnings={warnings}>
        <ServerWarningBanner />
      </AdminFixture>,
    );
    expect(screen.getByText('Admin.Warnings.lowDiskSpace')).toBeTruthy();
    expect(screen.queryByText('Admin.Warnings.streamHeld')).toBeNull();
    expect(screen.getByText('Admin.Warnings.more').closest('a').getAttribute('href')).toContain(
      '/admin/stream-health',
    );
  });

  it('keeps a wrong stream key out of the banner, which any stranger can cause', () => {
    const { container } = render(
      <AdminFixture warnings={[warnings[0]]}>
        <ServerWarningBanner />
      </AdminFixture>,
    );
    expect(container.textContent).toBe('');
  });

  it('mentions it quietly in the list and as a note', () => {
    render(
      <AdminFixture warnings={[warnings[0]]}>
        <ServerWarningList />
        <RefusedKeyNote />
      </AdminFixture>,
    );
    const titles = screen.getAllByText('Admin.Warnings.refusedStreamKey');
    expect(titles).toHaveLength(2);
    titles.forEach(title =>
      expect(title.closest('[data-tone]').getAttribute('data-tone')).toBe('quiet'),
    );
    expect(screen.queryByText('Admin.Warnings.title')).toBeNull();
  });

  it('is gone when there is nothing to say', () => {
    const { container } = render(
      <AdminFixture>
        <ServerWarningBanner />
        <ServerWarningList />
      </AdminFixture>,
    );
    expect(container.textContent).toBe('');
  });

  it('lets a stream that was ended come back', async () => {
    const fetchMock = jest.fn().mockResolvedValue({
      ok: true,
      status: 200,
      text: async () => '{"success":true}',
    });
    global.fetch = fetchMock as unknown as typeof fetch;

    render(
      <AdminFixture warnings={warnings}>
        <ServerWarningList />
      </AdminFixture>,
    );
    fireEvent.click(screen.getByText('Admin.EndStream.allow'));
    await waitFor(() => expect(fetchMock).toHaveBeenCalled());
    expect(fetchMock.mock.calls[0][0]).toContain('admin/stream/allow');
    expect(fetchMock.mock.calls[0][1].method).toBe('POST');
  });
});
