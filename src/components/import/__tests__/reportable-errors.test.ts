import { describe, expect, it } from 'vitest';

import { reportableErrors } from '@/components/import/reportable-errors';
import type { ImportResult } from '@/components/import/types';

const EMPTY_STATS = {
  created: 0,
  updated: 0,
  skipped: 0,
  deleted: 0,
  total: 0,
};
const ERROR = { kind: 'transaction', message: 'boom' } as const;

const result = (overrides: Partial<ImportResult>): ImportResult => ({
  hoaId: 'TEST01',
  apartments: EMPTY_STATS,
  errors: [],
  warnings: [],
  ...overrides,
});

describe('reportableErrors', () => {
  it('returns the errors of a failed result', () => {
    expect(reportableErrors(result({ errors: [ERROR] }))).toEqual([ERROR]);
  });

  it('returns none for a held back charge removal', () => {
    const held = result({
      errors: [{ kind: 'charge-removal-unconfirmed', message: 'x' }],
      pendingChargeRemoval: { removed: 20, kept: 5 },
    });

    expect(reportableErrors(held)).toEqual([]);
  });
});
