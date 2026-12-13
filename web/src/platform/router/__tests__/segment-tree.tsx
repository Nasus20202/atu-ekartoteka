import {
  createMemoryHistory,
  Outlet,
  RouterProvider,
} from '@tanstack/react-router';
import { act, render, type RenderResult } from '@testing-library/react';
import type { ComponentType, ReactNode } from 'react';

import { createSegmentRouter } from '@/platform/router/create-router';
import { type Segment } from '@/platform/router/segment';
import { useRouter } from '@/platform/router/use-router';

/** A page that renders `Page`, loaded on demand as the app loads its pages. */
export const lazyPage =
  (Page: () => ReactNode) => async (): Promise<{ default: ComponentType }> => ({
    default: Page as ComponentType,
  });

/** The tree of a test: the pages under the root, with the segments of the app. */
export function treeWith(children: Segment[]): Segment {
  return { id: 'tree', children };
}

export interface RenderSegmentsOptions {
  /** The root layout, as the app's providers are */
  Root?: ComponentType;
  /** The page of an address no segment has */
  NotFound?: ComponentType;
}

/** Renders a segment tree at an address, once its first load has finished. */
export async function renderSegmentsAt(
  path: string,
  tree: Segment,
  { Root, NotFound = () => null }: RenderSegmentsOptions = {}
) {
  const router = createSegmentRouter({
    tree,
    Root,
    NotFound,
    history: createMemoryHistory({ initialEntries: [path] }),
  });
  let view!: RenderResult;
  await act(async () => {
    view = render(<RouterProvider router={router} />);
    await router.load();
  });
  return Object.assign(view, { router });
}

/** A root layout with a button that refreshes every read of the app. */
export function RefreshRoot() {
  const router = useRouter();
  return (
    <>
      <button onClick={() => router.refresh()}>refresh</button>
      <Outlet />
    </>
  );
}
