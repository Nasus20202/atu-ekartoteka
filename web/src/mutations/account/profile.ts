import type { UserDto } from '@/lib/users/dto/user-dto';
import type { MutationResult } from '@/mutations/mutation-result';
import { sendMutation } from '@/platform/api/mutation';

interface ProfileInput {
  name?: string | null;
  currentPassword?: string;
  newPassword?: string;
}

/** Changes the name and, with the current password or a forced change, the password. */
export function updateProfile(
  input: ProfileInput
): Promise<MutationResult<UserDto>> {
  return sendMutation('PATCH', '/api/account/profile', input);
}
