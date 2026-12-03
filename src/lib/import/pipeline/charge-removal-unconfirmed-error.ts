import type { ChargeRemoval } from '@/lib/import/types/import-result';

/** Thrown inside the HOA transaction so that its deletions are rolled back. */
export class ChargeRemovalUnconfirmedError extends Error {
  constructor(readonly removal: ChargeRemoval) {
    super(`Charge removal of ${removal.removed} needs confirmation`);
    this.name = 'ChargeRemovalUnconfirmedError';
  }
}
