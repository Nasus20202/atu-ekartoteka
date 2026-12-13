import {
  ERROR_CODE_MESSAGES,
  type ErrorCode,
} from '@/platform/api/error-codes';

// The API returns English error messages; the UI shows the Polish texts the
// app has always shown. Unknown messages pass through unchanged.

const EXACT_MESSAGES: Readonly<Record<string, string>> = {
  'Add at least one question': 'Dodaj co najmniej jedno pytanie',
  'A Google account cannot change its password. Use Google sign-in.':
    'Konto Google nie może zmienić hasła. Użyj logowania przez Google.',
  'A Google account cannot reset its password. Use Google sign-in.':
    'Konto Google nie może resetować hasła. Użyj logowania przez Google.',
  'An administrator already exists in the system':
    'Administrator już istnieje w systemie',
  'Answer all questions': 'Odpowiedz na wszystkie pytania',
  'Answer all questions for at least one apartment':
    'Odpowiedz na wszystkie pytania dla co najmniej jednego lokalu',
  'A user with this email address already exists':
    'Użytkownik z tym adresem email już istnieje',
  'Choose an HOA': 'Wybierz wspólnotę',
  'Current password is incorrect': 'Obecne hasło jest nieprawidłowe',
  'Current password is required to change the password':
    'Obecne hasło jest wymagane aby zmienić hasło',
  'Email and password are required': 'Email i hasło są wymagane',
  'Email is already verified': 'Email jest już zweryfikowany',
  'Email is required': 'Email jest wymagany',
  'Enter the voting title': 'Podaj tytuł głosowania',
  'Failed to check the setup state':
    'Nie udało się sprawdzić stanu konfiguracji',
  'Failed to create the account': 'Nie udało się utworzyć konta',
  'Failed to process the request': 'Nie udało się przetworzyć żądania',
  'Failed to refresh the session': 'Nie udało się odświeżyć sesji',
  'Failed to reset the password': 'Nie udało się zresetować hasła',
  'Failed to send the email': 'Nie udało się wysłać emaila',
  'Failed to sign in': 'Nie udało się zalogować',
  'Failed to update the profile': 'Nie udało się zaktualizować profilu',
  'Failed to verify the email': 'Nie udało się zweryfikować emaila',
  Forbidden: 'Brak uprawnień',
  'Incorrect password': 'Nieprawidłowe hasło',
  'Invalid email format': 'Nieprawidłowy format email',
  'Invalid email or password': 'Nieprawidłowy email lub hasło',
  'Invalid name': 'Nieprawidłowe imię',
  'Invalid or expired token': 'Nieprawidłowy lub wygasły token',
  'Invalid role': 'Nieprawidłowa rola',
  'Invalid sorting': 'Nieprawidłowe sortowanie',
  'Invalid Turnstile confirmation': 'Nieprawidłowe potwierdzenie turnstile',
  'Invalid verification token': 'Nieprawidłowy token weryfikacyjny',
  'Invalid voting deadline': 'Nieprawidłowy termin głosowania',
  'Not found': 'Nie znaleziono',
  'Password change required': 'Wymagana zmiana hasła',
  'Question text cannot be empty': 'Treść pytania nie może być pusta',
  'Request is too large': 'Żądanie jest zbyt duże',
  'The verification token has expired. Request a new link.':
    'Token weryfikacyjny wygasł. Poproś o nowy link.',
  'This token has already been used': 'Ten token został już użyty',
  'Token and password are required': 'Token i hasło są wymagane',
  'Token expired': 'Token wygasł',
  'Token has already been used': 'Token został już użyty',
  'Verification email has been sent again':
    'Email weryfikacyjny został wysłany ponownie',
  'Verification token is required': 'Token weryfikacyjny jest wymagany',
  'User not found': 'Nie znaleziono użytkownika',
  'You cannot vote for the selected apartment. Refresh the page and try again':
    'Za wybrany lokal nie można oddać głosu. Odśwież stronę i spróbuj ponownie',
  'A ballot has already been cast for this apartment':
    'Za ten lokal oddano już głos',
  'Choose an active apartment of this HOA':
    'Wybierz aktywny lokal tej wspólnoty',
  'Choose notification recipients': 'Wybierz odbiorców powiadomienia',
  'Could not send the link. Try again later':
    'Nie udało się wysłać linku. Spróbuj ponownie później',
  'Failed to change the apartment status':
    'Nie udało się zmienić statusu mieszkania',
  'Failed to load the data': 'Nie udało się wczytać danych',
  'Invalid request data': 'Nieprawidłowe dane żądania',
  'Missing required fields': 'Brak wymaganych pól',
  'Failed to save the association name':
    'Nie udało się zapisać nazwy wspólnoty',
  'Failed to load association headers and footers':
    'Nie udało się pobrać nagłówków i stopek wspólnot',
  'Failed to load apartments': 'Nie udało się pobrać mieszkań',
  'Failed to load the apartment': 'Nie udało się pobrać mieszkania',
  'Failed to load unassigned apartments':
    'Nie udało się pobrać nieprzypisanych mieszkań',
  'Failed to load statistics': 'Nie udało się pobrać statystyk',
  'Fill in or remove the fields marked with double square brackets [[…]]':
    'Uzupełnij lub usuń pola oznaczone podwójnymi nawiasami kwadratowymi [[…]]',
  'The policy can have at most 50000 characters':
    'Polityka może mieć najwyżej 50000 znaków',
  'HOA not found': 'Nie znaleziono wspólnoty',
  'Invalid data': 'Nieprawidłowe dane',
  'Meeting ballot not found in a draft':
    'Nie znaleziono głosu z zebrania w wersji roboczej',
  'Meeting ballots can be changed only in a draft':
    'Głosy z zebrania można zmieniać tylko w wersji roboczej',
  'Only a draft can be edited or deleted':
    'Tylko wersję roboczą można edytować lub usunąć',
  'The link is invalid, expired or already used. Request a new one':
    'Link jest nieprawidłowy, wygasł lub został już użyty. Poproś o nowy',
  'The voting deadline has already passed': 'Termin głosowania już minął',
  'The voting has ended': 'Głosowanie zostało zakończone',
  'The voting status cannot be changed this way':
    'Nie można zmienić statusu głosowania w ten sposób',
  'The voting was changed in the meantime':
    'Głosowanie zostało w międzyczasie zmienione',
  'The voting was changed in the meantime. Try again':
    'Głosowanie zostało w międzyczasie zmienione. Spróbuj ponownie',
  'This voting has meeting ballots. Remove them to change the HOA, questions or abstain blocking':
    'W tym głosowaniu są głosy z zebrania. Usuń je, aby zmienić wspólnotę, pytania lub blokadę wstrzymania się',
  'Tick the declaration of the right to vote to cast your vote':
    'Aby oddać głos, zaznacz oświadczenie o uprawnieniu do głosowania',
  'Voting not found': 'Nie znaleziono głosowania',
  'You can notify only about an active voting':
    'Powiadomić można tylko o aktywnym głosowaniu',
  'You have already voted for all your apartments':
    'Oddano już głosy za wszystkie Twoje lokale',
  'Your account has no access to votings':
    'Twoje konto nie ma dostępu do głosowań',
  'You must be signed in': 'Musisz być zalogowany',
  'Invalid status': 'Nieprawidłowy status',
  'Invalid account status': 'Nieprawidłowy status konta',
  'Invalid apartment list': 'Nieprawidłowa lista mieszkań',
  'Invalid request body': 'Nieprawidłowe dane',
  'Invalid settings': 'Nieprawidłowe ustawienia',
  'Some apartments were not found':
    'Niektóre mieszkania nie zostały znalezione',
  'Some apartments are already assigned to another user':
    'Niektóre mieszkania są już przypisane do innego użytkownika',
  'Select at least one apartment': 'Wybierz co najmniej jedno mieszkanie',
  'Failed to create user': 'Nie udało się utworzyć użytkownika',
  'Failed to update user': 'Nie udało się zaktualizować użytkownika',
  'Failed to load users': 'Nie udało się pobrać użytkowników',
  'Failed to create accounts': 'Nie udało się utworzyć kont',
  'Failed to assign apartments': 'Nie udało się przypisać mieszkań',
  'Failed to save settings': 'Nie udało się zapisać ustawień',
  'Failed to load settings': 'Nie udało się wczytać ustawień',
  'Failed to import': 'Import nie powiódł się',
  'Failed to validate the data': 'Walidacja danych nie powiodła się',
  'Database validation failed': 'Walidacja danych nie powiodła się',
  'Settlement import failed': 'Import rozliczeń nie powiódł się',
  'Settlement preview failed': 'Podgląd rozliczeń nie powiódł się',
  'No files were sent': 'Nie przesłano plików',
  'No files were uploaded': 'Nie przesłano plików',
  'Uploaded files are too large': 'Przesłane pliki są zbyt duże',
  'The uploaded files are too large': 'Przesłane pliki są zbyt duże',
  'The uploaded files could not be read':
    'Nie można odczytać przesłanych plików',
  'Could not read the uploaded files': 'Nie można odczytać przesłanych plików',
  'Failed to import the data': 'Nie udało się zaimportować danych',
  'Failed to validate the database': 'Nie udało się zwalidować bazy danych',
  'Failed to read the uploaded files': 'Nie można odczytać przesłanych plików',
};

