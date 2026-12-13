import { notFound, Outlet } from '@tanstack/react-router';
import { screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { useApiData } from '@/pages/dashboard/use-api-data';
import {
  lazyPage,
  RefreshRoot,
  renderSegmentsAt,
  treeWith,
} from '@/platform/router/__tests__/segment-tree';
import { redirectTo } from '@/platform/router/redirect';
import type { Segment } from '@/platform/router/segment';

type RouteLoader = NonNullable<Segment['loader']>;

const NotFoundPage = () => <p>Globalne 404</p>;

const renderSegments = (path: string, tree: Segment) =>
  renderSegmentsAt(path, tree, { Root: RefreshRoot, NotFound: NotFoundPage });

describe('segment pages', () => {
  beforeEach(() => {
    vi.spyOn(console, 'error').mockImplementation(() => {});
  });

  it('shows the nearest not-found page inside the layouts above it', async () => {
    const tree = treeWith([
      {
        path: 'items',
        Layout: () => (
          <section aria-label="items">
            <Outlet />
          </section>
        ),
        children: [
          {
            path: ':id',
            NotFound: () => <p>Brak pozycji</p>,
            page: lazyPage(() => <p>Pozycja</p>),
            children: [
              {
                path: 'missing',
                page: lazyPage(() => {
                  throw notFound();
                }),
              },
            ],
          },
        ],
      },
    ]);

    await renderSegments('/items/5/missing', tree);

    expect(await screen.findByText('Brak pozycji')).toBeInTheDocument();
    expect(screen.getByLabelText('items')).toContainElement(
      screen.getByText('Brak pozycji')
    );
  });

  it('shows the global not-found page for an address no segment has', async () => {
    await renderSegments('/no/such/page', treeWith([]));

    expect(await screen.findByText('Globalne 404')).toBeInTheDocument();
  });

  it('shows the global not-found page for a page without a not-found page', async () => {
    await renderSegments(
      '/gone',
      treeWith([
        {
          path: 'gone',
          page: lazyPage(() => {
            throw notFound();
          }),
        },
      ])
    );

    expect(await screen.findByText('Globalne 404')).toBeInTheDocument();
  });

  it('shows the not-found page when a read answers 404', async () => {
    global.fetch = vi.fn(async () => new Response(null, { status: 404 }));
    const ApiSection = () => {
      const { error } = useApiData('/api/missing');
      if (error) throw notFound();
      return <p>Dane</p>;
    };

    await renderSegments(
      '/api-missing',
      treeWith([{ path: 'api-missing', page: lazyPage(ApiSection) }])
    );

    expect(await screen.findByText('Globalne 404')).toBeInTheDocument();
  });

  it('follows redirectTo() in a loader with a replaced entry', async () => {
    const loader: RouteLoader = () => {
      throw redirectTo('/start');
    };
    const { router } = await renderSegments(
      '/moved',
      treeWith([
        { path: 'start', page: lazyPage(() => <p>Start</p>) },
        { path: 'moved', loader, page: lazyPage(() => <p>Moved</p>) },
      ])
    );

    expect(await screen.findByText('Start')).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/start');
  });
});
