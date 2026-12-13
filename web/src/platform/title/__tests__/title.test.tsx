import {
  createMemoryHistory,
  Outlet,
  RouterProvider,
} from '@tanstack/react-router';
import { act, render, type RenderResult } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { lazyPage, treeWith } from '@/platform/router/__tests__/segment-tree';
import { createSegmentRouter } from '@/platform/router/create-router';
import { useDocumentTitle } from '@/platform/title';
import { findRoute, findRouteByPattern, ROUTES } from '@/platform/title/routes';
import { useRouteTitle } from '@/platform/title/use-document-title';

function Layout() {
  useRouteTitle();
  return <Outlet />;
}

function Dynamic({ title }: { title?: string | null }) {
  useDocumentTitle(title);
  return null;
}

function routerAt(path: string, element: React.ReactNode = null) {
  return createSegmentRouter({
    tree: treeWith([{ path: '*', page: lazyPage(() => element) }]),
    Root: Layout,
    NotFound: () => null,
    history: createMemoryHistory({ initialEntries: [path] }),
  });
}

async function mount(path: string, element?: React.ReactNode) {
  const router = routerAt(path, element);
  let view!: RenderResult;
  await act(async () => {
    view = render(<RouterProvider router={router} />);
    await router.load();
  });
  return { router, view };
}

describe('route table', () => {
  it('finds a route by its pattern and by a matching path', () => {
    expect(findRouteByPattern('/login')?.title).toBe('Logowanie');
    expect(findRouteByPattern('/nope')).toBeUndefined();
    expect(findRoute('/admin/apartments/h1/a1')?.pattern).toBe(
      '/admin/apartments/:hoaId/:apartmentId'
    );
    expect(findRoute('/dashboard/votings/confirm/abc')?.pattern).toBe(
      '/dashboard/votings/confirm/:token'
    );
    expect(findRoute('/no-such-page')).toBeUndefined();
  });

  it('has unique patterns', () => {
    const patterns = ROUTES.map((route) => route.pattern);
    expect(new Set(patterns).size).toBe(patterns.length);
  });
});

describe('document title', () => {
  it('follows the matched route on every navigation', async () => {
    const { router } = await mount('/login');
    expect(document.title).toBe('Logowanie | ATU Ekartoteka');

    await act(() => router.navigate({ to: '/dashboard' }));
    expect(document.title).toBe('ATU Ekartoteka');

    await act(() => router.navigate({ to: '/admin/users/management' }));
    expect(document.title).toBe('Zarządzanie kontami | ATU Ekartoteka');

    await act(() => router.navigate({ to: '/no-such-page' }));
    expect(document.title).toBe('Strona nie znaleziona | ATU Ekartoteka');
  });

  it('lets a page set a dynamic title and gives the route title back', async () => {
    const { view } = await mount(
      '/admin/apartments/h1',
      <Dynamic title={null} />
    );
    expect(document.title).toBe('Mieszkania wspólnoty | ATU Ekartoteka');

    view.unmount();
    const second = await mount(
      '/admin/apartments/h1',
      <>
        <Dynamic title="Wspólnota Lipowa" />
        <Dynamic title="Coś poszło nie tak!" />
      </>
    );
    expect(document.title).toBe('Coś poszło nie tak! | ATU Ekartoteka');

    second.view.unmount();
    await mount('/admin/apartments/h1');
    expect(document.title).toBe('Mieszkania wspólnoty | ATU Ekartoteka');
  });

  it('falls back to the earlier dynamic title when the later one unmounts', () => {
    const Both = ({ error }: { error: boolean }) => (
      <>
        <Dynamic title="Wspólnota Lipowa" />
        {error && <Dynamic title="Wystąpił błąd" />}
      </>
    );
    const view = render(<Both error />);
    expect(document.title).toBe('Wystąpił błąd | ATU Ekartoteka');

    view.rerender(<Both error={false} />);
    expect(document.title).toBe('Wspólnota Lipowa | ATU Ekartoteka');
  });
});
