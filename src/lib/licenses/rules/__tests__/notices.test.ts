import { describe, expect, it } from 'vitest';

import { copyrightLine, copyrightYears } from '@/lib/licenses/rules/notices';

describe('copyrightYears', () => {
  it('shows only the first year in the year the app started', () => {
    expect(copyrightYears(new Date(2025, 10, 20))).toBe('2025');
  });

  it('shows a range from the first year to the current year afterwards', () => {
    expect(copyrightYears(new Date(2026, 5, 1))).toBe('2025–2026');
    expect(copyrightYears(new Date(2028, 0, 15))).toBe('2025–2028');
  });
});

describe('copyrightLine', () => {
  it('names the copyright holder with the year range', () => {
    expect(copyrightLine(new Date(2026, 5, 1))).toBe(
      '© 2025–2026 Krzysztof Nasuta'
    );
  });
});
