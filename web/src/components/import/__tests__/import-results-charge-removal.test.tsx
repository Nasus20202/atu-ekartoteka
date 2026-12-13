import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';

import { ImportResults } from '@/components/import/import-results';
import type { ImportResponse } from '@/components/import/types';

const EMPTY_STATS = {
  created: 0,
  updated: 0,
  skipped: 0,
  deleted: 0,
  total: 0,
};

function held(removed: number, kept = 4): ImportResponse {
  return {
    success: false,
    errors: [],
    results: [
      {
        hoaId: 'TEST02',
        apartments: EMPTY_STATS,
        warnings: [],
        pendingChargeRemoval: { removed, kept },
        errors: [
          {
            kind: 'charge-removal-unconfirmed',
            message: `Import wstrzymany: usunąłby ${removed} naliczeń`,
          },
        ],
      },
    ],
  };
}

describe('ImportResults held back charge removal', () => {
  it('shows the alert with the count and the confirm button', () => {
    render(
      <ImportResults response={held(55)} onConfirmChargeRemovals={vi.fn()} />
    );

    expect(
      screen.getByText('Import wstrzymany: wspólnota nie została zmieniona')
    ).toBeInTheDocument();
    expect(
      screen.getByRole('button', {
        name: 'Zaimportuj ponownie z usunięciem 55 naliczeń',
      })
    ).toBeEnabled();
  });

  it('states how much of the charges would go', () => {
    render(
      <ImportResults response={held(55, 4)} onConfirmChargeRemovals={vi.fn()} />
    );

    expect(screen.getByText('55 z 59 naliczeń (93%)')).toBeInTheDocument();
  });

  it('confirms the removal for that association', async () => {
    const onConfirm = vi.fn();
    render(
      <ImportResults response={held(55)} onConfirmChargeRemovals={onConfirm} />
    );

    await userEvent.click(
      screen.getByRole('button', { name: /Zaimportuj ponownie/ })
    );

    expect(onConfirm).toHaveBeenCalledExactlyOnceWith({ TEST02: 55 });
  });

  it('disables the button while an import runs', () => {
    render(
      <ImportResults
        response={held(55)}
        busy
        onConfirmChargeRemovals={vi.fn()}
      />
    );

    expect(
      screen.getByRole('button', { name: /Zaimportuj ponownie/ })
    ).toBeDisabled();
  });

  it('says it once: no error boxes and no counts around the alert', () => {
    render(
      <ImportResults response={held(55)} onConfirmChargeRemovals={vi.fn()} />
    );

    expect(screen.queryByText(/Błędy walidacji/)).not.toBeInTheDocument();
    expect(screen.queryByText(/Wspólnoty z błędami/)).not.toBeInTheDocument();
    expect(screen.queryByText(/Błędy plików/)).not.toBeInTheDocument();
    expect(screen.queryByText(/wymaga potwierdzenia/)).not.toBeInTheDocument();
    expect(screen.queryByText('Mieszkania')).not.toBeInTheDocument();
    expect(screen.queryByText('Naliczenia')).not.toBeInTheDocument();
  });

  it('offers no error download for a question the alert already asks', () => {
    render(
      <ImportResults response={held(55)} onConfirmChargeRemovals={vi.fn()} />
    );

    expect(
      screen.queryByRole('button', { name: /Pobierz/ })
    ).not.toBeInTheDocument();
  });

  it('keeps the error download when the held back result has warnings', () => {
    const response = held(55);
    response.results[0].warnings = [
      {
        kind: 'skipped-records',
        apartmentExternalId: 'APT1',
        message: 'Pominięto rekord',
      },
    ];

    render(
      <ImportResults response={response} onConfirmChargeRemovals={vi.fn()} />
    );

    expect(
      screen.getByRole('button', { name: 'Pobierz błędy' })
    ).toBeInTheDocument();
  });

  it('shows the alert inside the animated result region', () => {
    render(
      <ImportResults response={held(55)} onConfirmChargeRemovals={vi.fn()} />
    );

    const region = screen.getByRole('region', { name: 'Wynik importu' });
    expect(region).toHaveClass('motion-safe:animate-fade-in');
    expect(region).toContainElement(
      screen.getByText('Import wstrzymany: wspólnota nie została zmieniona')
    );
  });

  it('shows no alert for an ordinary result', () => {
    const response = held(55);
    response.results[0] = {
      ...response.results[0],
      pendingChargeRemoval: undefined,
      errors: [],
    };

    render(
      <ImportResults response={response} onConfirmChargeRemovals={vi.fn()} />
    );

    expect(screen.queryByText(/Import wstrzymany/)).not.toBeInTheDocument();
  });

  describe('several held back associations', () => {
    function heldMany(): ImportResponse {
      const [first] = held(55).results;
      return {
        success: false,
        errors: [],
        results: [
          {
            ...first,
            hoaId: 'DONE01',
            pendingChargeRemoval: undefined,
            errors: [],
          },
          {
            ...first,
            hoaId: 'TEST02',
            pendingChargeRemoval: { removed: 55, kept: 4 },
          },
          {
            ...first,
            hoaId: 'TEST03',
            pendingChargeRemoval: { removed: 20, kept: 5 },
          },
        ],
      };
    }

    it('confirms every held back association with one button', async () => {
      const onConfirm = vi.fn();
      render(
        <ImportResults
          response={heldMany()}
          onConfirmChargeRemovals={onConfirm}
        />
      );

      await userEvent.click(
        screen.getByRole('button', {
          name: 'Zaimportuj ponownie ze wszystkimi usunięciami (2)',
        })
      );

      expect(onConfirm).toHaveBeenCalledExactlyOnceWith({
        TEST02: 55,
        TEST03: 20,
      });
    });

    it('offers no confirm all button for a single held back association', () => {
      render(
        <ImportResults response={held(55)} onConfirmChargeRemovals={vi.fn()} />
      );

      expect(
        screen.queryByRole('button', { name: /wszystkimi usunięciami/ })
      ).not.toBeInTheDocument();
    });

    it('lists the held back associations first', () => {
      render(
        <ImportResults
          response={heldMany()}
          onConfirmChargeRemovals={vi.fn()}
        />
      );

      const titles = screen
        .getAllByText(/^Wspólnota: /)
        .map((node) => node.textContent);
      expect(titles).toEqual([
        'Wspólnota: TEST02',
        'Wspólnota: TEST03',
        'Wspólnota: DONE01',
      ]);
    });
  });
});
