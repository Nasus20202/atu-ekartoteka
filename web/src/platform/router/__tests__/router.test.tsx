import {
  createMemoryHistory,
  Outlet,
  RouterProvider,
} from '@tanstack/react-router';
import { act, cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';

import { renderRouted } from '@/__tests__/render-routed';
import { lazyPage, treeWith } from '@/platform/router/__tests__/segment-tree';
import { createSegmentRouter } from '@/platform/router/create-router';
import {
  useParams,
  usePathname,
  useSearchParams,
} from '@/platform/router/hooks';
import { Link } from '@/platform/router/link';
import type { Segment } from '@/platform/router/segment';
import { useRouter } from '@/platform/router/use-router';

function Where() {
  const pathname = usePathname();
  const search = useSearchParams();
  const params = useParams<{ id?: string }>();
  return (
    <p>
      {pathname}|{search.get('q') ?? '-'}|{params.id ?? '-'}
    </p>
  );
}

function Buttons() {
  const router = useRouter();
  return (
    <>
      <button onClick={() => router.push('/items/7?q=x')}>push</button>
      <button onClick={() => router.replace('/other', { scroll: false })}>
        replace
      </button>
      <button onClick={() => router.back()}>back</button>
      <button onClick={() => router.forward()}>forward</button>
      <button onClick={() => router.prefetch('/x')}>prefetch</button>
    </>
  );
}

const TREE: Segment = treeWith([
  { path: 'start', page: lazyPage(() => <p>Start</p>) },
  { path: 'other', page: lazyPage(() => <p>Other</p>) },
  { path: 'items/:id', page: lazyPage(() => <p>Pozycja</p>) },
]);

async function renderTreeAt(path: string, tree: Segment = TREE) {
  const history = createMemoryHistory({ initialEntries: [path] });
  const router = createSegmentRouter({
    tree,
    NotFound: () => <p>Globalne 404</p>,
    Root: () => (
      <>
        <Buttons />
        <Where />
        <Outlet />
      </>
    ),
    history,
  });
  await act(async () => {
    render(<RouterProvider router={router} />);
    await router.load();
  });
  return router;
}

describe('router hooks and navigation', () => {
  it('reads the path, the query and the params', async () => {
    await renderTreeAt('/items/5?q=abc');

    expect(await screen.findByText('/items/5|abc|5')).toBeInTheDocument();
    expect(screen.getByText('Pozycja')).toBeInTheDocument();
  });

  it('pushes, replaces and moves through the history', async () => {
    const router = await renderTreeAt('/start');
    await screen.findByText('Start');

    await userEvent.click(screen.getByText('push'));
    expect(await screen.findByText('/items/7|x|7')).toBeInTheDocument();

    await userEvent.click(screen.getByText('replace'));
    expect(await screen.findByText('Other')).toBeInTheDocument();

    await userEvent.click(screen.getByText('back'));
    expect(await screen.findByText('Start')).toBeInTheDocument();

    await userEvent.click(screen.getByText('forward'));
    expect(await screen.findByText('Other')).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/other');

    await userEvent.click(screen.getByText('prefetch'));
    expect(router.state.location.pathname).toBe('/other');
  });

  it.each([
    '//evil.example/phish',
    'https://evil.example/phish',
    '/\\evil.example',
    'javascript:alert(1)',
  ])('sends the foreign target %s to the home page', async (target) => {
    const Foreign = () => {
      const router = useRouter();
      return (
        <>
          <button onClick={() => router.push(target)}>foreign push</button>
          <button onClick={() => router.replace(target)}>
            foreign replace
          </button>
        </>
      );
    };
    const tree = treeWith([{ path: 'start', page: lazyPage(Foreign) }]);

    for (const action of ['foreign push', 'foreign replace']) {
      const router = await renderTreeAt('/start', tree);
      const navigate = vi.spyOn(router, 'navigate').mockResolvedValue();
      await userEvent.click(await screen.findByText(action));

      expect(navigate).toHaveBeenCalledWith(
        expect.objectContaining({ to: '/' })
      );
      cleanup();
    }
  });

  it('keeps one router object across renders', async () => {
    const seen = new Set<unknown>();
    const Probe = () => {
      seen.add(useRouter());
      return null;
    };
    const router = await renderTreeAt(
      '/start',
      treeWith([{ path: 'start', page: lazyPage(Probe) }])
    );
    await act(() => router.navigate({ to: '/start', search: { q: '1' } }));

    expect(seen.size).toBe(1);
  });

  it('renders a link as a client navigation that keeps the anchor attributes', async () => {
    await renderRouted(
      <>
        <Link href="/next?x=1" className="underline" prefetch={false}>
          dalej
        </Link>
        <Link href="/stay" replace scroll={false}>
          zamień
        </Link>
      </>,
      { routes: { '/next': <p>Następna</p>, '/stay': <p>Zamieniona</p> } }
    );

    const link = screen.getByRole('link', { name: 'dalej' });
    expect(link).toHaveAttribute('href', '/next?x=1');
    expect(link).toHaveClass('underline');

    await userEvent.click(link);
    expect(await screen.findByText('Następna')).toBeInTheDocument();
  });

  it('is a plain anchor outside a router', () => {
    render(
      <Link href="/privacy" replace scroll={false} prefetch>
        Polityka
      </Link>
    );

    const link = screen.getByRole('link', { name: 'Polityka' });
    expect(link).toHaveAttribute('href', '/privacy');
    expect(link).not.toHaveAttribute('replace');
  });
});
