import { act, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { describe, expect, it, vi } from 'vitest';

import { Link } from '@/platform/router';
import { prefetchPage, type Segment, toRoute } from '@/platform/router/segment';
import { useRouter } from '@/platform/router/use-router';

const lazyPage = (text: string) => async () => ({
  default: () => <p>{text}</p>,
});

function PrefetchButtons() {
  const router = useRouter();
  return (
    <>
      <Link href="/items/7">item seven</Link>
      <Link href="/plain">plain</Link>
      <Link href="/plain" prefetch={false}>
        no prefetch
      </Link>
      <button onClick={() => router.prefetch('/items/9')}>warm nine</button>
    </>
  );
}

async function renderTree() {
  const itemLoader = vi.fn(lazyPage('Item'));
  const plainLoader = vi.fn(lazyPage('Plain'));
  const tree: Segment = {
    page: lazyPage('Home'),
    children: [
      { path: 'start', page: async () => ({ default: PrefetchButtons }) },
      {
        path: 'items',
        children: [{ path: '{id}', page: itemLoader }],
      },
      { path: 'plain', page: plainLoader },
    ],
  };
  const router = createMemoryRouter([toRoute(tree)], {
    initialEntries: ['/start'],
  });
  await act(async () => {
    render(<RouterProvider router={router} />);
  });
  return { itemLoader, plainLoader };
}

describe('intent prefetching', () => {
  it('loads the route chunk on hover and on focus, before navigation', async () => {
    const { itemLoader } = await renderTree();

    await userEvent.hover(await screen.findByText('item seven'));
    expect(itemLoader).toHaveBeenCalled();

    itemLoader.mockClear();
    screen.getByText('item seven').focus();
    expect(itemLoader).toHaveBeenCalled();
  });

  it('router.prefetch warms a parametrized route by concrete path', async () => {
    const { itemLoader } = await renderTree();

    await userEvent.click(screen.getByText('warm nine'));
    expect(itemLoader).toHaveBeenCalled();
  });

  it('prefetch={false} opts out, and unknown paths are a no-op', async () => {
    const { plainLoader } = await renderTree();

    await userEvent.hover(screen.getByText('no prefetch'));
    expect(plainLoader).not.toHaveBeenCalled();

    expect(() => prefetchPage('/no/such/route')).not.toThrow();
    await userEvent.hover(screen.getByText('plain'));
    expect(plainLoader).toHaveBeenCalled();
  });
});
