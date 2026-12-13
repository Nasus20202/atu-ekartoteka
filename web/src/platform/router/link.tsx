import { Link as RouterLink, useRouter } from '@tanstack/react-router';
import type { AnchorHTMLAttributes, Ref } from 'react';

import { toLocation } from '@/platform/router/location';

export interface LinkProps extends Omit<
  AnchorHTMLAttributes<HTMLAnchorElement>,
  'href'
> {
  href: string;
  /** Replaces the current history entry instead of adding one. */
  replace?: boolean;
  /** `false` keeps the scroll position, as in `next/link`. */
  scroll?: boolean;
  /**
   * `false` opts out of intent prefetching: by default, hovering or
   * focusing the link loads the target's route chunk and data.
   */
  prefetch?: boolean | null;
  /** Match only the exact path when deciding the active state. */
  activeOptions?: { exact?: boolean };
  ref?: Ref<HTMLAnchorElement>;
}

/** `next/link` on TanStack Router: a client navigation for paths of this app. */
export function Link({
  href,
  replace,
  scroll,
  prefetch,
  activeOptions,
  ...anchorProps
}: LinkProps) {
  const router = useRouter({ warn: false });

  // Outside a router (a component rendered on its own) it is a plain anchor
  if (!router) {
    return <a href={href} {...anchorProps} />;
  }

  const target = toLocation(href);
  return (
    <RouterLink
      to={target.to}
      search={target.search}
      hash={target.hash}
      replace={replace}
      resetScroll={scroll !== false}
      preload={prefetch === false ? false : undefined}
      activeOptions={activeOptions}
      {...anchorProps}
    />
  );
}
