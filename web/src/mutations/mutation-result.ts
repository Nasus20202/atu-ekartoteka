type MutationDenied = {
  ok: false;
  error: string;
  code: 'unauthenticated' | 'forbidden';
};

type MutationFailure = {
  ok: false;
  error: string;
  code: 'invalid' | 'not-found' | 'failed';
};

/** What a mutation returns: typed data, or the reason it did nothing. */
export type MutationResult<T> =
  { ok: true; data: T } | MutationDenied | MutationFailure;

/** The data of a successful result; throws the failure message otherwise. */
export function unwrapResult<T>(result: MutationResult<T>): T {
  if (result.ok) {
    return result.data;
  }

  throw new Error(result.error);
}
