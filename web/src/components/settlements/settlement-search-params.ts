import { SETTLEMENT_PARAMS } from '@/components/settlements/settlement-view-key';

/** Query parameters of the API read, in the order the address carries them. */
const SETTLEMENT_SELECTION_PARAMS = [
  SETTLEMENT_PARAMS.utility,
  SETTLEMENT_PARAMS.annual,
  SETTLEMENT_PARAMS.meter,
  SETTLEMENT_PARAMS.readingSort,
  SETTLEMENT_PARAMS.readingOrder,
] as const;

/** One non-empty value of a parameter of the address; repeated ones are ignored. */
function readSingleParam(params: URLSearchParams, name: string) {
  const values = params.getAll(name);
  return values.length === 1 && values[0] ? values[0] : undefined;
}

/**
 * The selection parameters of the address, ready for the API query string.
 * The `view` parameter is not sent: the tabs are client state over the same
 * data.
 */
export function settlementSelectionQuery(params: URLSearchParams): string {
  const query = new URLSearchParams();
  for (const name of SETTLEMENT_SELECTION_PARAMS) {
    const value = readSingleParam(params, name);
    if (value) query.set(name, value);
  }
  return query.toString();
}
