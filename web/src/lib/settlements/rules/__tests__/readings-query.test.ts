import { describe, expect, it } from 'vitest';

import type { MeterReadingDto } from '@/lib/settlements/dto/settlement-view-dto';
import {
  selectReadings,
  toReadingsQuery,
} from '@/lib/settlements/rules/readings-query';

const DEFAULT_READING_SORT = { key: 'endDate', direction: 'desc' } as const;

const reading = (
  overrides: Partial<MeterReadingDto> = {}
): MeterReadingDto => ({
  id: 'r1',
  device: 'CW 01',
  serialNumber: '1891800',
  label: 'Ciepła woda',
  unit: 'm3',
  startDate: '2026-04-30',
  startValue: '100',
  endDate: '2026-09-30',
  endValue: '150',
  consumption: '50',
  utilityName: 'Woda',
  ...overrides,
});

describe('toReadingsQuery', () => {
  it('defaults to the newest readings first', () => {
    expect(toReadingsQuery(null, null, null)).toEqual({
      meter: null,
      sort: DEFAULT_READING_SORT,
    });
  });

  it('reads a known sort with its direction', () => {
    expect(toReadingsQuery('CW 01', 'consumption', 'asc')).toEqual({
      meter: 'CW 01',
      sort: { key: 'consumption', direction: 'asc' },
    });
  });

  it.each([
    ['an unknown key', 'bogus', 'asc'],
    ['an unknown direction', 'endDate', 'sideways'],
    ['a key without its direction', 'endDate', null],
    ['a direction without its key', null, 'asc'],
  ])('falls back to the default for %s', (_name, key, direction) => {
    expect(toReadingsQuery(null, key, direction).sort).toEqual(
      DEFAULT_READING_SORT
    );
  });

  it('keeps the meter on its own', () => {
    expect(toReadingsQuery('CW 01', null, null).meter).toBe('CW 01');
  });
});

describe('selectReadings', () => {
  it('narrows to the chosen meter', () => {
    const readings = [
      reading({ id: 'r1', device: 'CW 01' }),
      reading({ id: 'r2', device: 'CO 01' }),
    ];

    const selected = selectReadings(readings, {
      meter: 'CO 01',
      sort: DEFAULT_READING_SORT,
    });

    expect(selected.map(({ id }) => id)).toEqual(['r2']);
  });

  it('orders by a numeric column in both directions', () => {
    const readings = [
      reading({ id: 'r1', startValue: '300' }),
      reading({ id: 'r2', startValue: '100' }),
      reading({ id: 'r3', startValue: '200' }),
    ];

    const asc = selectReadings(readings, {
      meter: null,
      sort: { key: 'startValue', direction: 'asc' },
    });
    const desc = selectReadings(readings, {
      meter: null,
      sort: { key: 'startValue', direction: 'desc' },
    });

    expect(asc.map(({ id }) => id)).toEqual(['r2', 'r3', 'r1']);
    expect(desc.map(({ id }) => id)).toEqual(['r1', 'r3', 'r2']);
  });

  it('orders days chronologically', () => {
    const readings = [
      reading({ id: 'r1', endDate: '2026-09-30' }),
      reading({ id: 'r2', endDate: '2025-04-30' }),
    ];

    const selected = selectReadings(readings, {
      meter: null,
      sort: { key: 'endDate', direction: 'asc' },
    });

    expect(selected.map(({ id }) => id)).toEqual(['r2', 'r1']);
  });

  it('orders text with the numbers in it naturally', () => {
    const readings = [
      reading({ id: 'r1', device: 'CW 10' }),
      reading({ id: 'r2', device: 'CW 2' }),
      reading({ id: 'r3', device: 'CW 1' }),
    ];

    const selected = selectReadings(readings, {
      meter: null,
      sort: { key: 'device', direction: 'asc' },
    });

    expect(selected.map(({ id }) => id)).toEqual(['r3', 'r2', 'r1']);
  });

  it('breaks ties by the newest reading, then device and id', () => {
    const readings = [
      reading({ id: 'r2', device: 'CW 02', endDate: '2026-09-30' }),
      reading({ id: 'r1', device: 'CW 01', endDate: '2026-09-30' }),
      reading({ id: 'r3', device: 'CW 01', endDate: '2026-04-30' }),
    ];

    const selected = selectReadings(readings, {
      meter: null,
      sort: { key: 'consumption', direction: 'asc' },
    });

    expect(selected.map(({ id }) => id)).toEqual(['r1', 'r2', 'r3']);
  });

  it('does not mutate the given list', () => {
    const readings = [
      reading({ id: 'r1', startValue: '300' }),
      reading({ id: 'r2', startValue: '100' }),
    ];

    selectReadings(readings, {
      meter: null,
      sort: { key: 'startValue', direction: 'asc' },
    });

    expect(readings.map(({ id }) => id)).toEqual(['r1', 'r2']);
  });
});
