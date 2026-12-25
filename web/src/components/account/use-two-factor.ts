import { useMutation } from '@tanstack/react-query';

import {
  confirmTotp,
  disableTotp,
  regenerateRecoveryCodes,
  setupTotp,
} from '@/mutations/account/totp';
import { invalidateApiQueries } from '@/platform/api/api-keys';

const ACCOUNT_ME_PATH = '/api/account/me';

/**
 * Mutations for TOTP 2FA management in account settings. Each success
 * invalidates the account read: the TOTP endpoints are siblings of
 * `/api/account/me`, not children, so the path-based invalidation in
 * `sendMutation` does not reach it.
 */
export function useTwoFactor() {
  const invalidateAccount = () => invalidateApiQueries(ACCOUNT_ME_PATH);

  const setup = useMutation({
    mutationFn: setupTotp,
    onSuccess: (result) => {
      if (result.ok) void invalidateAccount();
    },
  });

  const confirm = useMutation({
    mutationFn: (input: { code: string; recoveryCodes: string[] }) =>
      confirmTotp(input.code, input.recoveryCodes),
    onSuccess: (result) => {
      if (result.ok) void invalidateAccount();
    },
  });

  const disable = useMutation({
    mutationFn: (code: string) => disableTotp(code),
    onSuccess: (result) => {
      if (result.ok) void invalidateAccount();
    },
  });

  const regenerate = useMutation({
    mutationFn: (code: string) => regenerateRecoveryCodes(code),
    onSuccess: (result) => {
      if (result.ok) void invalidateAccount();
    },
  });

  return { setup, confirm, disable, regenerate };
}
