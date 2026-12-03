import {
  importApartments,
  importCharges,
  importNotifications,
  importPayments,
} from '@/lib/import/importers';
import { validateBalanceDrift } from '@/lib/import/pipeline/balance-drift-validation';
import { ChargeRemovalUnconfirmedError } from '@/lib/import/pipeline/charge-removal-unconfirmed-error';
import type { ParsedHoaFiles } from '@/lib/import/pipeline/parse-hoa-files';
import { needsChargeRemovalConfirmation } from '@/lib/import/rules/charge-removal';
import type { TransactionClient } from '@/lib/import/types/import-context';
import type { ImportOptions } from '@/lib/import/types/import-options';
import type {
  ChargeRemoval,
  HOAImportResult,
} from '@/lib/import/types/import-result';
import { validateCrossYearBalances } from '@/lib/import/validation/cross-year-validation';
import { buildSkippedRecordWarnings } from '@/lib/import/validation/skipped-records';
import { createLogger } from '@/lib/platform/logging/logger';

const logger = createLogger('import:handler');

function logRemovedCharges(hoaId: string, removal: ChargeRemoval) {
  if (removal.removed === 0) return;
  const level = needsChargeRemovalConfirmation(removal) ? 'warn' : 'info';
  logger[level](
    { hoaId, deletedCharges: removal.removed },
    'Removed charges missing from the file'
  );
}

/** Writes one HOA's parsed data inside the given transaction. */
export async function importHoaInTransaction(
  tx: TransactionClient,
  hoaId: string,
  { apartments, chargeEntries, notificationData, paymentData }: ParsedHoaFiles,
  result: HOAImportResult,
  options: ImportOptions
): Promise<void> {
  // Upsert HOA and update WMB dates
  const hoa = await tx.homeownersAssociation.upsert({
    where: { externalId: hoaId },
    create: { externalId: hoaId, name: hoaId },
    update: {
      ...(result.apartmentsDataDate !== undefined && {
        apartmentsDataDate: result.apartmentsDataDate,
      }),
      ...(result.chargesDataDate !== undefined && {
        chargesDataDate: result.chargesDataDate,
      }),
      ...(result.notificationsDataDate !== undefined && {
        notificationsDataDate: result.notificationsDataDate,
      }),
    },
  });

  if (options.cleanImport) {
    logger.info({ hoaId }, 'Clean import: deleting existing data');

    const deletedCharges = await tx.charge.deleteMany({
      where: {
        apartment: {
          is: { homeownersAssociationId: hoa.id },
        },
      },
    });
    const deletedNotifications = await tx.chargeNotification.deleteMany({
      where: {
        apartment: {
          is: { homeownersAssociationId: hoa.id },
        },
      },
    });
    const deletedPayments = await tx.payment.deleteMany({
      where: {
        apartment: {
          is: { homeownersAssociationId: hoa.id },
        },
      },
    });

    logger.info(
      {
        hoaId,
        deletedCharges: deletedCharges.count,
        deletedNotifications: deletedNotifications.count,
        deletedPayments: deletedPayments.count,
      },
      'Clean import: deleted existing data'
    );
  }

  const { map: apartmentMap } = await importApartments(
    tx,
    hoa,
    apartments,
    result.apartments,
    options.now
  );

  if (chargeEntries && result.charges) {
    await importCharges(
      tx,
      apartmentMap,
      chargeEntries,
      result.charges,
      result.warnings
    );
    const removal: ChargeRemoval = {
      removed: result.charges.deleted,
      kept: result.charges.total - result.charges.skipped,
    };
    if (
      needsChargeRemovalConfirmation(
        removal,
        options.confirmedChargeRemovals?.[hoaId]
      )
    ) {
      throw new ChargeRemovalUnconfirmedError(removal);
    }
    logRemovedCharges(hoaId, removal);
  }

  if (notificationData && result.notifications) {
    await importNotifications(
      tx,
      hoa,
      apartmentMap,
      notificationData,
      result.notifications
    );
  }

  if (paymentData && result.payments) {
    await validateCrossYearBalances(
      tx,
      apartmentMap,
      paymentData.entries,
      result.warnings
    );

    if (!options.skipValidation) {
      await validateBalanceDrift(
        tx,
        apartmentMap,
        paymentData.entries,
        result.warnings
      );
    }

    await importPayments(
      tx,
      apartmentMap,
      paymentData.entries,
      result.payments
    );
  }

  result.warnings.push(
    ...buildSkippedRecordWarnings(apartmentMap, {
      charges: chargeEntries?.map((e) => ({
        ownerId: e.id,
        apartmentId: e.apartmentExternalId,
      })),
      notifications: notificationData?.entries.map((e) => ({
        ownerId: e.externalId,
        apartmentId: e.apartmentCode,
      })),
      payments: paymentData?.entries.map((e) => ({
        ownerId: e.externalId,
        apartmentId: e.apartmentCode,
      })),
    })
  );
}
