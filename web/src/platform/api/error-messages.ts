import {
  ERROR_CODE_MESSAGES,
  type ErrorCode,
} from '@/platform/api/error-codes';
import { EXACT_MESSAGES } from '@/platform/api/exact-messages';

// The API returns English error messages; the UI shows the Polish texts the
// app has always shown. Unknown messages pass through unchanged.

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
