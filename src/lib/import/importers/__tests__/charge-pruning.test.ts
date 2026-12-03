import { beforeEach, describe, expect, it, vi } from 'vitest';

import { Prisma } from '@/generated/prisma/browser';
import {
  type FileCharge,
  pruneStaleCharges,
} from '@/lib/import/importers/charge-pruning';
import { NalCzynszEntry } from '@/lib/import/parsers/nal-czynsz-parser';
import { IMPORT_PRUNE_PAIR_BATCH_SIZE } from '@/lib/import/rules/constants';
import { TransactionClient } from '@/lib/import/types/import-context';
import { EntityStats } from '@/lib/import/types/import-result';
import type { ImportWarning } from '@/lib/import/types/import-warning';

function createMockTx() {
  return {
    charge: {
      findMany: vi.fn().mockResolvedValue([]),
      deleteMany: vi.fn().mockResolvedValue({ count: 0 }),
    },
  };
}

function fileCharge(
  apartmentId: string,
  period: string,
  lineNo: number,
  apartmentExternalId = `EXT-${apartmentId}`
): FileCharge {
  return {
    apartmentId,
    entry: { apartmentExternalId, period, lineNo } as NalCzynszEntry,
  };
}

function staleRow(overrides: Record<string, unknown> = {}) {
  return {
    id: 'charge-3',
    apartmentId: 'apt-1',
    period: '2026-10',
    externalLineNo: 3,
    description: 'Woda zimna',
    totalAmount: new Prisma.Decimal('12.5'),
    ...overrides,
  };
}

describe('pruneStaleCharges', () => {
  let tx: ReturnType<typeof createMockTx>;
  let stats: EntityStats;
  let warnings: ImportWarning[];

  const prune = (charges: FileCharge[]) =>
    pruneStaleCharges(
      tx as unknown as TransactionClient,
      charges,
      stats,
      warnings
    );

  beforeEach(() => {
    tx = createMockTx();
    stats = { total: 0, created: 0, updated: 0, skipped: 0, deleted: 0 };
    warnings = [];
  });

  it('looks only at the apartment and period pairs of the file', async () => {
    await prune([
      fileCharge('apt-1', '2026-10', 1),
      fileCharge('apt-1', '2026-10', 2),
      fileCharge('apt-2', '2026-09', 1),
    ]);

    expect(tx.charge.findMany).toHaveBeenCalledTimes(1);
    expect(tx.charge.findMany).toHaveBeenCalledWith(
      expect.objectContaining({
        where: {
          OR: [
            {
              apartmentId: 'apt-1',
              period: '2026-10',
              externalLineNo: { notIn: [1, 2] },
            },
            {
              apartmentId: 'apt-2',
              period: '2026-09',
              externalLineNo: { notIn: [1] },
            },
          ],
        },
      })
    );
  });

  it('keeps the synthetic line numbers of duplicate rows', async () => {
    await prune([
      fileCharge('apt-1', '2026-10', 1),
      fileCharge('apt-1', '2026-10', 1_000_001),
    ]);

    expect(tx.charge.findMany).toHaveBeenCalledWith(
      expect.objectContaining({
        where: {
          OR: [
            {
              apartmentId: 'apt-1',
              period: '2026-10',
              externalLineNo: { notIn: [1, 1_000_001] },
            },
          ],
        },
      })
    );
  });

  it('deletes the stale rows by id and counts them', async () => {
    tx.charge.findMany.mockResolvedValue([
      staleRow(),
      staleRow({ id: 'charge-4', externalLineNo: 4 }),
    ]);

    await prune([fileCharge('apt-1', '2026-10', 1)]);

    expect(tx.charge.deleteMany).toHaveBeenCalledWith({
      where: { id: { in: ['charge-3', 'charge-4'] } },
    });
    expect(stats.deleted).toBe(2);
  });

  it('reports every removed charge with its apartment, period and line', async () => {
    tx.charge.findMany.mockResolvedValue([staleRow()]);

    await prune([fileCharge('apt-1', '2026-10', 1, 'APT001')]);

    expect(warnings).toEqual([
      {
        kind: 'charges-removed',
        apartmentExternalId: 'APT001',
        period: '2026-10',
        lineNo: 3,
        message:
          'Usunięto naliczenie „Woda zimna” (kwota 12.50): brak w nal_czynsz.txt',
      },
    ]);
  });

  it('deletes nothing and adds no warning when the file is complete', async () => {
    await prune([fileCharge('apt-1', '2026-10', 1)]);

    expect(tx.charge.deleteMany).not.toHaveBeenCalled();
    expect(stats.deleted).toBe(0);
    expect(warnings).toEqual([]);
  });

  it('queries nothing for an empty file', async () => {
    await prune([]);

    expect(tx.charge.findMany).not.toHaveBeenCalled();
    expect(tx.charge.deleteMany).not.toHaveBeenCalled();
  });

  it('splits the pairs into bounded batches and sums the deletions', async () => {
    const pairCount = IMPORT_PRUNE_PAIR_BATCH_SIZE * 2 + 1;
    const charges = Array.from({ length: pairCount }, (_, index) =>
      fileCharge(`apt-${index}`, '2026-10', 1)
    );
    tx.charge.findMany.mockImplementation(async () => [
      staleRow({ id: `charge-${Math.random()}` }),
    ]);

    await prune(charges);

    const batchSizes = tx.charge.findMany.mock.calls.map(
      ([args]) => args.where.OR.length
    );
    expect(batchSizes).toEqual([
      IMPORT_PRUNE_PAIR_BATCH_SIZE,
      IMPORT_PRUNE_PAIR_BATCH_SIZE,
      1,
    ]);
    expect(stats.deleted).toBe(3);
  });
});
