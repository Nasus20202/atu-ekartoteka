import { beforeEach, describe, expect, it, vi } from 'vitest';

import { Prisma } from '@/generated/prisma/browser';
import { importCharges } from '@/lib/import/importers/charges';
import { NalCzynszEntry } from '@/lib/import/parsers/nal-czynsz-parser';
import { TransactionClient } from '@/lib/import/types/import-context';
import { EntityStats } from '@/lib/import/types/import-result';
import type { ImportWarning } from '@/lib/import/types/import-warning';

const STORED = {
  id: 'charge-1',
  apartmentId: 'apt-1',
  period: '2026-10',
  externalLineNo: 1,
  dateFrom: new Date('2026-10-01'),
  dateTo: new Date('2026-10-31'),
  description: 'Czynsz',
  quantity: 1,
  unit: 'szt',
  unitPrice: 100,
  totalAmount: 100,
};

const entry = (overrides: Partial<NalCzynszEntry> = {}) =>
  ({
    id: 'W001',
    apartmentExternalId: 'APT001',
    dateFrom: new Date('2026-10-01'),
    dateTo: new Date('2026-10-31'),
    period: '2026-10',
    lineNo: 1,
    description: 'Czynsz',
    quantity: 1,
    unit: 'szt',
    unitPrice: 100,
    totalAmount: 100,
    ...overrides,
  }) as NalCzynszEntry;

function createTx() {
  return {
    charge: {
      findMany: vi.fn().mockResolvedValue([]),
      createMany: vi.fn().mockResolvedValue({ count: 1 }),
      update: vi.fn().mockResolvedValue({}),
      deleteMany: vi.fn().mockResolvedValue({ count: 1 }),
    },
  };
}

describe('importCharges pruning', () => {
  let tx: ReturnType<typeof createTx>;
  let stats: EntityStats;
  let warnings: ImportWarning[];
  const apartmentMap = new Map([['W001#APT001', 'apt-1']]);

  const run = (entries: NalCzynszEntry[]) =>
    importCharges(
      tx as unknown as TransactionClient,
      apartmentMap,
      entries,
      stats,
      warnings
    );

  beforeEach(() => {
    tx = createTx();
    stats = { total: 0, created: 0, updated: 0, skipped: 0, deleted: 0 };
    warnings = [];
  });

  it('removes a charge the file no longer has and reports it', async () => {
    tx.charge.findMany.mockResolvedValueOnce([STORED]).mockResolvedValueOnce([
      {
        ...STORED,
        id: 'charge-2',
        externalLineNo: 2,
        totalAmount: new Prisma.Decimal('5'),
      },
    ]);

    await run([entry()]);

    expect(tx.charge.deleteMany).toHaveBeenCalledWith({
      where: { id: { in: ['charge-2'] } },
    });
    expect(stats.deleted).toBe(1);
    expect(warnings).toHaveLength(1);
    expect(warnings[0]).toMatchObject({
      kind: 'charges-removed',
      apartmentExternalId: 'APT001',
      period: '2026-10',
      lineNo: 2,
    });
  });

  it('prunes after the creates and updates', async () => {
    const order: string[] = [];
    tx.charge.createMany.mockImplementation(async () => {
      order.push('create');
      return { count: 1 };
    });
    tx.charge.findMany
      .mockResolvedValueOnce([])
      .mockImplementationOnce(async () => {
        order.push('prune');
        return [];
      });

    await run([entry()]);

    expect(order).toEqual(['create', 'prune']);
  });

  it('prunes an unchanged file without deleting anything', async () => {
    tx.charge.findMany.mockResolvedValueOnce([STORED]);

    await run([entry()]);

    expect(tx.charge.findMany).toHaveBeenCalledTimes(2);
    expect(tx.charge.deleteMany).not.toHaveBeenCalled();
    expect(stats.deleted).toBe(0);
    expect(warnings).toEqual([]);
  });

  it('rethrows a failed create without pruning', async () => {
    tx.charge.createMany.mockRejectedValue(new Error('boom'));

    await expect(run([entry()])).rejects.toThrow('boom');

    expect(tx.charge.findMany).toHaveBeenCalledTimes(1);
    expect(tx.charge.deleteMany).not.toHaveBeenCalled();
  });

  it('rethrows a failed update without pruning', async () => {
    tx.charge.findMany.mockResolvedValueOnce([STORED]);
    tx.charge.update.mockRejectedValue(new Error('boom'));

    await expect(run([entry({ description: 'Zmieniony' })])).rejects.toThrow(
      'boom'
    );

    expect(tx.charge.findMany).toHaveBeenCalledTimes(1);
    expect(tx.charge.deleteMany).not.toHaveBeenCalled();
  });

  it('deletes nothing when every row belongs to a skipped apartment', async () => {
    await run([entry({ id: 'W999' })]);

    expect(tx.charge.findMany).not.toHaveBeenCalled();
    expect(tx.charge.deleteMany).not.toHaveBeenCalled();
    expect(stats.deleted).toBe(0);
  });

  it('deletes nothing for an empty file', async () => {
    await run([]);

    expect(tx.charge.findMany).not.toHaveBeenCalled();
    expect(tx.charge.deleteMany).not.toHaveBeenCalled();
  });
});
