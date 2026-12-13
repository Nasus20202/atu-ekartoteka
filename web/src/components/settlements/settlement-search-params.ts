import { useSearch } from '@tanstack/react-router';

import { SETTLEMENT_PARAMS } from '@/components/settlements/settlement-view-key';

type SettlementParam =
  (typeof SETTLEMENT_PARAMS)[keyof typeof SETTLEMENT_PARAMS];

/** The parameters of the settlements address, validated: one non-empty text each. */
export type SettlementSearch = Partial<Record<SettlementParam, string>>;

const SEARCH_PARAMS: readonly SettlementParam[] =
  Object.values(SETTLEMENT_PARAMS);

/** Query parameters of the API read, in the order the address carries them. */
const SETTLEMENT_SELECTION_PARAMS = [
  SETTLEMENT_PARAMS.utility,
  SETTLEMENT_PARAMS.annual,
  SETTLEMENT_PARAMS.meter,
  SETTLEMENT_PARAMS.readingSort,
  SETTLEMENT_PARAMS.readingOrder,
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

/** The validated settlements search of the address. */
export function useSettlementSearch(): SettlementSearch {
  return useSearch({ strict: false });
}

/**
 * The selection parameters of the search, ready for the API query string.
 * The `view` parameter is not sent: the tabs are client state over the same
 * data.
 */
export function settlementSelectionQuery(search: SettlementSearch): string {
  const query = new URLSearchParams();
  for (const name of SETTLEMENT_SELECTION_PARAMS) {
    const value = search[name];
    if (value) query.set(name, value);
  }
  return query.toString();
}
