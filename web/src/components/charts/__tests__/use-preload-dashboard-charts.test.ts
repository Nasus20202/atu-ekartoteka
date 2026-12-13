import { act, renderHook } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { usePreloadDashboardCharts } from '@/components/charts/use-preload-dashboard-charts';

const state = vi.hoisted(() => ({
  calls: { balance: 0, charge: 0, payment: 0 },
}));

vi.mock('@/components/charts/balance-history-chart', async () => {
  state.calls.balance += 1;
  return { BalanceHistoryChart: () => null };
});

vi.mock('@/components/charts/charge-trend-chart', async () => {
  state.calls.charge += 1;
  return { ChargeTrendChart: () => null };
});

vi.mock('@/components/charts/payment-monthly-balance-chart', async () => {
  state.calls.payment += 1;
  return { PaymentMonthlyBalanceChart: () => null };
});

type IdleCallback = () => void;

let idleCallback: IdleCallback | undefined;
const cancelIdleCallback = vi.fn();

describe('usePreloadDashboardCharts', () => {
  beforeEach(() => {
    idleCallback = undefined;
    cancelIdleCallback.mockClear();
    vi.stubGlobal(
      'requestIdleCallback',
      vi.fn((callback: IdleCallback) => {
        idleCallback = callback;
        return 1;
      })
    );
    vi.stubGlobal('cancelIdleCallback', cancelIdleCallback);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('preloads every lazy chart module when the browser goes idle', async () => {
    renderHook(() => usePreloadDashboardCharts());

    expect(idleCallback).toBeDefined();
    expect(state.calls).toEqual({ balance: 0, charge: 0, payment: 0 });

    await act(async () => idleCallback?.());

    await vi.waitFor(() =>
      expect(state.calls).toEqual({ balance: 1, charge: 1, payment: 1 })
    );
  });

  it('cancels the scheduled preload on unmount', async () => {
    const { unmount } = renderHook(() => usePreloadDashboardCharts());

    unmount();

    expect(cancelIdleCallback).toHaveBeenCalledWith(1);
  });

  it('falls back to a timer without requestIdleCallback', async () => {
    vi.stubGlobal('requestIdleCallback', undefined);
    let timerCallback: IdleCallback | undefined;
    vi.stubGlobal(
      'setTimeout',
      vi.fn((callback: IdleCallback) => {
        timerCallback = callback;
        return 7;
      })
    );
    vi.stubGlobal('clearTimeout', vi.fn());

    renderHook(() => usePreloadDashboardCharts());
    expect(timerCallback).toBeDefined();

    await act(async () => timerCallback?.());

    await vi.waitFor(() =>
      expect(state.calls).toEqual({ balance: 1, charge: 1, payment: 1 })
    );
  });
});
