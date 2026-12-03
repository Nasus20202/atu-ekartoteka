import { beforeEach, describe, expect, it, vi } from 'vitest';

import { Prisma } from '@/generated/prisma/browser';
import {
  CHARGE_REMOVAL_MAX_SHARE,
  CHARGE_REMOVAL_MIN_COUNT as MIN,
} from '@/lib/import/rules/constants';
import { processBatchImport } from '@/lib/import/use-cases/process-batch-import';

const mocks = vi.hoisted(() => ({
  transaction: vi.fn(),
  parseCharges: vi.fn(),
  warn: vi.fn(),
}));

vi.mock('@/lib/platform/database/prisma', () => ({
  prisma: { $transaction: mocks.transaction },
}));
vi.mock('@/lib/import/parsers/nal-czynsz-parser', () => ({
  parseNalCzynszBuffer: mocks.parseCharges,
}));
vi.mock('@/lib/import/validation/validators', () => ({
  validateNalCzynsz: vi.fn().mockReturnValue([]),
  validateWplaty: vi.fn().mockReturnValue([]),
}));
vi.mock('@/lib/platform/logging/logger', () => ({
  createLogger: () => ({
    info: vi.fn(),
    warn: mocks.warn,
    error: vi.fn(),
  }),
}));

const fileLine = (lineNo: number) => ({
  id: 'W001',
  apartmentExternalId: 'APT001',
  dateFrom: new Date('2026-10-01'),
  dateTo: new Date('2026-10-31'),
  period: '2026-10',
  lineNo,
  description: 'Czynsz',
  quantity: 1,
  unit: 'szt',
  unitPrice: 10,
  totalAmount: 10,
});

const stored = (lineNo: number) => ({
  id: `charge-${lineNo}`,
  apartmentId: 'apt-1',
  period: '2026-10',
  externalLineNo: lineNo,
  dateFrom: fileLine(lineNo).dateFrom,
  dateTo: fileLine(lineNo).dateTo,
  description: 'Czynsz',
  quantity: 1,
  unit: 'szt',
  unitPrice: 10,
  totalAmount: new Prisma.Decimal(10),
});

const lineNumbers = (count: number, from = 1) =>
  Array.from({ length: count }, (_, index) => from + index);

function chargesFile(hoa = 'hoa1'): File {
  const file = new File(['data'], `${hoa}/nal_czynsz.txt`);
  Object.defineProperty(file, 'arrayBuffer', {
    value: () => Promise.resolve(new TextEncoder().encode('data').buffer),
  });
  return file;
}

/** A transaction whose database holds the file's `kept` lines plus `stale` more. */
function txWithStale(stale: number, kept = 1) {
  return {
    homeownersAssociation: {
      upsert: vi.fn().mockResolvedValue({ id: 'hoa-id' }),
    },
    apartment: {
      findMany: vi.fn().mockResolvedValue([
        {
          id: 'apt-1',
          externalOwnerId: 'W001',
          externalApartmentId: 'APT001',
        },
      ]),
    },
    charge: {
      findMany: vi
        .fn()
        .mockResolvedValueOnce(lineNumbers(kept).map(stored))
        .mockResolvedValueOnce(lineNumbers(stale, kept + 1).map(stored)),
      deleteMany: vi.fn().mockResolvedValue({ count: stale }),
      createMany: vi.fn(),
      update: vi.fn(),
    },
  };
}

function useTransactions(...txs: ReturnType<typeof txWithStale>[]) {
  for (const tx of txs) {
    mocks.transaction.mockImplementationOnce(async (fn: unknown) =>
      (fn as (client: typeof tx) => Promise<void>)(tx)
    );
  }
}

/** The kept count at which `stale` charges are exactly the maximum share. */
const keptAtMaxShare = (stale: number) =>
  Math.round(
    (stale * (1 - CHARGE_REMOVAL_MAX_SHARE)) / CHARGE_REMOVAL_MAX_SHARE
  );

