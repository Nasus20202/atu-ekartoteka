import { beforeEach, describe, expect, it, vi } from 'vitest';

import { Prisma } from '@/generated/prisma/browser';
import { processBatchImport } from '@/lib/import/use-cases/process-batch-import';

const { mockTransaction, mockParseNalCzynszBuffer } = vi.hoisted(() => ({
  mockTransaction: vi.fn(),
  mockParseNalCzynszBuffer: vi.fn(),
}));

vi.mock('@/lib/platform/database/prisma', () => ({
  prisma: { $transaction: mockTransaction },
}));

vi.mock('@/lib/import/parsers/nal-czynsz-parser', () => ({
  parseNalCzynszBuffer: mockParseNalCzynszBuffer,
}));

vi.mock('@/lib/import/validation/validators', () => ({
  validateNalCzynsz: vi.fn().mockReturnValue([]),
  validateWplaty: vi.fn().mockReturnValue([]),
}));

const CHARGE_LINES = [1, 2].map((lineNo) => ({
  id: 'W001',
  apartmentExternalId: 'APT001',
  dateFrom: new Date('2026-10-01'),
  dateTo: new Date('2026-10-31'),
  period: '2026-10',
  lineNo,
  description: `Linia ${lineNo}`,
  quantity: 1,
  unit: 'szt',
  unitPrice: 10,
  totalAmount: 10,
}));

const STORED_CHARGE = (lineNo: number) => ({
  id: `charge-${lineNo}`,
  apartmentId: 'apt-1',
  period: '2026-10',
  externalLineNo: lineNo,
  dateFrom: new Date('2026-10-01'),
  dateTo: new Date('2026-10-31'),
  description: `Linia ${lineNo}`,
  quantity: 1,
  unit: 'szt',
  unitPrice: 10,
  totalAmount: new Prisma.Decimal(10),
});

function chargesFile(): File {
  const file = new File(['data'], 'hoa1/nal_czynsz.txt');
  Object.defineProperty(file, 'arrayBuffer', {
    value: () => Promise.resolve(new TextEncoder().encode('data').buffer),
  });
  return file;
}

function makeTx(chargeFindMany: ReturnType<typeof vi.fn>) {
  return {
    homeownersAssociation: {
      upsert: vi.fn().mockResolvedValue({ id: 'hoa-id', externalId: 'hoa1' }),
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
      findMany: chargeFindMany,
      createMany: vi.fn().mockResolvedValue({ count: 0 }),
      update: vi.fn().mockResolvedValue({}),
      deleteMany: vi.fn().mockResolvedValue({ count: 0 }),
    },
    chargeNotification: { deleteMany: vi.fn().mockResolvedValue({ count: 0 }) },
    payment: { deleteMany: vi.fn().mockResolvedValue({ count: 0 }) },
  };
}

function runTransaction(tx: ReturnType<typeof makeTx>) {
  mockTransaction.mockImplementation(async (fn: unknown) =>
    (fn as (tx: ReturnType<typeof makeTx>) => Promise<void>)(tx)
  );
}

describe('normal import prunes stale charges', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockParseNalCzynszBuffer.mockResolvedValue(CHARGE_LINES);
  });

  it('removes a charge missing from the file and reports it', async () => {
    const findMany = vi
      .fn()
      .mockResolvedValueOnce([STORED_CHARGE(1), STORED_CHARGE(2)])
      .mockResolvedValueOnce([STORED_CHARGE(3)]);
    const tx = makeTx(findMany);
    runTransaction(tx);

    const { success, results } = await processBatchImport([chargesFile()]);

    expect(success).toBe(true);
    expect(tx.charge.deleteMany).toHaveBeenCalledWith({
      where: { id: { in: ['charge-3'] } },
    });
    expect(results[0].charges?.deleted).toBe(1);
    expect(results[0].warnings).toEqual([
      expect.objectContaining({
        kind: 'charges-removed',
        apartmentExternalId: 'APT001',
        period: '2026-10',
        lineNo: 3,
      }),
    ]);
  });

  it('removes nothing from a file that matches the database', async () => {
    const findMany = vi
      .fn()
      .mockResolvedValueOnce([STORED_CHARGE(1), STORED_CHARGE(2)])
      .mockResolvedValueOnce([]);
    const tx = makeTx(findMany);
    runTransaction(tx);

    const { results } = await processBatchImport([chargesFile()]);

    expect(tx.charge.deleteMany).not.toHaveBeenCalled();
    expect(results[0].charges?.deleted).toBe(0);
    expect(results[0].warnings).toEqual([]);
  });

  it('leaves a clean import to delete everything, without pruning warnings', async () => {
    const tx = makeTx(vi.fn().mockResolvedValue([]));
    runTransaction(tx);

    const { results } = await processBatchImport([chargesFile()], {
      cleanImport: true,
    });

    expect(tx.charge.deleteMany).toHaveBeenCalledWith({
      where: { apartment: { is: { homeownersAssociationId: 'hoa-id' } } },
    });
    expect(results[0].charges?.deleted).toBe(0);
    expect(results[0].warnings).toEqual([]);
  });

  it('reports a failed write as a transaction error and prunes nothing', async () => {
    const tx = makeTx(vi.fn().mockResolvedValue([STORED_CHARGE(3)]));
    tx.charge.createMany.mockRejectedValue(new Error('boom'));
    runTransaction(tx);

    const { success, results } = await processBatchImport([chargesFile()]);

    expect(success).toBe(false);
    expect(results[0].errors).toEqual([
      expect.objectContaining({ kind: 'transaction' }),
    ]);
    expect(tx.charge.deleteMany).not.toHaveBeenCalled();
  });
});
