import { assertNoAdminFiles, linkedFiles } from '../build-scripts/generate-sw';

const chunk = (name: string) => `_next/static/chunks/${name}`;

test('finds the hashed files a page links to', () => {
  const page = [
    '<style data-href="/_next/static/chunks/inlined.css">a{}</style>',
    '<link rel="stylesheet" href="/_next/static/chunks/antd.css" data-n-g=""/>',
    '<link rel="icon" href="/favicon.ico"/>',
    '<script src="/ui-boot.js"></script>',
    '<script src="/_next/static/chunks/a-1.js" defer=""></script>',
  ].join('');
  expect(linkedFiles(page)).toEqual([chunk('antd.css'), chunk('a-1.js')]);
});

describe('the check that keeps admin files out of the precache', () => {
  const viewer = [chunk('shared.js'), chunk('viewer.js')];
  const admin = [chunk('shared.js'), chunk('settings.js')];

  test('allows what the viewer shares with the admin', () => {
    expect(() =>
      assertNoAdminFiles(
        viewer.map(f => `/${f}`),
        viewer,
        admin,
      ),
    ).not.toThrow();
  });

  test('refuses a file only the admin uses', () => {
    const precached = [...viewer, chunk('settings.js')].map(f => `/${f}`);
    expect(() => assertNoAdminFiles(precached, viewer, admin)).toThrow('settings.js');
  });

  test('refuses to pass when it finds nothing to check', () => {
    expect(() => assertNoAdminFiles([], viewer, viewer)).toThrow('no admin files');
  });
});
