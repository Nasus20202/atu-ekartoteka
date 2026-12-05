import { describe, expect, it } from 'vitest';

import { Prisma } from '@/generated/prisma/browser';
import { cn, formatCurrency } from '@/lib/shared/utils';

describe('cn', () => {
  it('keeps an earlier leading class after a plain font size', () => {
    expect(cn('leading-none', 'text-sm')).toBe('leading-none text-sm');
  });

  it('lets a font size with a line height override leading', () => {
    expect(cn('leading-none', 'text-sm/6')).toBe('text-sm/6');
  });
});

describe('formatCurrency', () => {
  it('formats numbers', () => {
    expect(formatCurrency(123.45)).toBe('123,45 zł');
  });

  it('formats strings', () => {
    expect(formatCurrency('123.45')).toBe('123,45 zł');
  });

  it('formats Prisma decimals', () => {
    expect(formatCurrency(new Prisma.Decimal('123.4500'))).toBe('123,45 zł');
  });
});
