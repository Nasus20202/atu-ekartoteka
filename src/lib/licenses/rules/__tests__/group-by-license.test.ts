import { describe, expect, it } from 'vitest';

import { groupByLicense } from '@/lib/licenses/rules/group-by-license';
import type { ThirdPartyPackage } from '@/lib/licenses/types/third-party-package';

const pkg = (name: string, license: string): ThirdPartyPackage => ({
  name,
  version: '1.0.0',
  license,
  author: null,
  homepage: null,
});

describe('groupByLicense', () => {
  it('puts the largest licence group first and sorts ties by licence name', () => {
    const groups = groupByLicense([
      pkg('zod', 'MIT'),
      pkg('pino', 'MIT'),
      pkg('lru', 'ISC'),
      pkg('tslib', 'Apache-2.0'),
      pkg('ajv', 'Apache-2.0'),
      pkg('debug', 'BSD-3-Clause'),
    ]);

    expect(groups.map(([license]) => license)).toEqual([
      'Apache-2.0',
      'MIT',
      'BSD-3-Clause',
      'ISC',
    ]);
    expect(groups[1][1].map((item) => item.name)).toEqual(['zod', 'pino']);
  });

  it('returns no groups for an empty list', () => {
    expect(groupByLicense([])).toEqual([]);
  });
});
