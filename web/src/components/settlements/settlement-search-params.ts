import { useMemo } from 'react';

import { SETTLEMENT_PARAMS } from '@/components/settlements/settlement-view-key';
import { useSearchString } from '@/platform/router/address-search';
import { parseSearchParams } from '@/platform/router/location';

type SettlementParam =
  (typeof SETTLEMENT_PARAMS)[keyof typeof SETTLEMENT_PARAMS];

/** The parameters of the settlements address, validated: one non-empty text each. */
export type SettlementSearch = Partial<Record<SettlementParam, string>>;

const SEARCH_PARAMS: readonly SettlementParam[] =
  Object.values(SETTLEMENT_PARAMS);

/**
 * Query parameters of the API read, in the order the address carries them:
 * only the selected records. The readings table narrows and orders in the
 * browser, where the whole list already is, so its `meter`, `readingSort` and
 * `readingOrder` stay in the address without reaching the API.
 */
const SETTLEMENT_SELECTION_PARAMS = [
  SETTLEMENT_PARAMS.utility,
  SETTLEMENT_PARAMS.annual,
] as const;

/**
 * `validateSearch` of the settlements routes: keeps the settlement parameters
 * of the address that carry a text. A repeated parameter is a list and is
 * left out, as an address the page cannot read.
 */
export function validateSettlementSearch(
  search: Record<string, unknown>
): SettlementSearch {
  const validated: SettlementSearch = {};
  for (const name of SEARCH_PARAMS) {
    const value = search[name];
    if (typeof value === 'string' && value) validated[name] = value;
  }
  return validated;
}

/**
 * The validated settlements search of the live address. The selection changes
 * through the history API, without a router navigation, so the router's own
 * search snapshot is not the source here.
 */
export function useSettlementSearch(): SettlementSearch {
  const search = useSearchString();
  return useMemo(
    () => validateSettlementSearch(parseSearchParams(search)),
    [search]
  );
}

/**
 * The selection parameters of the search, ready for the API query string.
 * The `view` parameter is not sent: the tabs are client state over the same
 * data, and so are the readings table state.
 */
export function settlementSelectionQuery(search: SettlementSearch): string {
  const query = new URLSearchParams();
  for (const name of SETTLEMENT_SELECTION_PARAMS) {
    const value = search[name];
    if (value) query.set(name, value);
  }
  return query.toString();
}
