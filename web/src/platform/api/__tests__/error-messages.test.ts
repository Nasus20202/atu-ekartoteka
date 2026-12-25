import { describe, expect, it } from 'vitest';

import {
  ERROR_CODE_MESSAGES,
  type ErrorCode,
} from '@/platform/api/error-codes';

const SERVER_CODES: ErrorCode[] = [
  'failed',
  'forbidden',
  'invalid',
  'invalid-credentials',
  'not-found',
  'password-change-required',
  'totp-required',
  'unauthenticated',
  'validation',
];
import { translateApiError } from '@/platform/api/error-messages';

describe('translateApiError', () => {
  it('translates an exact API message to its Polish UI text', () => {
    expect(translateApiError('Invalid email or password')).toBe(
      'Nieprawidłowy email lub hasło'
    );
    expect(translateApiError('Forbidden')).toBe('Brak uprawnień');
    expect(translateApiError('Failed to load apartments')).toBe(
      'Nie udało się pobrać mieszkań'
    );
    expect(
      translateApiError('The policy can have at most 50000 characters')
    ).toBe('Polityka może mieć najwyżej 50000 znaków');
  });

  it('translates the apartment and HOA messages', () => {
    const cases: ReadonlyArray<readonly [string, string]> = [
      ['Missing required fields', 'Brak wymaganych pól'],
      ['Invalid request data', 'Nieprawidłowe dane żądania'],
      [
        'Failed to change the apartment status',
        'Nie udało się zmienić statusu mieszkania',
      ],
    ];
    for (const [english, polish] of cases) {
      expect(translateApiError(english)).toBe(polish);
    }
  });

  it('translates the import transport messages', () => {
    const cases: ReadonlyArray<readonly [string, string]> = [
      ['Failed to import', 'Import nie powiódł się'],
      ['Failed to validate the data', 'Walidacja danych nie powiodła się'],
      ['Settlement import failed', 'Import rozliczeń nie powiódł się'],
      ['Settlement preview failed', 'Podgląd rozliczeń nie powiódł się'],
      ['No files were uploaded', 'Nie przesłano plików'],
      ['Uploaded files are too large', 'Przesłane pliki są zbyt duże'],
      [
        'The uploaded files could not be read',
        'Nie można odczytać przesłanych plików',
      ],
    ];
    for (const [english, polish] of cases) {
      expect(translateApiError(english)).toBe(polish);
    }
  });

  it('interpolates numbers in pattern messages', () => {
    expect(
      translateApiError('Password must be at least 8 characters long')
    ).toBe('Hasło musi mieć co najmniej 8 znaków');
    expect(translateApiError('Wait 5 min before resending')).toBe(
      'Poczekaj 5 min przed ponownym wysłaniem'
    );
    expect(translateApiError('Wait 4 min before resending the link')).toBe(
      'Poczekaj 4 min przed ponownym wysłaniem linku'
    );
    expect(translateApiError('A voting can have at most 10 questions')).toBe(
      'Głosowanie może mieć maksymalnie 10 pytań'
    );
  });

  it('translates the voting input messages', () => {
    const cases: ReadonlyArray<readonly [string, string]> = [
      ['Choose an HOA', 'Wybierz wspólnotę'],
      ['Enter the voting title', 'Podaj tytuł głosowania'],
      ['Invalid voting deadline', 'Nieprawidłowy termin głosowania'],
      ['Add at least one question', 'Dodaj co najmniej jedno pytanie'],
      ['Question text cannot be empty', 'Treść pytania nie może być pusta'],
      ['Answer all questions', 'Odpowiedz na wszystkie pytania'],
      [
        'Answer all questions for at least one apartment',
        'Odpowiedz na wszystkie pytania dla co najmniej jednego lokalu',
      ],
      [
        'You cannot vote for the selected apartment. Refresh the page and try again',
        'Za wybrany lokal nie można oddać głosu. Odśwież stronę i spróbuj ponownie',
      ],
      [
        'Title can have at most 200 characters',
        'Tytuł może mieć maksymalnie 200 znaków',
      ],
      [
        'Description can have at most 5000 characters',
        'Opis może mieć maksymalnie 5000 znaków',
      ],
      [
        'A question can have at most 1000 characters',
        'Pytanie może mieć maksymalnie 1000 znaków',
      ],
    ];
    for (const [message, polish] of cases) {
      expect(translateApiError(message)).toBe(polish);
    }
  });

  it('translates the user, settings and privacy messages', () => {
    const cases: ReadonlyArray<readonly [string, string]> = [
      ['Invalid status', 'Nieprawidłowy status'],
      ['Invalid account status', 'Nieprawidłowy status konta'],
      ['Invalid apartment list', 'Nieprawidłowa lista mieszkań'],
      ['Invalid settings', 'Nieprawidłowe ustawienia'],
      ['Missing required fields', 'Brak wymaganych pól'],
      [
        'Some apartments were not found',
        'Niektóre mieszkania nie zostały znalezione',
      ],
      [
        'Some apartments are already assigned to another user',
        'Niektóre mieszkania są już przypisane do innego użytkownika',
      ],
      ['Select at least one apartment', 'Wybierz co najmniej jedno mieszkanie'],
      ['Failed to create user', 'Nie udało się utworzyć użytkownika'],
      ['Failed to update user', 'Nie udało się zaktualizować użytkownika'],
      ['Failed to load users', 'Nie udało się pobrać użytkowników'],
      ['Failed to create accounts', 'Nie udało się utworzyć kont'],
      ['Failed to assign apartments', 'Nie udało się przypisać mieszkań'],
      ['Failed to save settings', 'Nie udało się zapisać ustawień'],
    ];
    for (const [message, polish] of cases) {
      expect(translateApiError(message)).toBe(polish);
    }
  });

  it('passes unknown messages through unchanged', () => {
    expect(translateApiError('Komunikat')).toBe('Komunikat');
    expect(translateApiError('Something else entirely')).toBe(
      'Something else entirely'
    );
  });
});

describe('ERROR_CODE_MESSAGES', () => {
  it('has Polish text for every server error code', () => {
    expect(Object.keys(ERROR_CODE_MESSAGES).sort()).toEqual(
      [...SERVER_CODES].sort()
    );
    for (const code of SERVER_CODES) {
      expect(ERROR_CODE_MESSAGES[code].length).toBeGreaterThan(0);
      expect(translateApiError('Unmapped server text', code)).toBe(
        ERROR_CODE_MESSAGES[code]
      );
    }
  });
});
