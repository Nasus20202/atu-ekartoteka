import {
  useAddressBase,
  writeAddressSearch,
} from '@/platform/router/address-search';

/**
 * Puts values into the address, keeping the other parameters; an empty or null
 * value removes its parameter. The address changes through the history API,
 * without a router navigation — a navigation would rerun the guards and the
 * loaders and reload the page, where a filter or a sort must only update the
 * reads that depend on it. The page is not scrolled and no history entry is
 * added.
 */
export function useSearchParamsUpdate() {
  const base = useAddressBase();

  const update = (values: Record<string, string | null>) => {
    writeAddressSearch(values, base);
  };

  return { update } as const;
}
