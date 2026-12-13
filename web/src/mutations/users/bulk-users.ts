import type { MutationResult } from '@/mutations/mutation-result';
import { sendMutation } from '@/platform/api/mutation';

interface BulkCreateSummary {
  created: number;
  skipped: number;
  errors: number;
  /** Accounts that were created but whose activation email was not delivered. */
  emailFailed: number;
}

interface BulkAssignSummary {
  assigned: number;
  skipped: number;
  errors: number;
}

interface BulkApartmentsInput {
  apartmentIds: string[];
}

/** Creates accounts for the owners of the given unassigned apartments. */
export function bulkCreateAccounts(
  input: BulkApartmentsInput
): Promise<MutationResult<BulkCreateSummary>> {
  return sendMutation('POST', '/api/admin/users/bulk-create', input);
}

/** Assigns the given unassigned apartments to their existing accounts. */
export function bulkAssignAccounts(
  input: BulkApartmentsInput
): Promise<MutationResult<BulkAssignSummary>> {
  return sendMutation('POST', '/api/admin/users/bulk-assign', input);
}
