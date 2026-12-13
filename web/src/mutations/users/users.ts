import type { NewUserFormData } from '@/components/users/types';
import type { AccountStatus } from '@/lib/auth/types/account';
import type { UserDto } from '@/lib/users/dto/user-dto';
import type { MutationResult } from '@/mutations/mutation-result';
import { sendMutation } from '@/platform/api/mutation';

interface UpdateUserStatusInput {
  userId: string;
  status: AccountStatus;
  apartmentIds?: string[];
}

/** Changes a user's status, optionally assigning apartments when approved. */
export function updateUserStatus(
  input: UpdateUserStatusInput
): Promise<MutationResult<{ user: UserDto }>> {
  return sendMutation('PATCH', '/api/admin/users', input);
}

/** Creates a user by an administrator; the answer is the created user. */
export function createUser(
  input: NewUserFormData
): Promise<MutationResult<UserDto>> {
  return sendMutation('POST', '/api/admin/users', input);
}
