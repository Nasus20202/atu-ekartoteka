import { useQuery } from '@tanstack/react-query';
import { act, cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Suspense } from 'react';
import { createMemoryRouter, Outlet, RouterProvider } from 'react-router';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { useApiData } from '@/pages/dashboard/use-api-data';
import { apiKey } from '@/platform/api/api-keys';
import { Link } from '@/platform/router';
import {
  useParams,
  usePathname,
  useSearchParams,
} from '@/platform/router/hooks';
import type { ErrorPageProps } from '@/platform/router/route-boundary';
import { pagePatterns, type Segment, toRoute } from '@/platform/router/segment';
import { notFound, redirect } from '@/platform/router/signals';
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
      <button onClick={() => router.refresh()}>refresh</button>
      <button onClick={() => router.prefetch('/x')}>prefetch</button>
    </>
  );
}

const Throws = ({ what }: { what: () => never }) => {
  what();
  return null;
};

const lazyPage = (Page: () => React.ReactNode) => async () => ({
  default: Page,
});

function ErrorPage({ error, reset }: ErrorPageProps) {
  return (
    <>
      <p>Błąd: {error.message}</p>
      <button onClick={reset}>ponów</button>
    </>
  );
}

let failing = false;

const TREE: Segment = {
  Layout: () => (
    <>
      <Buttons />
      <Where />
      <Outlet />
    </>
  ),
  NotFound: () => <p>Globalne 404</p>,
  ErrorPage,
  children: [
    { path: 'start', page: lazyPage(() => <p>Start</p>) },
    { path: 'other', page: lazyPage(() => <p>Other</p>) },
    {
      path: 'items',
      Layout: () => (
        <section aria-label="items">
          <Outlet />
        </section>
      ),
      page: lazyPage(() => <p>Lista</p>),
      children: [
        {
          path: ':id',
          NotFound: () => <p>Brak pozycji</p>,
          page: lazyPage(() => <p>Pozycja</p>),
          children: [
            {
              path: 'missing',
              page: lazyPage(() => <Throws what={notFound} />),
            },
          ],
        },
      ],
    },
    { path: 'gone', page: lazyPage(() => <Throws what={notFound} />) },
    {
      path: 'moved',
      page: lazyPage(() => <Throws what={() => redirect('/start')} />),
    },
    {
      path: 'flaky',
      page: lazyPage(() => {
        if (failing) throw new Error('boom');
        return <p>Działa</p>;
      }),
    },
    {
      path: 'thing',
      page: lazyPage(() => {
        throw 'tekst';
      }),
    },
    {
      path: 'api-missing',
      page: lazyPage(() => (
        <Suspense fallback={null}>
          <ApiSection />
        </Suspense>
      )),
    },
    { path: '*', page: lazyPage(() => <Throws what={notFound} />) },
  ],
};

function ApiSection() {
  const { error } = useApiData('/api/missing');
  if (error) throw notFound();
  return <p>Dane</p>;
}

async function renderAt(path: string, tree: Segment = TREE) {
  const router = createMemoryRouter([toRoute(tree)], {
    initialEntries: [path],
  });
  await act(async () => {
    render(<RouterProvider router={router} />);
  });
  return router;
}

