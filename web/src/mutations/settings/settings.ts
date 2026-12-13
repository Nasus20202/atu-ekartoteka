import type { AppSettingsUpdate } from '@/lib/settings/app-settings-dto';
import type { MutationResult } from '@/mutations/mutation-result';
import { sendMutation } from '@/platform/api/mutation';

/** Updates the given settings; the answer holds the stored values of those keys. */
export function updateSettings(
  input: AppSettingsUpdate
): Promise<MutationResult<AppSettingsUpdate>> {
  return sendMutation('PATCH', '/api/admin/settings', input);
}
