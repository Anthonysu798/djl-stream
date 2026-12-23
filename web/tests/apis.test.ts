import {
  ADMIN_CSRF_HEADER,
  extractAPIErrorMessage,
  fetchData,
  getGithubRelease,
  upgradeVersionAvailable,
} from '../utils/apis';

describe('extractAPIErrorMessage', () => {
  test('prefers backend error field when present', () => {
    expect(
      extractAPIErrorMessage(400, {
        error: 'manifest.scripts requires the "http.serve" permission',
        message: 'generic message',
      }),
    ).toBe('manifest.scripts requires the "http.serve" permission');
  });

  test('falls back to backend message when error is absent', () => {
    expect(extractAPIErrorMessage(502, { message: 'registry unavailable' })).toBe(
      'registry unavailable',
    );
  });

  test('falls back to response text when body is not structured json', () => {
    expect(extractAPIErrorMessage(500, null, 'plain text failure')).toBe('plain text failure');
  });

  test('falls back to generic status when no detail exists', () => {
    expect(extractAPIErrorMessage(418, null, '')).toBe('An error has occurred: 418');
  });
});

describe('fetchData', () => {
  const originalFetch = global.fetch;

  afterEach(() => {
    global.fetch = originalFetch;
    jest.restoreAllMocks();
  });

  test('throws when a successful response contains invalid json', async () => {
    global.fetch = jest.fn().mockResolvedValue({
      ok: true,
      status: 200,
      text: async () => '<html>not json</html>',
    } as Response);

    await expect(fetchData('/api/admin/plugins/registry/install')).rejects.toThrow(
      'Invalid JSON response from server',
    );
  });

  test('adds CSRF protection to state-changing admin requests', async () => {
    global.fetch = jest.fn().mockResolvedValue({
      ok: true,
      status: 200,
      text: async () => '{}',
    } as Response);

    await fetchData('/api/admin/config/name', {
      method: 'POST',
      data: { value: 'DJL Stream' },
    });

    expect(global.fetch).toHaveBeenCalledWith(
      '/api/admin/config/name',
      expect.objectContaining({
        method: 'POST',
        headers: expect.objectContaining({ [ADMIN_CSRF_HEADER]: '1' }),
      }),
    );
  });
});

describe('upgrade check', () => {
  const originalFetch = global.fetch;
  const respondWith = (status: number, body: object) => {
    global.fetch = jest.fn().mockResolvedValue({
      ok: status < 400,
      status,
      json: async () => body,
    } as Response);
  };
  let log: jest.SpyInstance;

  beforeEach(() => {
    // The answer is kept for the visit, and must not reach the next test.
    sessionStorage.clear();
    log = jest.spyOn(console, 'log').mockImplementation(() => {});
  });

  afterEach(() => {
    global.fetch = originalFetch;
    jest.restoreAllMocks();
  });

  test('reads the releases of the DJL Stream repository', async () => {
    respondWith(200, { tag_name: 'v0.5.0' });

    await getGithubRelease();

    expect(global.fetch).toHaveBeenCalledWith(
      'https://api.github.com/repos/Anthonysu798/djl-stream/releases/latest',
      expect.anything(),
    );
  });

  test('offers a newer release and ignores the running one', async () => {
    respondWith(200, { tag_name: 'v0.5.0' });

    await expect(upgradeVersionAvailable('0.4.0')).resolves.toBe('0.5.0');
    await expect(upgradeVersionAvailable('0.5.0')).resolves.toBeNull();
  });

  test('stays quiet when nothing has been released yet', async () => {
    respondWith(404, { message: 'Not Found' });

    await expect(getGithubRelease()).resolves.toEqual({});
    await expect(upgradeVersionAvailable('0.4.0')).resolves.toBeNull();
    expect(log).not.toHaveBeenCalled();
  });

  test('offers nothing when the request fails', async () => {
    respondWith(500, {});

    await expect(upgradeVersionAvailable('0.4.0')).resolves.toBeNull();
    expect(log).toHaveBeenCalled();
  });

  test('asks again after a failed request', async () => {
    respondWith(500, {});
    await getGithubRelease();
    respondWith(200, { tag_name: 'v0.5.0' });

    await expect(upgradeVersionAvailable('0.4.0')).resolves.toBe('0.5.0');
  });
});
