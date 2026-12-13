import { describe, expect, it } from 'vitest';

import {
  annualResultTitle,
  describeUsage,
  resultKind,
  utilityHeading,
  utilityResultTitle,
} from '@/lib/settlements/rules/view-wording';

describe('resultKind', () => {
  it('classifies zero, debt and overpayment', () => {
    expect(resultKind('0')).toBe('even');
    expect(resultKind('0.00')).toBe('even');
    expect(resultKind('12.50')).toBe('due');
    expect(resultKind('-3')).toBe('overpaid');
  });
});

describe('result titles', () => {
  it('titles utility settlements by kind', () => {
    expect(utilityResultTitle('0')).toBe('Rozliczenie mediów');
    expect(utilityResultTitle('5')).toBe('Niedopłata za media');
    expect(utilityResultTitle('-5')).toBe('Nadpłata za media');
  });

  it('titles annual settlements with the year', () => {
    expect(annualResultTitle('0', '20251231')).toBe('Suma za 2025 rok');
    expect(annualResultTitle('5', '20251231')).toBe(
      'Suma: niedopłata za 2025 rok'
    );
    expect(annualResultTitle('-5', '20251231')).toBe(
      'Suma: nadpłata za 2025 rok'
    );
  });

  it('shows the code alone when the name repeats it', () => {
    expect(utilityHeading('water', 'water')).toBe('water');
    expect(utilityHeading('Woda zimna', 'water')).toBe('Woda zimna (water)');
  });
});

describe('describeUsage', () => {
  it('returns null without a positive advance or with negative consumption', () => {
    expect(describeUsage('10', '0')).toBeNull();
    expect(describeUsage('10', '-5')).toBeNull();
    expect(describeUsage('-1', '100')).toBeNull();
  });

  it('reports the used share of the advance', () => {
    expect(describeUsage('50', '100')).toEqual({
      used: 50,
      excess: 0,
      label: 'Wykorzystano 50 procent zaliczki',
    });
  });

  it('does not claim the whole advance when rounding reaches it', () => {
    expect(describeUsage('99.9', '100')?.used).toBe(99);
    expect(describeUsage('100', '100')).toEqual({
      used: 100,
      excess: 0,
      label: 'Wykorzystano 100 procent zaliczki',
    });
  });

  it('reports consumption over the advance', () => {
    expect(describeUsage('150', '100')).toEqual({
      used: 67,
      excess: 33,
      label: 'Zużycie przekroczyło zaliczkę o 50 procent',
    });
  });

  it('claims at least one percent over the advance', () => {
    const usage = describeUsage('100.20', '100');
    expect(usage?.label).toBe('Zużycie przekroczyło zaliczkę o 1 procent');
    expect(usage?.excess).toBe(0);
  });
});