describe('router shim', () => {
  beforeEach(() => {
    failing = false;
    vi.spyOn(console, 'error').mockImplementation(() => {});
  });

  it('reads the path, the query and the params', async () => {
    await renderAt('/items/5?q=abc');

    expect(await screen.findByText('/items/5|abc|5')).toBeInTheDocument();
    expect(screen.getByText('Pozycja')).toBeInTheDocument();
  });

  it('pushes, replaces and moves through the history', async () => {
    const router = await renderAt('/start');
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
  ])('opens the home page instead of the foreign target %s', async (target) => {
    const Foreign = () => {
      const router = useRouter();
      return (
        <>
          <button onClick={() => router.push(target)}>push</button>
          <button onClick={() => router.replace(target)}>replace</button>
        </>
      );
    };
    const tree: Segment = {
      page: lazyPage(() => <p>Strona główna</p>),
      children: [{ path: 'start', page: lazyPage(Foreign) }],
    };

    for (const action of ['push', 'replace']) {
      const router = await renderAt('/start', tree);
      await userEvent.click(await screen.findByText(action));

      expect(await screen.findByText('Strona główna')).toBeInTheDocument();
      expect(router.state.location.pathname).toBe('/');
      cleanup();
    }
  });

  it('redirects to the home page instead of a foreign target', async () => {
    const router = await renderAt('/go', {
      ErrorPage,
      page: lazyPage(() => <p>Strona główna</p>),
      children: [
        {
          path: 'go',
          page: lazyPage(() => (
            <Throws what={() => redirect('//evil.example/phish')} />
          )),
        },
      ],
    });

    expect(await screen.findByText('Strona główna')).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/');
  });

  it('keeps one router object across renders', async () => {
    const seen = new Set<unknown>();
    const Probe = () => {
      seen.add(useRouter());
      return <Where />;
    };
    const router = await renderAt('/a', {
      Layout: Probe,
      children: [{ path: '*', page: lazyPage(() => null) }],
    });
    await act(() => router.navigate('/b?q=1'));

    expect(await screen.findByText('/b|1|-')).toBeInTheDocument();
    expect(seen.size).toBe(1);
  });

  it('shows the nearest not-found page inside the layouts above it', async () => {
    await renderAt('/items/5/missing');

    expect(await screen.findByText('Brak pozycji')).toBeInTheDocument();
    expect(screen.getByLabelText('items')).toContainElement(
      screen.getByText('Brak pozycji')
    );
    expect(screen.queryByText('Globalne 404')).not.toBeInTheDocument();
  });

  it('passes notFound() up to the root when the segment has no page for it', async () => {
    await renderAt('/gone');
    expect(await screen.findByText('Globalne 404')).toBeInTheDocument();
  });

  it('shows the global not-found page for an unknown address', async () => {
    await renderAt('/no/such/page');
    expect(await screen.findByText('Globalne 404')).toBeInTheDocument();
  });

  it('shows the not-found page when a read answers 404', async () => {
    global.fetch = vi.fn(async () => new Response(null, { status: 404 }));

    await renderAt('/api-missing');

    expect(await screen.findByText('Globalne 404')).toBeInTheDocument();
  });

  it('follows redirect() with a replaced entry', async () => {
    const router = await renderAt('/moved');

    expect(await screen.findByText('Start')).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/start');
  });

  it('shows the error page and renders the page again on reset', async () => {
    failing = true;
    await renderAt('/flaky');
    expect(await screen.findByText('Błąd: boom')).toBeInTheDocument();

    failing = false;
    await userEvent.click(screen.getByText('ponów'));

    expect(await screen.findByText('Działa')).toBeInTheDocument();
  });

  it('wraps a thrown value that is not an Error', async () => {
    await renderAt('/thing');
    expect(await screen.findByText('Błąd: tekst')).toBeInTheDocument();
  });

  it('passes an error up when the segment has only a not-found page', async () => {
    await renderAt('/x', {
      ErrorPage,
      children: [
        {
          path: 'x',
          NotFound: () => <p>404</p>,
          page: lazyPage(() => {
            throw new Error('głęboko');
          }),
        },
      ],
    });

    expect(await screen.findByText('Błąd: głęboko')).toBeInTheDocument();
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
    await renderAt('/p', {
      Layout: () => (
        <>
          <Buttons />
          <Outlet />
        </>
      ),
      children: [{ path: 'p', page: lazyPage(Plain) }],
    });
    expect(await screen.findByText('Odczyt: 1')).toBeInTheDocument();

    await userEvent.click(screen.getByText('refresh'));

    expect(await screen.findByText('Odczyt: 2')).toBeInTheDocument();
  });

  it('lists the page patterns of a tree and wraps pages', async () => {
    expect(pagePatterns(TREE)).toEqual([
      '/start',
      '/other',
      '/items',
      '/items/:id',
      '/items/:id/missing',
      '/gone',
      '/moved',
      '/flaky',
      '/thing',
      '/api-missing',
      '/*',
    ]);
    expect(pagePatterns({ page: lazyPage(() => null) })).toEqual(['/']);

    const wrapped: string[] = [];
    await renderAt('/a/b', {
      wrapPage: (Page, pattern) => {
        wrapped.push(pattern);
        return Page;
      },
      children: [
        {
          path: 'a',
          children: [{ path: 'b', page: lazyPage(() => <p>B</p>) }],
        },
      ],
    });

    expect(await screen.findByText('B')).toBeInTheDocument();
    expect(wrapped).toEqual(['/a/b']);
  });
});

describe('Link', () => {
  it('navigates on the client and keeps anchor attributes', async () => {
    const router = createMemoryRouter(
      [
        {
          path: '/',
          element: (
            <>
              <Link href="/next?x=1" className="underline" prefetch={false}>
                dalej
              </Link>
              <Link href="/stay" replace scroll={false}>
                zamień
              </Link>
            </>
          ),
        },
        { path: '/next', element: <p>Następna</p> },
        { path: '/stay', element: <p>Zamieniona</p> },
      ],
      { initialEntries: ['/'] }
    );
    render(<RouterProvider router={router} />);

    const link = screen.getByRole('link', { name: 'dalej' });
    expect(link).toHaveAttribute('href', '/next?x=1');
    expect(link).toHaveClass('underline');
    expect(link).not.toHaveAttribute('prefetch');

    await userEvent.click(link);
    expect(await screen.findByText('Następna')).toBeInTheDocument();

    await act(() => router.navigate(-1));
    await userEvent.click(await screen.findByRole('link', { name: 'zamień' }));
    expect(await screen.findByText('Zamieniona')).toBeInTheDocument();
    expect(router.state.historyAction).toBe('REPLACE');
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
