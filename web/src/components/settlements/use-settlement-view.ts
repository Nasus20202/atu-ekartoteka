import { useCallback } from 'react';

import {
  DEFAULT_SETTLEMENT_VIEW,
  SETTLEMENT_PARAMS,
  type SettlementViewKey,
  toSettlementView,
} from '@/components/settlements/settlement-view-key';
import {
  useAddressBase,
  useSearchString,
  writeAddressSearch,
} from '@/platform/router/address-search';

/**
 * The chosen view, kept in the address so that a reload or a shared link opens
 * it again. The page already holds every view, so the address changes through
 * the history API, without asking the server (and without a router navigation,
 * which would reload the settlements under a new history entry).
 */
export function useSettlementView() {
  const search = useSearchString();
  const base = useAddressBase();
  const view = toSettlementView(
    new URLSearchParams(search).get(SETTLEMENT_PARAMS.view)
  );

  const setView = useCallback(
    (next: SettlementViewKey) => {
      writeAddressSearch(
        {
          [SETTLEMENT_PARAMS.view]:
            next === DEFAULT_SETTLEMENT_VIEW ? null : next,
        },
        base
      );
    },
    [base]
  );

  return { view, setView } as const;
}
