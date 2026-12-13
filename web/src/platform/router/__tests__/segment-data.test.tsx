import { useQuery } from '@tanstack/react-query';
import { useSearch } from '@tanstack/react-router';
import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { apiKey } from '@/platform/api/api-keys';
import { getQueryClient } from '@/platform/api/query-client';
import {
  lazyPage,
  RefreshRoot,
  renderSegmentsAt,
  treeWith,
} from '@/platform/router/__tests__/segment-tree';
import { pagePatterns, type Segment } from '@/platform/router/segment';

type RouteLoader = NonNullable<Segment['loader']>;

const NotFoundPage = () => <p>Globalne 404</p>;

const renderSegments = (path: string, tree: Segment) =>
  renderSegmentsAt(path, tree, { Root: RefreshRoot, NotFound: NotFoundPage });

describe('segment loaders, search and refresh', () => {
  beforeEach(() => {
    vi.spyOn(console, 'error').mockImplementation(() => {});
  });

  it('warms the reads of a page in its loader before the page renders', async () => {
    const loader: RouteLoader = ({ context }) =>
      context.queryClient.ensureQueryData({
        queryKey: apiKey('/api/warm'),
        queryFn: async () => 'ciepłe',
      });
    const Warm = () => {
      const { data } = useQuery({
        queryKey: apiKey('/api/warm'),
        queryFn: async () => 'zimne',
        staleTime: Infinity,
      });
      return <p>Odczyt: {data}</p>;
    };

    await renderSegments(
      '/warm',
      treeWith([{ path: 'warm', loader, page: lazyPage(Warm) }])
    );

    expect(await screen.findByText('Odczyt: ciepłe')).toBeInTheDocument();
    expect(getQueryClient().getQueryData(apiKey('/api/warm'))).toBe('ciepłe');
  });

  it('validates the search of a segment for the pages below it', async () => {
    const Page = () => {
      const { page } = useSearch({ strict: false });
      return <p>Strona {page}</p>;
    };

    await renderSegments(
      '/list?page=3',
      treeWith([
        {
          path: 'list',
          validateSearch: (search) => ({ page: Number(search.page ?? 1) }),
          page: lazyPage(Page),
        },
      ])
    );

    expect(await screen.findByText('Strona 3')).toBeInTheDocument();
  });

  it('revalidates every read on refresh', async () => {
    let calls = 0;
    const Plain = () => {
      const { data } = useQuery({
        queryKey: apiKey('/api/plain'),
        queryFn: async () => ++calls,
      });
      return <p>Odczyt: {data}</p>;
    };
    await renderSegments(
      '/p',
      treeWith([{ path: 'p', page: lazyPage(Plain) }])
    );
    expect(await screen.findByText('Odczyt: 1')).toBeInTheDocument();

    await userEvent.click(screen.getByText('refresh'));

    expect(await screen.findByText('Odczyt: 2')).toBeInTheDocument();
  });

  it('lists the page patterns of a tree', () => {
    expect(
      pagePatterns(
        treeWith([
          {
            path: 'items',
            page: lazyPage(() => null),
            children: [{ path: ':id', page: lazyPage(() => null) }],
          },
          { path: '*', page: lazyPage(() => null) },
        ])
      )
    ).toEqual(['/items', '/items/:id', '/*']);
  });
});
