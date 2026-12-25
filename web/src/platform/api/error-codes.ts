// The stable error codes the server sends with every error body, and their
// Polish fallback texts.

import type { components } from '@/platform/api/schema';

/** The stable error codes the server sends with every error body. */
export type ErrorCode = components['schemas']['Error']['code'];

/**
 * Polish fallback per code, used when the exact message has no translation,
 * so the UI never shows raw English for a coded error.
 */
export const ERROR_CODE_MESSAGES: Record<ErrorCode, string> = {
  invalid: 'Nieprawidłowe dane. Sprawdź wprowadzone informacje.',
  'not-found': 'Nie znaleziono podanych informacji.',
  failed: 'Wystąpił błąd. Spróbuj ponownie za chwilę.',
  unauthenticated: 'Musisz się zalogować, aby kontynuować.',
  forbidden: 'Brak uprawnień do wykonania tej akcji.',
  'password-change-required': 'Aby kontynuować, zmień hasło.',
  'invalid-credentials': 'Nieprawidłowy email lub hasło',
  validation: 'Nieprawidłowe dane. Sprawdź wprowadzone informacje.',
  'totp-required': 'Wprowadź kod z aplikacji uwierzytelniającej',
};
