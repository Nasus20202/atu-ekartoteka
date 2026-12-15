import { createMemoryHistory, RouterProvider } from '@tanstack/react-router';
import { render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { createRouterOf } from '@/platform/router/create-router';
import { routeTree } from '@/routeTree.gen';

// The generated tree is rendered for real; only the layouts, the guard and the
// one page that fails are replaced, so the test needs no API.
vi.mock('@/platform/guards/route-guard', () => ({
  guardFor: () => () => undefined,
}));

vi.mock('@/pages/layout', async () => {
  const { Outlet } = await import('@tanstack/react-router');
  const { createElement } = await import('react');
  return { default: () => createElement(Outlet) };
});

vi.mock('@/pages/dashboard/layout', async () => {
  const { Outlet } = await import('@tanstack/react-router');
  const { createElement } = await import('react');
  return {
    default: () =>
      createElement('div', null, 'Układ panelu', createElement(Outlet)),
  };
});

vi.mock('@/pages/dashboard/charges/[apartmentId]/page', () => ({
  default: () => {
    throw new Error('Nie udało się wczytać opłat');
  },
}));

vi.mock('@/pages/dashboard/charges/[apartmentId]/error', async () => {
  const { createElement } = await import('react');
  return {
    default: ({ error }: { error: Error }) =>
      createElement('p', null, `Błąd opłat: ${error.message}`),
  };
});

async function renderAt(address: string) {
  const router = createRouterOf(
    routeTree,
    createMemoryHistory({ initialEntries: [address] })
  );
  await router.load();
  render(<RouterProvider router={router} />);
  return router;
}

describe('the generated route tree', () => {
  it('shows a failed page inside its layout, with the page boundary', async () => {
    await renderAt('/dashboard/charges/123');

    expect(
      await screen.findByText('Błąd opłat: Nie udało się wczytać opłat')
    ).toBeInTheDocument();
    expect(screen.getByText('Układ panelu')).toBeInTheDocument();
  });

  it('shows the not-found page for an address no route matches', async () => {
    await renderAt('/nie/ma/tej/strony');

    expect(
      await screen.findByText('Strona nie znaleziona')
    ).toBeInTheDocument();
  });
});