const PATTERN_MESSAGES: ReadonlyArray<readonly [RegExp, string]> = [
  [
    /^Password must be at least (\d+) characters long$/,
    'Hasło musi mieć co najmniej $1 znaków',
  ],
  [
    /^Wait (\d+) min before resending$/,
    'Poczekaj $1 min przed ponownym wysłaniem',
  ],
  [
    /^Wait (\d+) min before resending the link$/,
    'Poczekaj $1 min przed ponownym wysłaniem linku',
  ],
  [
    /^A voting can have at most (\d+) questions$/,
    'Głosowanie może mieć maksymalnie $1 pytań',
  ],
  [
    /^A question can have at most (\d+) characters$/,
    'Pytanie może mieć maksymalnie $1 znaków',
  ],
  [
    /^Title can have at most (\d+) characters$/,
    'Tytuł może mieć maksymalnie $1 znaków',
  ],
  [
    /^Description can have at most (\d+) characters$/,
    'Opis może mieć maksymalnie $1 znaków',
  ],
];

/** Translates an API error by exact/pattern text, then by its code. */

export function translateApiError(message: string, code?: string): string {
  const exact = EXACT_MESSAGES[message];
  if (exact) return exact;
  for (const [pattern, replacement] of PATTERN_MESSAGES) {
    if (pattern.test(message)) return message.replace(pattern, replacement);
  }
  if (code && code in ERROR_CODE_MESSAGES) {
    return ERROR_CODE_MESSAGES[code as ErrorCode];
  }
  return message;
}
