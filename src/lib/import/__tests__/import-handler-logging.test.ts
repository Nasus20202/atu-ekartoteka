import { beforeEach, describe, expect, it, vi } from 'vitest';

import { expectNoPersonalData } from '@/__tests__/helpers/expect-no-personal-data';
import { Prisma } from '@/generated/prisma/browser';
import { CHARGE_REMOVAL_MIN_COUNT } from '@/lib/import/rules/constants';
import { processBatchImport } from '@/lib/import/use-cases/process-batch-import';

const mocks = vi.hoisted(() => ({
  transaction: vi.fn(),
  parseCharges: vi.fn(),
  parsePayments: vi.fn(),
  validateWplaty: vi.fn(),
  info: vi.fn(),
  warn: vi.fn(),
  error: vi.fn(),
}));

vi.mock('@/lib/platform/database/prisma', () => ({
  prisma: { $transaction: mocks.transaction },
}));
vi.mock('@/lib/import/parsers/nal-czynsz-parser', () => ({
  parseNalCzynszBuffer: mocks.parseCharges,
}));
vi.mock('@/lib/import/parsers/wplaty-parser', () => ({
  parseWplatyFile: mocks.parsePayments,
}));
vi.mock('@/lib/import/validation/validators', () => ({
  validateNalCzynsz: vi.fn().mockReturnValue([]),
  validateWplaty: mocks.validateWplaty,
}));
vi.mock('@/lib/platform/logging/logger', () => ({
  createLogger: () => ({
    info: mocks.info,
    warn: mocks.warn,
    error: mocks.error,
  }),
}));

const CHARGES_FILE = 'hoa1/nal_czynsz.txt';

const charge = {
  id: 'W001',
  apartmentExternalId: 'APT001',
  dateFrom: new Date('2026-10-01'),
  dateTo: new Date('2026-10-31'),
  period: '2026-10',
  lineNo: 1,
  description: 'Czynsz',
  quantity: 1,
  unit: 'szt',
  unitPrice: 10,
  totalAmount: 10,
};

const storedCharge = (lineNo: number) => ({
  id: `charge-${lineNo}`,
  apartmentId: 'apt-1',
  period: '2026-10',
  externalLineNo: lineNo,
  dateFrom: charge.dateFrom,
  dateTo: charge.dateTo,
  description: 'Czynsz',
  quantity: 1,
  unit: 'szt',
  unitPrice: 10,
  totalAmount: new Prisma.Decimal(10),
});

function file(name: string): File {
  const created = new File(['data'], name);
  Object.defineProperty(created, 'arrayBuffer', {
    value: () => Promise.resolve(new TextEncoder().encode('data').buffer),
  });
  return created;
}

function runWithStaleCharges(staleCount: number) {
  const stale = Array.from({ length: staleCount }, (_, index) =>
    storedCharge(index + 2)
  );
  const tx = {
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
        .mockResolvedValueOnce([storedCharge(1)])
        .mockResolvedValueOnce(stale),
      deleteMany: vi.fn().mockResolvedValue({ count: staleCount }),
      createMany: vi.fn(),
      update: vi.fn(),
    },
  };
  mocks.transaction.mockImplementation(async (fn: unknown) =>
    (fn as (client: typeof tx) => Promise<void>)(tx)
  );
}

describe('text import logs', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mocks.parseCharges.mockResolvedValue([charge]);
    mocks.validateWplaty.mockReturnValue([]);
  });

  it('logs the start, the parsed rows, the completion and the batch', async () => {
    runWithStaleCharges(0);

    await processBatchImport([file(CHARGES_FILE)], { skipValidation: true });

    expect(mocks.info).toHaveBeenCalledWith(
      {
        hoaId: 'hoa1',
        files: { apartments: 0, charges: 1, notifications: 0, payments: 0 },
        cleanImport: false,
        skipValidation: true,
      },
      'Starting import for HOA'
    );
    expect(mocks.info).toHaveBeenCalledWith(
      {
        hoaId: 'hoa1',
        rows: { apartments: 0, charges: 1 },
        duplicateRecordErrors: 0,
      },
      'Parsed files for HOA'
    );
    expect(mocks.info).toHaveBeenCalledWith(
      expect.objectContaining({
        hoaId: 'hoa1',
        errorCount: 0,
        warnings: {},
        durationMs: expect.any(Number),
      }),
      'Import completed for HOA'
    );
    expect(mocks.info).toHaveBeenCalledWith(
      { hoaCount: 1, failedCount: 0, fileErrors: {} },
      'Batch import finished'
    );
  });

  it('warns with the error kinds when validation blocks the HOA', async () => {
    mocks.parsePayments.mockResolvedValue({ entries: [{}] });
    mocks.validateWplaty.mockReturnValue([
      { kind: 'balance-mismatch', message: 'saldo' },
    ]);

    await processBatchImport([file(CHARGES_FILE), file('hoa1/wplaty.txt')]);

    expect(mocks.warn).toHaveBeenCalledWith(
      { hoaId: 'hoa1', errors: { 'balance-mismatch': 1 }, warningCount: 0 },
      'Import blocked by validation for HOA'
    );
    expect(mocks.transaction).not.toHaveBeenCalled();
  });

  it('warns about a HOA that has only date files', async () => {
    await processBatchImport([file('hoa1/lok.wmb')]);

    expect(mocks.warn).toHaveBeenCalledWith(
      { hoaId: 'hoa1' },
      'No files to import for HOA'
    );
  });

  it('logs removed charges at info level', async () => {
    runWithStaleCharges(1);

    await processBatchImport([file(CHARGES_FILE)], { skipValidation: true });

    expect(mocks.info).toHaveBeenCalledWith(
      { hoaId: 'hoa1', deletedCharges: 1 },
      'Removed charges missing from the file'
    );
    expect(mocks.warn).not.toHaveBeenCalled();
  });

  it('logs a confirmed large removal at warn level', async () => {
    runWithStaleCharges(CHARGE_REMOVAL_MIN_COUNT);

    await processBatchImport([file(CHARGES_FILE)], {
      skipValidation: true,
      confirmedChargeRemovals: { hoa1: CHARGE_REMOVAL_MIN_COUNT },
    });

    expect(mocks.warn).toHaveBeenCalledWith(
      { hoaId: 'hoa1', deletedCharges: CHARGE_REMOVAL_MIN_COUNT },
      'Removed charges missing from the file'
    );
  });

  it('logs a removal that needs no confirmation as info', async () => {
    runWithStaleCharges(CHARGE_REMOVAL_MIN_COUNT - 1);

    await processBatchImport([file(CHARGES_FILE)], { skipValidation: true });

    expect(mocks.warn).not.toHaveBeenCalled();
  });

  it('keeps charge descriptions and file contents out of the logs', async () => {
    runWithStaleCharges(2);

    await processBatchImport([file(CHARGES_FILE)], { skipValidation: true });

    expectNoPersonalData([mocks.info, mocks.warn], ['Czynsz', 'data']);
  });

  it('logs an error when the transaction rolls back', async () => {
    mocks.transaction.mockRejectedValue(new Error('boom'));

    const { success } = await processBatchImport([file(CHARGES_FILE)], {
      skipValidation: true,
    });

    expect(success).toBe(false);
    expect(mocks.error).toHaveBeenCalledWith(
      expect.objectContaining({
        hoaId: 'hoa1',
        durationMs: expect.any(Number),
      }),
      'Import rolled back for HOA, nothing was saved'
    );
    expect(mocks.info).not.toHaveBeenCalledWith(
      expect.anything(),
      'Import completed for HOA'
    );
  });
});
