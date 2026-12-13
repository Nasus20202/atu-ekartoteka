import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import {
  lazyPage,
  RefreshRoot,
  renderSegmentsAt,
  treeWith,
} from '@/platform/router/__tests__/segment-tree';
import { ErrorPageProps } from '@/platform/router/route-boundary';
import { type Segment } from '@/platform/router/segment';

const NotFoundPage = () => <p>Globalne 404</p>;

function ErrorPage({ error, reset }: ErrorPageProps) {
  return (
    <>
      <p>Błąd: {error.message}</p>
      <button onClick={reset}>ponów</button>
    </>
  );
}

const renderSegments = (path: string, tree: Segment) =>
  renderSegmentsAt(path, tree, { Root: RefreshRoot, NotFound: NotFoundPage });

let failing = false;

describe('segment errors', () => {
  beforeEach(() => {
    failing = false;
    vi.spyOn(console, 'error').mockImplementation(() => {});
  });

  it('shows the error page and renders the page again on retry', async () => {
    failing = true;
    await renderSegments(
      '/flaky',
      treeWith([
        {
          path: 'flaky',
          ErrorPage,
          page: lazyPage(() => {
            if (failing) throw new Error('boom');
            return <p>Działa</p>;
          }),
        },
      ])
    );
    expect(await screen.findByText('Błąd: boom')).toBeInTheDocument();

    failing = false;
    await userEvent.click(screen.getByText('ponów'));

    expect(await screen.findByText('Działa')).toBeInTheDocument();
  });

  it('wraps a thrown value that is not an Error', async () => {
    await renderSegments(
      '/thing',
      treeWith([
        {
          path: 'thing',
          ErrorPage,
          page: lazyPage(() => {
            throw 'tekst';
          }),
        },
      ])
    );

    expect(await screen.findByText('Błąd: tekst')).toBeInTheDocument();
  });

  it('passes an error up when the segment has only a not-found page', async () => {
    await renderSegments(
      '/x',
      treeWith([
        {
          path: 'x',
          ErrorPage,
          children: [
            {
              path: 'y',
              NotFound: () => <p>404</p>,
              page: lazyPage(() => {
                throw new Error('głęboko');
              }),
            },
          ],
        },
      ])
    );
    await renderSegments(
      '/x/y',
      treeWith([
        {
          path: 'x',
          ErrorPage,
          children: [
            {
              path: 'y',
              NotFound: () => <p>404</p>,
              page: lazyPage(() => {
                throw new Error('głęboko');
              }),
            },
          ],
        },
      ])
    );

    expect(await screen.findByText('Błąd: głęboko')).toBeInTheDocument();
  });
});
