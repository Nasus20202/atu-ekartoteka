import { PrismaClient } from '@/generated/prisma/client';
import { ChargeRemovalUnconfirmedError } from '@/lib/import/pipeline/charge-removal-unconfirmed-error';
import { holdBackChargeRemoval } from '@/lib/import/pipeline/hold-back-charge-removal';
import { importHoaInTransaction } from '@/lib/import/pipeline/import-hoa-transaction';
import { dataImportSummary } from '@/lib/import/pipeline/import-run-summary';
import {
  type ParsedHoaFiles,
  parseHoaFiles,
} from '@/lib/import/pipeline/parse-hoa-files';
import { validateHoaFiles } from '@/lib/import/pipeline/validate-hoa-files';
import { IMPORT_HOA_CONCURRENCY } from '@/lib/import/rules/constants';
import {
  createEmptyStats,
  groupFilesByHOA,
  mapWithConcurrency,
} from '@/lib/import/rules/utils';
import { TransactionClient } from '@/lib/import/types/import-context';
import { ImportError } from '@/lib/import/types/import-error';
import {
  ImportFileGroup,
  ImportOptions,
} from '@/lib/import/types/import-options';
import {
  BatchImportResult,
  HOAImportResult,
} from '@/lib/import/types/import-result';
import { prisma } from '@/lib/platform/database/prisma';
import { createLogger } from '@/lib/platform/logging/logger';
import {
  IMPORT_METRIC_TYPE,
  measureImportRun,
} from '@/lib/platform/opentelemetry/import-metrics';
import { countByKind } from '@/lib/shared/utils/count-by-kind';
import { getErrorMessage } from '@/lib/shared/utils/error-message';

const IMPORT_TRANSACTION_TIMEOUT_MS = 60000;

const logger = createLogger('import:handler');

function fileCounts({
  lokFiles,
  chargesFiles,
  notificationsFiles,
  paymentsFiles,
}: ImportFileGroup) {
  return {
    apartments: lokFiles?.length ?? 0,
    charges: chargesFiles?.length ?? 0,
    notifications: notificationsFiles?.length ?? 0,
    payments: paymentsFiles?.length ?? 0,
  };
}

function rowCounts(parsed: ParsedHoaFiles) {
  return {
    apartments: parsed.apartments.length,
    charges: parsed.chargeEntries?.length,
    notifications: parsed.notificationData?.entries.length,
    payments: parsed.paymentData?.entries.length,
  };
}

async function importSingleHOA(
  hoaId: string,
  fileGroup: ImportFileGroup,
  options: ImportOptions = {}
): Promise<HOAImportResult> {
  const result: HOAImportResult = {
    hoaId,
    apartments: createEmptyStats(),
    errors: [],
    warnings: [],
  };

  const { lokFiles, chargesFiles, notificationsFiles, paymentsFiles } =
    fileGroup;
  if (!lokFiles && !chargesFiles && !notificationsFiles && !paymentsFiles) {
    logger.warn({ hoaId }, 'No files to import for HOA');
    result.errors.push({
      kind: 'missing-files',
      message: `Brak plików do importu dla wspólnoty ${hoaId}.`,
    });
    return result;
  }

  const startedAt = Date.now();
  try {
    logger.info(
      {
        hoaId,
        files: fileCounts(fileGroup),
        cleanImport: options.cleanImport === true,
        skipValidation: options.skipValidation === true,
      },
      'Starting import for HOA'
    );

    const parsed = await parseHoaFiles(fileGroup, result);
    logger.info(
      {
        hoaId,
        rows: rowCounts(parsed),
        duplicateRecordErrors: parsed.duplicateErrors.length,
      },
      'Parsed files for HOA'
    );
    if (!validateHoaFiles(parsed, result, options)) {
      logger.warn(
        {
          hoaId,
          errors: countByKind(result.errors),
          warningCount: result.warnings.length,
        },
        'Import blocked by validation for HOA'
      );
      return result;
    }

    await (prisma as PrismaClient).$transaction(
      (tx: TransactionClient) =>
        importHoaInTransaction(tx, hoaId, parsed, result, options),
      { timeout: IMPORT_TRANSACTION_TIMEOUT_MS }
    );

    logger.info(
      {
        hoaId,
        apartments: result.apartments,
        charges: result.charges,
        notifications: result.notifications,
        payments: result.payments,
        errorCount: result.errors.length,
        warnings: countByKind(result.warnings),
        durationMs: Date.now() - startedAt,
      },
      'Import completed for HOA'
    );
  } catch (error) {
    if (error instanceof ChargeRemovalUnconfirmedError) {
      holdBackChargeRemoval(hoaId, result, error.removal);
      return result;
    }
    const errorMsg = getErrorMessage(error);
    logger.error(
      { hoaId, error, durationMs: Date.now() - startedAt },
      'Import rolled back for HOA, nothing was saved'
    );
    result.errors.push({
      kind: 'transaction',
      message: `Błąd transakcji: ${errorMsg}`,
    });
  }

  return result;
}

export async function processBatchImport(
  files: File[],
  options: ImportOptions = {}
): Promise<BatchImportResult> {
  return measureImportRun(
    IMPORT_METRIC_TYPE.DATA,
    () => runBatchImport(files, options),
    dataImportSummary
  );
}

async function runBatchImport(
  files: File[],
  options: ImportOptions
): Promise<BatchImportResult> {
  const errors: ImportError[] = [];
  const filesByHOA = groupFilesByHOA(files, errors);

  const hoaEntries = Array.from(filesByHOA.entries());

  const results = await mapWithConcurrency(
    hoaEntries,
    IMPORT_HOA_CONCURRENCY,
    ([hoaId, fileGroup]) => importSingleHOA(hoaId, fileGroup, options)
  );

  for (const result of results) {
    // A held back removal is reported on its own card, not as a file error
    const isFileFailure =
      result.errors.length > 0 &&
      result.apartments.total === 0 &&
      !result.pendingChargeRemoval;
    if (isFileFailure) {
      errors.push(
        ...result.errors.map((error) => ({ ...error, hoaId: result.hoaId }))
      );
    }
  }

  const failed = results.filter((r) => r.errors.length > 0).length;
  logger.info(
    {
      hoaCount: results.length,
      failedCount: failed,
      fileErrors: countByKind(errors),
    },
    'Batch import finished'
  );

  return {
    success: errors.length === 0 && failed === 0,
    results,
    errors,
  };
}
