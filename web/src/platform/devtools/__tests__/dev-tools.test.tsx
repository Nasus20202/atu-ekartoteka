import { screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { renderRouted } from '@/__tests__/render-routed';

// The real panels poll the query cache and need a browser; a marker stands in for them.
vi.mock('@tanstack/react-query-devtools', () => ({
  ReactQueryDevtools: ({ initialIsOpen }: { initialIsOpen?: boolean }) => (
    <div data-testid="query-devtools" data-open={String(initialIsOpen)} />
  ),
}));

vi.mock('@tanstack/react-router-devtools', () => ({
  TanStackRouterDevtools: ({ initialIsOpen }: { initialIsOpen?: boolean }) => (
    <div data-testid="router-devtools" data-open={String(initialIsOpen)} />
  ),
}));

async function loadDevTools(dev: boolean) {
  vi.stubEnv('DEV', dev);
  vi.resetModules();
  const { DevTools } = await import('@/platform/devtools/dev-tools');
  return DevTools;
}

describe('DevTools', () => {
  afterEach(() => {
    vi.unstubAllEnvs();
  });

  it('renders nothing outside development', async () => {
    const DevTools = await loadDevTools(false);

    const { container } = await renderRouted(<DevTools />);

    expect(container).toBeEmptyDOMElement();
    expect(screen.queryByTestId('query-devtools')).not.toBeInTheDocument();
  });

  it('mounts the query and router devtools, closed, in development', async () => {
    const DevTools = await loadDevTools(true);

    await renderRouted(<DevTools />);

    await waitFor(() =>
      expect(screen.getByTestId('query-devtools')).toHaveAttribute(
        'data-open',
        'false'
      )
    );
    expect(screen.getByTestId('router-devtools')).toHaveAttribute(
      'data-open',
      'false'
    );
  });
});
