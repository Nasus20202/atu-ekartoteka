import type { ImportResult } from '@/components/import/types';

/**
 * The errors a result reports as failures. A held back charge removal is a
 * question the alert on its card asks, so its error is not repeated elsewhere.
 */
export function reportableErrors({
  errors,
  pendingChargeRemoval,
}: ImportResult) {
  return pendingChargeRemoval ? [] : errors;
}
