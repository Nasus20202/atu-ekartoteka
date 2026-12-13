import { describe, expect, it } from 'vitest';

import {
  APPROVED_ACCOUNT,
  DASHBOARD_CONTEXT,
  DASHBOARD_USER,
  mockApiFetch,
} from '@/pages/dashboard/__tests__/mock-api';
import { warmDashboard } from '@/pages/dashboard/warm-dashboard';
import { apiKey } from '@/platform/api/api-keys';
import { createQueryClient } from '@/platform/api/query-client';

const READS = [
  '/api/dashboard/user',
  '/api/dashboard/context',
  '/api/dashboard/charge-totals',
  '/api/dashboard/monthly-charges',
];
const VOTINGS = '/api/dashboard/votings';

const routes = (account: object | 404) => ({
  '/api/account/me':
    account === 404 ? { status: 401, body: {} } : { body: account },
  '/api/dashboard/user': { body: DASHBOARD_USER },
  '/api/dashboard/context': { body: DASHBOARD_CONTEXT },
  '/api/dashboard/charge-totals': { body: {} },
  '/api/dashboard/monthly-charges': { body: [] },
  [VOTINGS]: { body: [] },
});

const requested = (fetchMock: ReturnType<typeof mockApiFetch>) =>
  fetchMock.mock.calls.map((call) => call[0]);

describe('warmDashboard', () => {
  it('warms the section reads and the votings of an approved account', async () => {
    const fetchMock = mockApiFetch(routes(APPROVED_ACCOUNT));
    const queryClient = createQueryClient();

    await warmDashboard({ context: { queryClient } });

    expect(requested(fetchMock)).toEqual(
      expect.arrayContaining([...READS, VOTINGS])
    );
    expect(queryClient.getQueryData(apiKey(VOTINGS))).toEqual([]);
  });

  it('leaves the votings alone for an account that is not approved', async () => {
    const fetchMock = mockApiFetch(
      routes({ ...APPROVED_ACCOUNT, status: 'PENDING' })
    );

    await warmDashboard({ context: { queryClient: createQueryClient() } });

    expect(requested(fetchMock)).toEqual(expect.arrayContaining(READS));
    expect(requested(fetchMock)).not.toContain(VOTINGS);
  });

  it('still warms the reads when the account cannot be read', async () => {
    const fetchMock = mockApiFetch(routes(404));

    await expect(
      warmDashboard({ context: { queryClient: createQueryClient() } })
    ).resolves.toBeUndefined();

    expect(requested(fetchMock)).toEqual(expect.arrayContaining(READS));
    expect(requested(fetchMock)).not.toContain(VOTINGS);
  });
});