describe('large charge removal needs confirmation', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mocks.parseCharges.mockResolvedValue(lineNumbers(1).map(fileLine));
  });

  it('holds the HOA back and reports how much would be removed', async () => {
    useTransactions(txWithStale(MIN));

    const { success, results } = await processBatchImport([chargesFile()]);

    expect(success).toBe(false);
    expect(results[0].pendingChargeRemoval).toEqual({ removed: MIN, kept: 1 });
    expect(results[0].errors.map(({ kind }) => kind)).toEqual([
      'charge-removal-unconfirmed',
    ]);
    expect(results[0].warnings).toEqual([]);
    expect(results[0].charges).toBeUndefined();
    expect(results[0].apartments.created).toBe(0);
    expect(mocks.warn).toHaveBeenCalledWith(
      { hoaId: 'hoa1', removedCharges: MIN },
      'Charge removal needs confirmation, HOA rolled back'
    );
  });

  it('keeps the held back HOA out of the batch file errors', async () => {
    mocks.parseCharges.mockResolvedValue(lineNumbers(1).map(fileLine));
    useTransactions(txWithStale(MIN));

    const { errors } = await processBatchImport([chargesFile()]);

    expect(errors).toEqual([]);
  });

  it('removes the charges once the admin confirmed that many', async () => {
    const tx = txWithStale(MIN);
    useTransactions(tx);

    const { success, results } = await processBatchImport([chargesFile()], {
      confirmedChargeRemovals: { hoa1: MIN },
    });

    expect(success).toBe(true);
    expect(results[0].pendingChargeRemoval).toBeUndefined();
    expect(results[0].charges?.deleted).toBe(MIN);
    expect(tx.charge.deleteMany).toHaveBeenCalled();
  });

  it('asks again when more charges would go than were confirmed', async () => {
    useTransactions(txWithStale(MIN + 1));

    const { results } = await processBatchImport([chargesFile()], {
      confirmedChargeRemovals: { hoa1: MIN },
    });

    expect(results[0].pendingChargeRemoval?.removed).toBe(MIN + 1);
  });

  it('ignores a confirmation given for another HOA', async () => {
    useTransactions(txWithStale(MIN));

    const { results } = await processBatchImport([chargesFile()], {
      confirmedChargeRemovals: { other: MIN },
    });

    expect(results[0].pendingChargeRemoval?.removed).toBe(MIN);
  });

  it('lets a removal below the minimum count through, even if it is all', async () => {
    useTransactions(txWithStale(MIN - 1, 0));

    const { success, results } = await processBatchImport([chargesFile()]);

    expect(success).toBe(true);
    expect(results[0].charges?.deleted).toBe(MIN - 1);
    expect(results[0].warnings).toHaveLength(MIN - 1);
  });

  it('lets a removal at the maximum share through', async () => {
    const kept = keptAtMaxShare(MIN);
    mocks.parseCharges.mockResolvedValue(lineNumbers(kept).map(fileLine));
    useTransactions(txWithStale(MIN, kept));

    const { success } = await processBatchImport([chargesFile()]);

    expect(success).toBe(true);
  });

  it('holds back a removal just above the maximum share', async () => {
    const kept = keptAtMaxShare(MIN) - 1;
    mocks.parseCharges.mockResolvedValue(lineNumbers(kept).map(fileLine));
    useTransactions(txWithStale(MIN, kept));

    const { results } = await processBatchImport([chargesFile()]);

    expect(results[0].pendingChargeRemoval).toEqual({ removed: MIN, kept });
  });

  it('imports the other HOAs of the batch as usual', async () => {
    useTransactions(txWithStale(MIN), txWithStale(0));

    const { success, results } = await processBatchImport([
      chargesFile('hoa1'),
      chargesFile('hoa2'),
    ]);

    expect(success).toBe(false);
    expect(results.filter((r) => r.pendingChargeRemoval)).toHaveLength(1);
    expect(results.filter((r) => r.errors.length === 0)).toHaveLength(1);
  });
});
