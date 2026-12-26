import { ReactElement } from 'react';
import { TextEncoder } from 'util';
import { serverName } from '../components/ServerRendered/serverName';

jest.mock('next/router', () => ({
  useRouter: () => ({
    pathname: '/',
    asPath: '/',
    query: {},
    isReady: false,
    events: { on: jest.fn(), off: jest.fn() },
  }),
}));

const mockHead: ReactElement[] = [];
jest.mock('next/head', () => ({
  __esModule: true,
  default: ({ children }: { children: ReactElement }) => {
    mockHead.push(children);
    return null;
  },
}));

// The page as "next build" exports it. There is still a window here, so the
// name is tested on its own.
const exportHome = () => {
  global.TextEncoder = TextEncoder;
  const env = process.env as Record<string, string>;
  const { NODE_ENV } = env;
  env.NODE_ENV = 'production';
  try {
    /* eslint-disable @typescript-eslint/no-require-imports */
    const { default: Home } = require('../pages/index');
    const { renderToStaticMarkup } = require('react-dom/server');
    /* eslint-enable @typescript-eslint/no-require-imports */
    return {
      body: renderToStaticMarkup(Home.getLayout(<Home />)) as string,
      head: renderToStaticMarkup(<>{mockHead}</>) as string,
    };
  } finally {
    env.NODE_ENV = NODE_ENV;
  }
};

// The Go server reads this page as a template. Any other pair of curly brackets
// in it would keep the site from starting.
test('the exported home page holds only what the server fills in', () => {
  const { head, body } = exportHome();
  expect(body).toContain('role="search"');
  expect(body).not.toContain('{{');
  expect(new Set(head.match(/{{.*?}}/g))).toEqual(
    new Set(['{{.Nonce}}', '{{.ServerConfigJSON}}', '{{.StatusJSON}}']),
  );
  expect(head).toContain('rel="authorization_endpoint"');
});

test('the title is the name that the server filled in', () => {
  expect(serverName(undefined)).toBe('{{.Name}}');
  expect(serverName({ configHydration: '{"name":"Night Radio"}' })).toBe('Night Radio');
  expect(serverName({})).toBeUndefined();
});
