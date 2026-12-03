import { createEmptyStats } from '@/lib/import/rules/utils';
import type {
  ChargeRemoval,
  HOAImportResult,
} from '@/lib/import/types/import-result';
import { createLogger } from '@/lib/platform/logging/logger';
import { CHARGE_FORMS, formatCountPl } from '@/lib/shared/utils/pluralize';

const logger = createLogger('import:handler');

/** Nothing was saved, so the result shows no counts, only what is waiting. */
export function holdBackChargeRemoval(
  hoaId: string,
  result: HOAImportResult,
  removal: ChargeRemoval
) {
  logger.warn(
    { hoaId, removedCharges: removal.removed },
    'Charge removal needs confirmation, HOA rolled back'
  );
  result.apartments = createEmptyStats();
  delete result.charges;
  delete result.notifications;
  delete result.payments;
  // The removals were rolled back, so they are not reported as done
  result.warnings = result.warnings.filter(
    ({ kind }) => kind !== 'charges-removed'
  );
  result.pendingChargeRemoval = removal;
  result.errors.push({
    kind: 'charge-removal-unconfirmed',
    message: `Usunięcie ${formatCountPl(removal.removed, CHARGE_FORMS)} wymaga potwierdzenia`,
  });
}
