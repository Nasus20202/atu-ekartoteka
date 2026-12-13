import { useCallback, useSyncExternalStore } from 'react';

import {
  DEFAULT_SETTLEMENT_VIEW,
  SETTLEMENT_PARAMS,
  type SettlementViewKey,
  toSettlementView,
} from '@/components/settlements/settlement-view-key';

const listeners = new Set<() => void>();

function notify() {
  listeners.forEach((listener) => listener());
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  window.addEventListener('popstate', listener);
  return () => {
    listeners.delete(listener);
    window.removeEventListener('popstate', listener);
  };
}

function readView(): SettlementViewKey {
  return toSettlementView(
    new URLSearchParams(window.location.search).get(SETTLEMENT_PARAMS.view)
  );
}

function readServerView(): SettlementViewKey {
  return DEFAULT_SETTLEMENT_VIEW;
}

/**
 * The chosen view, kept in the address so that a reload or a shared link opens
 * it again. The page already holds every view, so the address changes through
 * the history API, without asking the server (and without a router navigation,
 * which would reload the settlements under a new history entry).
 */
export function useSettlementView() {
  const view = useSyncExternalStore(subscribe, readView, readServerView);

  const setView = useCallback((next: SettlementViewKey) => {
    const pathname = window.location.pathname;
    const params = new URLSearchParams(window.location.search);
    if (next === DEFAULT_SETTLEMENT_VIEW) {
      params.delete(SETTLEMENT_PARAMS.view);
    } else {
      params.set(SETTLEMENT_PARAMS.view, next);
    }
    const query = params.toString();
    // The router's history entry keeps its state; only the address changes
    window.history.replaceState(
      window.history.state,
      '',
      query ? `${pathname}?${query}` : pathname
    );
    notify();
  }, []);

  return { view, setView } as const;
}
