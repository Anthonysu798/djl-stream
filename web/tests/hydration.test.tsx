import { act } from '@testing-library/react';
import { Provider } from 'jotai';
import { ReactElement } from 'react';
import { TextEncoder } from 'util';
import { hydrateRoot } from 'react-dom/client';
import { BrowsePage } from '../components/platform/discover/BrowsePage/BrowsePage';
import { CategoryPage } from '../components/platform/discover/CategoryPage/CategoryPage';
import { SearchPage } from '../components/platform/discover/SearchPage/SearchPage';

// The renderer of the server wants what Node has and the test environment does not.
Object.assign(global, { TextEncoder });
const { renderToString } = jest.requireActual('react-dom/server');

const mockRouter = { pathname: '/', asPath: '/', query: {}, isReady: false, push: jest.fn() };
jest.mock('next/router', () => ({ useRouter: () => mockRouter }));
jest.mock('next/dynamic', () => () => () => null);

// The export does not know the address, and the browser knows it from the start.
test.each<[string, string, ReactElement]>([
  ['/browse', '/browse/', <BrowsePage key="browse" />],
  ['/category', '/category/music/', <CategoryPage key="category" />],
  ['/search', '/search/', <SearchPage key="search" />],
])('%s takes over the exported HTML', async (pathname, asPath, page) => {
  global.fetch = jest.fn(() => new Promise(() => undefined)) as unknown as typeof fetch;
  const app = <Provider>{page}</Provider>;
  Object.assign(mockRouter, { pathname, asPath: pathname, isReady: false });
  const container = document.createElement('div');
  container.innerHTML = renderToString(app);

  Object.assign(mockRouter, { asPath, isReady: true });
  const problems: unknown[] = [];
  const log = jest.spyOn(console, 'error').mockImplementation(() => undefined);
  await act(async () => {
    const root = hydrateRoot(container, app, { onRecoverableError: error => problems.push(error) });
    await Promise.resolve();
    return root;
  });
  log.mockRestore();
  expect(problems).toEqual([]);
});
