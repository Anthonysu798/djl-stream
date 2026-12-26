import { adminDestination, signIn } from '../utils/adminSession';

const answerWith = (status: number) => {
  global.fetch = jest.fn().mockResolvedValue({
    ok: status === 200,
    status,
  }) as never;
};

describe('adminDestination', () => {
  test.each([
    ['/admin/logs/?level=1', '/admin/logs/?level=1'],
    ['/admin/authorize/?client_id=a', '/admin/authorize/?client_id=a'],
    ['/api/admin/status', '/admin/'],
    ['https://', '/admin/'],
    [null, '/admin/'],
    ['/', '/admin/'],
    ['//evil.example/admin/', '/admin/'],
    ['https://evil.example/admin/', '/admin/'],
    ['/\\evil.example/admin/', '/admin/'],
    ['/admin/../../evil', '/admin/'],
    ['javascript:alert(1)', '/admin/'],
    ['/admin/login/?next=/admin/', '/admin/'],
  ])('%s leads to %s', (next, expected) => {
    expect(adminDestination(next)).toBe(expected);
  });
});

describe('signIn', () => {
  test('tells the possible answers apart', async () => {
    answerWith(200);
    expect(await signIn('right')).toEqual({ type: 'ok' });
    answerWith(401);
    expect(await signIn('wrong')).toEqual({ type: 'wrongPassword' });
    answerWith(429);
    expect(await signIn('right')).toEqual({ type: 'tooMany' });
    answerWith(500);
    expect(await signIn('right')).toEqual({ type: 'unreachable' });
    global.fetch = jest.fn().mockRejectedValue(new Error('offline')) as never;
    expect(await signIn('right')).toEqual({ type: 'unreachable' });
  });
});
