import type { MutationResult } from '@/mutations/mutation-result';
import { sendMutation } from '@/platform/api/mutation';

export interface TotpSetupData {
  secret: string;
  provisioningUri: string;
  recoveryCodes: string[];
}

export interface TotpConfirmData {
  recoveryCodes: string[];
}

/** Starts 2FA enrollment: returns the secret, provisioning URI and recovery codes. */
export function setupTotp(): Promise<MutationResult<TotpSetupData>> {
  return sendMutation('POST', '/api/account/totp/setup');
}

/** Confirms 2FA enrollment with a TOTP code and the recovery codes from setup. */
export function confirmTotp(
  code: string,
  recoveryCodes: string[]
): Promise<MutationResult<TotpConfirmData>> {
  return sendMutation('POST', '/api/account/totp/confirm', {
    code,
    recoveryCodes,
  });
}

/** Disables 2FA with the current TOTP code. */
export function disableTotp(
  code: string
): Promise<MutationResult<{ ok: boolean }>> {
  return sendMutation('POST', '/api/account/totp/disable', { code });
}

/** Regenerates recovery codes with the current TOTP code. */
export function regenerateRecoveryCodes(
  code: string
): Promise<MutationResult<TotpConfirmData>> {
  return sendMutation('POST', '/api/account/totp/recovery-codes', { code });
}
