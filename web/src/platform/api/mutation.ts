import { GENERIC_ERROR_MESSAGE } from '@/lib/shared/utils/error-message';
import type { MutationResult } from '@/mutations/mutation-result';
import { HTTP_STATUS } from '@/platform/api/api-error';
import { invalidateApiQueries } from '@/platform/api/api-keys';
import { apiClient } from '@/platform/api/client';
import { translateApiError } from '@/platform/api/error-messages';

export type MutationMethod = 'POST' | 'PUT' | 'PATCH' | 'DELETE';

type FailureCode = Extract<MutationResult<never>, { ok: false }>['code'];

const STATUS_CODES: Record<number, FailureCode> = {
  [HTTP_STATUS.badRequest]: 'invalid',
  [HTTP_STATUS.unauthorized]: 'unauthenticated',
  [HTTP_STATUS.forbidden]: 'forbidden',
  [HTTP_STATUS.notFound]: 'not-found',
};
const FAILURE_CODES: readonly string[] = [
  ...Object.values(STATUS_CODES),
  'failed',
];

type DynamicCall = (
  path: string,
  init?: unknown
) => Promise<{ data: unknown; error: unknown; response: Response }>;

function failure(status: number, body: unknown): MutationResult<never> {
  const fields = (body ?? {}) as { message?: unknown; code?: unknown };
  const code =
    typeof fields.code === 'string' && FAILURE_CODES.includes(fields.code)
      ? (fields.code as FailureCode)
      : (STATUS_CODES[status] ?? 'failed');

  return {
    ok: false,
    error:
      typeof fields.message === 'string' && fields.message
        ? translateApiError(fields.message, code)
        : GENERIC_ERROR_MESSAGE,
    code,
  } as MutationResult<never>;
}

async function send(method: MutationMethod, path: string, body: unknown) {
  // The generated client is typed by path; mutation callers address it by
  // method and path strings, so dispatch through one cast at this boundary.
  const calls = apiClient as unknown as Record<string, DynamicCall>;
  const call = calls[method];
  if (!call) throw new TypeError(`unsupported method ${method}`);
  const { data, error, response } = await call(path, {
    body,
    headers: { Accept: 'application/json' },
  });
  return { response, payload: response.ok ? data : error };
}

/**
 * Sends a mutation and maps an HTTP error status to a failure result, so it
 * never rejects for one; only a request that got no answer rejects.
 */
export async function sendMutation<T>(
  method: MutationMethod,
  path: string,
  body?: unknown
): Promise<MutationResult<T>> {
  const { response, payload } = await send(method, path, body);

  if (response.ok) await invalidateApiQueries(path);
  return response.ok
    ? { ok: true, data: payload as T }
    : failure(response.status, payload);
}

/**
 * For the public auth mutations (`POST /api/auth/register`,
 * `/api/auth/password/forgot`, `/api/auth/password/reset`,
 * `/api/auth/email/verify`): they answer 200 with the result object
 * itself for every outcome, so the status never tells whether an account exists.
 */
export async function sendResultMutation<T>(
  method: MutationMethod,
  path: string,
  body?: unknown
): Promise<MutationResult<T>> {
  const { response, payload } = await send(method, path, body);
  const result = payload as MutationResult<T> | undefined;

  if (response.ok && typeof result?.ok === 'boolean') {
    if (result.ok) await invalidateApiQueries(path);
    return result.ok
      ? result
      : { ...result, error: translateApiError(result.error) };
  }
  return failure(response.status, payload);
}
