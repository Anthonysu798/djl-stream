import { act, render } from '@testing-library/react';
import { RouteProgress } from '../components/platform/Shell/RouteProgress';

const mockListeners: Record<string, () => void> = {};
const mockRouter = {
  events: {
    on: (name: string, listener: () => void) => {
      mockListeners[name] = listener;
    },
    off: jest.fn(),
  },
};
jest.mock('next/router', () => ({ useRouter: () => mockRouter }));

test.each(['routeChangeComplete', 'routeChangeError'])(
  'shows that the next page is on its way until %s',
  end => {
    const { container } = render(<RouteProgress />);
    expect(container).toBeEmptyDOMElement();
    act(() => mockListeners.routeChangeStart());
    expect(container).not.toBeEmptyDOMElement();
    act(() => mockListeners[end]());
    expect(container).toBeEmptyDOMElement();
  },
);
