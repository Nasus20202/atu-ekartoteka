import type { MutationResult } from '@/mutations/mutation-result';
import { sendMutation } from '@/platform/api/mutation';

/** `PATCH /api/admin/hoa` with `{ id, name }` (the old `renameHoa`). */
export function renameHoa(
  id: string,
  name: string
): Promise<MutationResult<{ id: string; name: string }>> {
  return sendMutation('PATCH', '/api/admin/hoa', {
    id,
    name,
  });
}
