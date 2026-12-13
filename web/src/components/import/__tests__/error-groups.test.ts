import { describe, expect, it } from 'vitest';

import { groupErrors } from '@/components/import/error-groups';
import type { ImportErrorItem } from '@/lib/import/types/import-error';
const ERROR_GROUPS = {
  'balance-mismatch': {
    title: 'Saldo zamknięcia wpłat',
    description:
      'Saldo zamknięcia w wplaty.txt nie zgadza się z saldem wyliczonym z salda otwarcia, wpłat i naliczeń.',
  },
  'duplicate-records': {
    title: 'Zduplikowane rekordy',
    description:
      'Ten sam rekord występuje w dwóch plikach tej samej wspólnoty.',
  },
  database: {
    title: 'Błędy zapisu w bazie',
    description: 'Nie udało się zapisać części rekordów w bazie danych.',
  },
  transaction: {
    title: 'Błąd transakcji',
    description:
      'Import wspólnoty został przerwany i jej dane nie zostały zmienione.',
  },
  'charge-removal-unconfirmed': {
    title: 'Usunięcie naliczeń wymaga potwierdzenia',
    description:
      'Import usunąłby wyjątkowo dużo naliczeń, więc dane wspólnoty nie zostały zmienione.',
  },
  'missing-files': {
    title: 'Brak plików',
    description: 'Dla wspólnoty nie przesłano żadnego pliku do importu.',
  },
  'file-error': {
    title: 'Pliki nieodczytane lub nierozpoznane',
    description: 'Pliku nie udało się odczytać albo nie został rozpoznany.',
  },
};

function error(
  kind: ImportErrorItem['kind'],
  message: string
): ImportErrorItem {
  return { kind, message };
}

describe('groupErrors', () => {
  it('returns no groups without errors', () => {
    expect(groupErrors([])).toEqual([]);
  });

  it('groups errors by kind in the display order, keeping their order within a group', () => {
    const groups = groupErrors([
      error('transaction', 'T1'),
      error('balance-mismatch', 'B1'),
      error('transaction', 'T2'),
    ]);

    expect(groups.map(({ kind }) => kind)).toEqual([
      'balance-mismatch',
      'transaction',
    ]);
    expect(groups[1].items.map(({ message }) => message)).toEqual(['T1', 'T2']);
  });

  it('attaches the title and description of each kind', () => {
    const [group] = groupErrors([error('database', 'D1')]);

    expect(group.title).toBe(ERROR_GROUPS.database.title);
    expect(group.description).toBe(ERROR_GROUPS.database.description);
  });

  it('keeps the file and HOA fields of batch errors', () => {
    const [group] = groupErrors([
      { kind: 'file-error', file: 'HOA1/a.txt', message: 'Nieznany plik' },
    ]);

    expect(group.items[0]).toMatchObject({ file: 'HOA1/a.txt' });
  });
});
