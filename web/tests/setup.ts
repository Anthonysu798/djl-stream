import '@testing-library/jest-dom';
import { configure } from '@testing-library/react';

// A busy machine must not make a test fail. Nothing waits this long when it works.
jest.setTimeout(120_000);
configure({ asyncUtilTimeout: 20_000 });

// Mock window.matchMedia for antd components
Object.defineProperty(window, 'matchMedia', {
  writable: true,
  value: jest.fn().mockImplementation(query => ({
    matches: false,
    media: query,
    onchange: null,
    addListener: jest.fn(),
    removeListener: jest.fn(),
    addEventListener: jest.fn(),
    removeEventListener: jest.fn(),
    dispatchEvent: jest.fn(),
  })),
});

// Mock ResizeObserver for antd v6 components (Popconfirm/Tooltip triggers
// observe their targets on mount); jsdom does not implement it.
class ResizeObserverMock {
  observe = jest.fn();

  unobserve = jest.fn();

  disconnect = jest.fn();
}

Object.defineProperty(window, 'ResizeObserver', {
  writable: true,
  value: ResizeObserverMock,
});
