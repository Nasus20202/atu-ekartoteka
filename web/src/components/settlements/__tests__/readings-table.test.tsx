import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { utilityDto } from '@/__tests__/helpers/settlement-pdf/settlement-dtos';
import { ReadingsTable } from '@/components/settlements/readings-table';
import type { MeterReadingDto } from '@/lib/settlements/dto/settlement-view-dto';

const update = vi.hoisted(() => vi.fn());

vi.mock('@/components/settlements/use-settlement-params', () => ({
  useSettlementParams: () => ({ update }),
}));

const [meter] = utilityDto().utilities[0].meters;
const METERS = [
  { device: meter.device, label: meter.label },
  { device: 'CO 01', label: 'CO mieszkania' },
];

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

/** The table reads its state from the address, as the page leaves it. */
const renderTable = (query = '', readings = [meter]) => {
  window.history.replaceState(null, '', `/dashboard/settlements/a1${query}`);
  return render(<ReadingsTable readings={readings} readingMeters={METERS} />);
};

const header = (name: string) => screen.getByRole('columnheader', { name });

const rows = () =>
  within(screen.getByRole('table')).getAllByRole('row').slice(1);

const columnTexts = (index: number) =>
  rows().map((row) => within(row).getAllByRole('cell')[index]?.textContent);

describe('ReadingsTable', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    window.history.replaceState(null, '', '/dashboard/settlements/a1');
  });

  it('marks the newest readings as the default order', () => {
    renderTable();

    expect(header('Data końc.')).toHaveAttribute('aria-sort', 'descending');
    expect(header('Zużycie')).toHaveAttribute('aria-sort', 'none');
  });

  it('falls back to the default order for an unknown sort of the address', () => {
    renderTable('?readingSort=bogus&readingOrder=asc');

    expect(header('Data końc.')).toHaveAttribute('aria-sort', 'descending');
  });

  it('asks for a column in ascending order, then reverses it', async () => {
    const { unmount } = renderTable();
    await userEvent.click(screen.getByRole('button', { name: 'Zużycie' }));

    expect(update).toHaveBeenCalledWith({
      readingSort: 'consumption',
      readingOrder: 'asc',
    });
    unmount();

    renderTable('?readingSort=consumption&readingOrder=asc');
    await userEvent.click(screen.getByRole('button', { name: 'Zużycie' }));

    expect(update).toHaveBeenLastCalledWith({
      readingSort: 'consumption',
      readingOrder: 'desc',
    });
  });

  it('asks a date column for the newest first', async () => {
    renderTable();
    await userEvent.click(screen.getByRole('button', { name: 'Data pocz.' }));

    expect(update).toHaveBeenCalledWith({
      readingSort: 'startDate',
      readingOrder: 'desc',
    });
  });

  it('narrows to one meter and back to all of them', async () => {
    const { unmount } = renderTable();
    await userEvent.click(screen.getByRole('button', { name: 'Licznik' }));
    await userEvent.click(
      screen.getByRole('menuitemradio', { name: 'CO mieszkania (CO 01)' })
    );

    expect(update).toHaveBeenCalledWith({ meter: 'CO 01' });
    unmount();

    renderTable('?meter=CO+01');
    await userEvent.click(screen.getByRole('button', { name: 'Licznik' }));
    await userEvent.click(
      screen.getByRole('menuitemradio', { name: 'Wszystkie liczniki' })
    );

    expect(update).toHaveBeenLastCalledWith({ meter: null });
  });

  it('filters the loaded readings by the meter of the address', () => {
    renderTable('?meter=CO+01', [
      reading({ id: 'r1', device: 'CW 01' }),
      reading({ id: 'r2', device: 'CO 01' }),
    ]);

    expect(rows()).toHaveLength(1);
    expect(columnTexts(0)[0]).toContain('CO 01');
  });

  it('orders the loaded readings by the sort of the address', () => {
    renderTable('?readingSort=startValue&readingOrder=asc', [
      reading({ id: 'r1', startValue: '300' }),
      reading({ id: 'r2', startValue: '100' }),
      reading({ id: 'r3', startValue: '200' }),
    ]);

    expect(columnTexts(3)).toEqual(['100,000', '200,000', '300,000']);
  });

  it('orders devices with the numbers in their names', () => {
    renderTable('?readingSort=device&readingOrder=asc', [
      reading({ id: 'r1', device: 'CW 10' }),
      reading({ id: 'r2', device: 'CW 2' }),
    ]);

    expect(columnTexts(0)[0]).toContain('CW 2');
    expect(columnTexts(0)[1]).toContain('CW 10');
  });

  it('names a meter without its own label once', async () => {
    window.history.replaceState(null, '', '/dashboard/settlements/a1');
    render(
      <ReadingsTable
        readings={[meter]}
        readingMeters={[...METERS, { device: 'XY 1', label: 'XY 1' }]}
      />
    );

    await userEvent.click(screen.getByRole('button', { name: 'Licznik' }));

    expect(
      screen.getByRole('menuitemradio', { name: 'XY 1' })
    ).toBeInTheDocument();
  });

  it('keeps the filter reachable while a meter is chosen', () => {
    renderTable('?meter=XY+9', []);

    expect(screen.getByRole('button', { name: 'Licznik' })).toBeInTheDocument();
  });

  it('animates the rows in after a change', () => {
    renderTable();

    const [, body] = within(screen.getByRole('table')).getAllByRole('rowgroup');
    expect(body).toHaveClass('motion-safe:animate-view-switch');
  });

  it('says when the chosen meter has no reading', () => {
    renderTable('?meter=XY+9', []);

    expect(
      screen.getByText('Brak odczytów wybranego licznika.')
    ).toBeInTheDocument();
  });
});
