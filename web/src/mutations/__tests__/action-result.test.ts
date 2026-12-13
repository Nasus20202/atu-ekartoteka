import { describe, expect, it } from 'vitest';

import { type MutationResult, unwrapResult } from '@/mutations/mutation-result';

describe('unwrapResult', () => {
  it('returns the data of a successful result', () => {
    const result: MutationResult<number> = { ok: true, data: 42 };

    expect(unwrapResult(result)).toBe(42);
  });

  it('throws the failure message', () => {
    const result: MutationResult<number> = {
      ok: false,
      code: 'invalid',
      error: 'Brak wymaganych pól',
    };

    expect(() => unwrapResult(result)).toThrow('Brak wymaganych pól');
  });
});
