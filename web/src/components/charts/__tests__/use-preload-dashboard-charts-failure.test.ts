import { act, renderHook } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { usePreloadDashboardCharts } from '@/components/charts/use-preload-dashboard-charts';

const state = vi.hoisted(() => ({
  calls: { balance: 0, charge: 0, payment: 0 },
}));

vi.mock('@/components/charts/balance-history-chart', async () => {
  state.calls.balance += 1;
  throw new Error('chunk failed to load');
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

describe('usePreloadDashboardCharts with a failing chunk', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('swallows the failure and still preloads the other charts', async () => {
    vi.stubGlobal(
      'requestIdleCallback',
      vi.fn((callback: IdleCallback) => {
        idleCallback = callback;
        return 1;
      })
    );
    vi.stubGlobal('cancelIdleCallback', vi.fn());

    renderHook(() => usePreloadDashboardCharts());
    await act(async () => idleCallback?.());

    await vi.waitFor(() =>
      expect(state.calls).toEqual({ balance: 1, charge: 1, payment: 1 })
    );
  });
});
