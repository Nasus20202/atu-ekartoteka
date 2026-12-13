import { usePathname, useRouter, useSearchParams } from '@/platform/router';

/**
 * Puts values into the address, keeping the other parameters; an empty or null
 * value removes its parameter. The page is not scrolled.
 */
export function useSearchParamsUpdate() {
  const router = useRouter();
  const pathname = usePathname();
  const searchParams = useSearchParams();

  const update = (values: Record<string, string | null>) => {
    // Merge over the live address, not only the router snapshot: some views
    // (the settlements tab) write their parameter through the history API so
    // the page does not reload, and those parameters must survive this update.
    const live = typeof window !== 'undefined' ? window.location.search : '';
    const next = new URLSearchParams(live || searchParams.toString());
    for (const [name, value] of Object.entries(values)) {
      if (value) next.set(name, value);
      else next.delete(name);
    }
    const query = next.toString();
    router.replace(query ? `${pathname}?${query}` : pathname, {
      scroll: false,
    });
  };

  return { update } as const;
}
