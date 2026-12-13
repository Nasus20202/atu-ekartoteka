import '@testing-library/jest-dom/vitest';

import {
  CompressionStream,
  DecompressionStream,
  ReadableStream,
  TransformStream,
  WritableStream,
} from 'node:stream/web';

import { configure } from '@testing-library/react';
import { beforeEach, vi } from 'vitest';

// findBy/waitFor defaults must survive a machine running the Go suite in
// parallel: ten seconds is still a hard fail for a genuinely stuck render.
configure({ asyncUtilTimeout: 10_000 });

import {
  createQueryClient,
  getQueryClient,
  setQueryClient,
} from '@/platform/api/query-client';

/**
 * Every test starts with a fresh query client, which the singleton that
 * non-React code (and the router) reads is set to, so one test's cached reads
 * are not seen by the next. Renders share that client.
 */
vi.mock('@testing-library/react', async (importOriginal) => {
  const rtl = await importOriginal<typeof import('@testing-library/react')>();
  const React = await import('react');
  const { QueryClientProvider } = await import('@tanstack/react-query');

  // The client of this test: set before each test, shared with the router's loaders
  function QueryTestWrapper({ children }: { children: React.ReactNode }) {
    return React.createElement(
      QueryClientProvider,
      { client: getQueryClient() },
      children
    );
  }

  const withQueryWrapper =
    (wrapper?: React.ComponentType<{ children: React.ReactNode }>) =>
    // eslint-disable-next-line react/display-name
    ({ children }: { children: React.ReactNode }) =>
      React.createElement(
        QueryTestWrapper,
        null,
        wrapper ? React.createElement(wrapper, null, children) : children
      );

  return {
    ...rtl,
    render: (
      ui: Parameters<typeof rtl.render>[0],
      options?: Parameters<typeof rtl.render>[1]
    ) =>
      rtl.render(ui, {
        ...options,
        wrapper: withQueryWrapper(options?.wrapper),
      }),
    renderHook: <TProps, TResult>(
      callback: Parameters<typeof rtl.renderHook<TProps, TResult>>[0],
      options?: Parameters<typeof rtl.renderHook<TProps, TResult>>[1]
    ) =>
      rtl.renderHook(callback, {
        ...options,
        wrapper: withQueryWrapper(options?.wrapper),
      }),
  };
});

// The VM-based pools (vmForks, vmThreads) run each file in a bare V8 context,
// which does not inherit Node's web-stream globals. jsdom's Blob/File rely on them.
const webStreamGlobals = {
  ReadableStream,
  WritableStream,
  TransformStream,
  CompressionStream,
  DecompressionStream,
};

for (const [name, value] of Object.entries(webStreamGlobals)) {
  if (!(name in globalThis)) {
    Object.defineProperty(globalThis, name, { value, writable: true });
  }
}

/** Browser APIs that jsdom lacks; files that run in Node have no window. */
function mockMissingBrowserApis() {
  Object.defineProperty(window, 'matchMedia', {
    writable: true,
    value: (query: string) => ({
      matches: false,
      media: query,
      onchange: null,
      addListener: () => {},
      removeListener: () => {},
      addEventListener: () => {},
      removeEventListener: () => {},
      dispatchEvent: () => {},
    }),
  });

  // jsdom does not implement scrolling and logs a "Not implemented" error for it
  Object.defineProperty(window, 'scrollTo', {
    writable: true,
    value: () => {},
  });

  class ResizeObserverMock {
    observe() {}

    unobserve() {}

    disconnect() {}
  }

  globalThis.ResizeObserver = ResizeObserverMock;

  Object.defineProperty(HTMLElement.prototype, 'getBoundingClientRect', {
    configurable: true,
    value() {
      return {
        width: 800,
        height: 320,
        top: 0,
        right: 800,
        bottom: 320,
        left: 0,
        x: 0,
        y: 0,
        toJSON() {
          return this;
        },
      };
    },
  });
}

if (typeof window !== 'undefined') {
  mockMissingBrowserApis();
}

beforeEach(() => {
  setQueryClient(createQueryClient());
});
