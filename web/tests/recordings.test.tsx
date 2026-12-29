import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { RecordingList } from '../components/admin/recordings/RecordingList';
import { RecordingSettings } from '../components/admin/recordings/RecordingSettings';
import { RecordingSpace } from '../components/admin/recordings/RecordingSpace';
import { AdminFixture } from '../components/admin/shell/AdminFixture';
import { describeWarning } from '../components/admin/warnings/describeWarning';
import { Recording } from '../interfaces/recording';
import { readableBytes } from '../utils/format';

jest.mock('next/router', () => ({ useRouter: () => ({ push: jest.fn() }) }));
jest.mock('../utils/i18n', () => {
  const t = (key: string, vars?: Record<string, string | number>) =>
    [key, ...Object.values(vars ?? {})].join(' ');
  return { currentLanguage: () => 'en', useTranslation: () => ({ t }) };
});

const GB = 1024 ** 3;

const ready: Recording = {
  id: '2026-06-28_19-02-11',
  title: 'Night four',
  startTime: '2026-06-28T19:02:11Z',
  durationSeconds: 3600,
  sizeBytes: 2 * GB,
  part: 1,
  state: 'ready',
};
const running: Recording = {
  ...ready,
  id: '2026-07-01_18-00-04',
  title: '',
  part: undefined,
  state: 'recording',
};

const mockAnswer = (status: number, body: object) => {
  const fetchMock = jest.fn().mockResolvedValue({
    ok: status < 400,
    status,
    text: async () => JSON.stringify(body),
  });
  global.fetch = fetchMock as unknown as typeof fetch;
  return fetchMock;
};

const renderList = (recordings: Recording[], onChange = jest.fn()) => {
  render(
    <AdminFixture recordings={{ enabled: true, limitGigabytes: 0 }}>
      <RecordingList recordings={recordings} onChange={onChange} />
    </AdminFixture>,
  );
  return onChange;
};

describe('list of recordings', () => {
  it('offers a finished recording for download', () => {
    renderList([ready]);
    expect(screen.getByText('Night four')).toBeTruthy();
    expect(screen.getByText('01:00:00')).toBeTruthy();
    expect(screen.getByText('2.0 GB')).toBeTruthy();
    const link = screen.getByLabelText(/Recordings\.download/).closest('a');
    expect(link.getAttribute('href')).toBe('/api/admin/recordings/2026-06-28_19-02-11');
    expect(link.hasAttribute('download')).toBe(true);
  });

  it('leaves a file alone that is being written', () => {
    renderList([running]);
    expect(screen.getByText('Admin.Recordings.untitled')).toBeTruthy();
    expect(screen.getByText('Admin.Recordings.stateRecording')).toBeTruthy();
    expect(screen.queryByLabelText(/Recordings\.(download|delete)/)).toBeNull();
  });

  it('asks before it deletes', async () => {
    const fetchMock = mockAnswer(200, { success: true });
    const onChange = renderList([ready]);

    fireEvent.click(screen.getByLabelText(/Recordings\.delete /));
    const dialog = await screen.findByRole('dialog');
    expect(fetchMock).not.toHaveBeenCalled();
    fireEvent.click(within(dialog).getByText('Admin.Recordings.deleteConfirm'));

    await waitFor(() => expect(onChange).toHaveBeenCalled());
    expect(fetchMock.mock.calls[0][0]).toBe('/api/admin/recordings/2026-06-28_19-02-11');
    expect(fetchMock.mock.calls[0][1].method).toBe('DELETE');
  });

  it('says how to get the first one', () => {
    renderList([]);
    expect(screen.getByText('Admin.Recordings.emptyOn')).toBeTruthy();
  });
});

describe('space for recordings', () => {
  const disk = { freeBytes: 12 * GB, totalBytes: 100 * GB, reservedBytes: 2 * GB };

  it('estimates how long it lasts from the recordings so far', () => {
    render(<RecordingSpace recordings={[ready]} disk={disk} />);
    expect(screen.getByText('12.0 GB')).toBeTruthy();
    expect(screen.getByText('Admin.Recordings.spaceHours 5')).toBeTruthy();
  });

  it('says when recording stops while there is nothing to go by', () => {
    render(<RecordingSpace recordings={[]} disk={disk} />);
    expect(screen.getByText('Admin.Recordings.spaceReserve 2.0 GB')).toBeTruthy();
  });

  it('warns before a limit deletes something', () => {
    const settings = (limitGigabytes: number) => (
      <AdminFixture recordings={{ enabled: true, limitGigabytes }}>
        <RecordingSettings recordings={[running, ready, { ...ready, id: '2026-06-01_19-00-00' }]} />
      </AdminFixture>
    );
    const { rerender } = render(settings(10));
    expect(screen.queryByText(/limitOver/)).toBeNull();
    rerender(settings(5));
    expect(screen.getByText('Admin.Recordings.limitOver 6.0 GB')).toBeTruthy();
    rerender(settings(0));
    expect(screen.queryByText(/limitOver/)).toBeNull();
    // The last stream is larger by itself, so nothing is deleted.
    rerender(settings(1));
    expect(screen.queryByText(/limitOver/)).toBeNull();
  });

  it('writes sizes that can be compared', () => {
    expect([0, 0.25 * 1024 ** 2, 300 * 1024 ** 2, 1.5 * GB, 2048 * GB].map(readableBytes)).toEqual([
      '0 MB',
      '0.3 MB',
      '300 MB',
      '1.5 GB',
      '2.0 TB',
    ]);
  });
});

it.each(['recordingDiskFull', 'recordingFailed', 'recordingGap'] as const)(
  'explains the warning %s and leads to the recordings',
  code => {
    const text = describeWarning({ code, freeBytes: GB }, key => key);
    expect(text?.title).toBe(`Admin.Warnings.${code}`);
    expect(text?.fix?.href).toBe('/admin/recordings');
  },
);
