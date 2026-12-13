import { render, screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { ImportResults } from '@/components/import/import-results';
import type { ImportResponse } from '@/components/import/types';
import { REVEAL_CLASS } from '@/components/layout/reveal';

const STATS = { created: 0, updated: 0, skipped: 0, deleted: 0, total: 0 };

function response(deleted: number): ImportResponse {
  return {
    success: true,
    errors: [],
    results: [
      {
        hoaId: 'TEST02',
        apartments: { ...STATS, total: 3 },
        charges: { ...STATS, created: 4, deleted, total: 12 },
        errors: [],
        warnings: Array.from({ length: deleted }, (_, index) => ({
          kind: 'charges-removed' as const,
          apartmentExternalId: 'APT001',
          period: '2026-10',
          lineNo: index + 3,
          message: `Usunięto naliczenie „Woda ${index}” (kwota 12.50): brak w nal_czynsz.txt`,
        })),
      },
    ],
  };
}

describe('ImportResults removed charges', () => {
  it('shows the removed count and the warning group', () => {
    render(<ImportResults response={response(2)} />);

    const removed = screen.getByText('Usuniętych');
    expect(removed.previousElementSibling).toHaveTextContent('2');
    expect(screen.getByText('Usunięte naliczenia (2)')).toBeInTheDocument();
    expect(
      screen.getByText(
        /Lokal APT001, okres 2026-10, linia 3: Usunięto naliczenie „Woda 0”/
      )
    ).toBeInTheDocument();
    expect(
      screen.getByText('Łącznie usunięto 2 naliczenia w 1 lok.')
    ).toBeInTheDocument();
  });

  it('shows nothing about removals when none happened', () => {
    render(<ImportResults response={response(0)} />);

    expect(screen.queryByText('Usuniętych')).not.toBeInTheDocument();
    expect(screen.queryByText(/Usunięte naliczenia/)).not.toBeInTheDocument();
  });

  it('keeps the result inside the revealed region', () => {
    render(<ImportResults response={response(1)} />);

    const region = screen.getByRole('region', { name: 'Wynik importu' });
    REVEAL_CLASS.split(' ').forEach((name) => expect(region).toHaveClass(name));
    expect(within(region).getByText('Usuniętych')).toBeInTheDocument();
  });
});
