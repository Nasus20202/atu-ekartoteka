import { describe, expect, it } from 'vitest';

import { countByKind } from '@/lib/shared/utils/count-by-kind';

describe('countByKind', () => {
  it('counts the items of each kind', () => {
    expect(countByKind([{ kind: 'a' }, { kind: 'b' }, { kind: 'a' }])).toEqual({
      a: 2,
      b: 1,
    });
  });

  it('returns an empty object for no items', () => {
    expect(countByKind([])).toEqual({});
  });

  it('ignores every field but the kind', () => {
    const withMessage = [{ kind: 'a', message: 'owner name' }];

    expect(countByKind(withMessage)).toEqual({ a: 1 });
  });
});
