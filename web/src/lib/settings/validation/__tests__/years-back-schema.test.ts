import { describe, expect, it } from 'vitest';

import {
  MAX_TENANT_HISTORY_YEARS_BACK,
  MIN_TENANT_HISTORY_YEARS_BACK,
} from '@/lib/settings/rules/constants';
import {
  readYearsBack,
  YEARS_BACK_INVALID_MESSAGE,
  yearsBackSchema,
} from '@/lib/settings/validation/years-back-schema';

describe('readYearsBack', () => {
  it('reads whole numbers within the range, ignoring surrounding spaces', () => {
    expect(readYearsBack(String(MIN_TENANT_HISTORY_YEARS_BACK))).toBe(
      MIN_TENANT_HISTORY_YEARS_BACK
    );
    expect(readYearsBack(` ${MAX_TENANT_HISTORY_YEARS_BACK} `)).toBe(
      MAX_TENANT_HISTORY_YEARS_BACK
    );
  });

  it('rejects empty, fractional, negative and out of range values', () => {
    for (const text of ['', ' ', '1.5', '-1', '21', 'abc', '1e1']) {
      expect(readYearsBack(text), text).toBeNull();
    }
  });
});

describe('yearsBackSchema', () => {
  it('reports the allowed range in Polish', () => {
    const result = yearsBackSchema.safeParse({ yearsBack: '99' });

    expect(result.success).toBe(false);
    expect(result.error?.issues[0].message).toBe(YEARS_BACK_INVALID_MESSAGE);
    expect(YEARS_BACK_INVALID_MESSAGE).toBe(
      'Podaj liczbę całkowitą od 0 do 20'
    );
  });
});
