import type { MutationResult } from '@/mutations/mutation-result';
import { sendMutation } from '@/platform/api/mutation';

/**
 * `PATCH /api/admin/apartments` with `{ apartmentId, isActive }`
 * (the old `setApartmentActive`).
 */
export function setApartmentActive(
  apartmentId: string,
  isActive: boolean
): Promise<MutationResult<{ id: string; isActive: boolean }>> {
  return sendMutation('PATCH', '/api/admin/apartments', {
    apartmentId,
    isActive,
  });
}
