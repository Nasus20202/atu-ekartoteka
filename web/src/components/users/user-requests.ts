import type { NewUserFormData } from '@/components/users/types';
import type { AccountStatus } from '@/lib/auth/types/account';
import { createUser, updateUserStatus } from '@/mutations/users/users';

const UPDATE_USER_FAILED_MESSAGE = 'Nie udało się zaktualizować użytkownika';
const CREATE_USER_FAILED_MESSAGE = 'Nie udało się utworzyć użytkownika';

/** Resolves to an error message, or null when the action succeeded. */
async function errorOf(
  action: Promise<{ ok: boolean; error?: string }>,
  fallbackError: string
): Promise<string | null> {
  try {
    const result = await action;
    return result.ok ? null : result.error || fallbackError;
  } catch {
    return fallbackError;
  }
}

export function updateUserRequest(payload: {
  userId: string;
  status: AccountStatus;
  apartmentIds?: string[];
}): Promise<string | null> {
  return errorOf(updateUserStatus(payload), UPDATE_USER_FAILED_MESSAGE);
}

export function createUserRequest(
  data: NewUserFormData
): Promise<string | null> {
  return errorOf(createUser(data), CREATE_USER_FAILED_MESSAGE);
}
