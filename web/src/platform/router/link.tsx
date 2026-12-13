import type { AnchorHTMLAttributes, FocusEvent, MouseEvent, Ref } from 'react';
import { Link as RouterLink, useInRouterContext } from 'react-router';

import { prefetchPage } from '@/platform/router/segment';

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
   * focusing the link starts loading the target's route chunk.
   */
  prefetch?: boolean | null;
  ref?: Ref<HTMLAnchorElement>;
}

/** `next/link` on React Router: a client navigation for paths of this app. */
export function Link({
  href,
  replace,
  scroll,
  prefetch,
  onMouseEnter,
  onFocus,
  ...anchorProps
}: LinkProps) {
  const routed = useInRouterContext();

  // Outside a router (a component rendered on its own) it is a plain anchor
  if (!routed) {
    return (
      <a
        href={href}
        onMouseEnter={onMouseEnter}
        onFocus={onFocus}
        {...anchorProps}
      />
    );
  }

  const warm = () => {
    if (prefetch !== false) {
      prefetchPage(href.split(/[?#]/)[0] || '/');
    }
  };

  return (
    <RouterLink
      to={href}
      replace={replace}
      preventScrollReset={scroll === false}
      onMouseEnter={(event: MouseEvent<HTMLAnchorElement>) => {
        warm();
        onMouseEnter?.(event);
      }}
      onFocus={(event: FocusEvent<HTMLAnchorElement>) => {
        warm();
        onFocus?.(event);
      }}
      {...anchorProps}
    />
  );
}
