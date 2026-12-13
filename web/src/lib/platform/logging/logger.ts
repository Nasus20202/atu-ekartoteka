import { REDACTED_VALUE } from '@/lib/platform/logging/redact';
import { serializeError } from '@/lib/platform/logging/serialize-error';

const TEST_MODE = 'test';

// Fields that must never reach a log line. This is a backstop for a mistake
// that slips past review.
const CENSORED_FIELDS: ReadonlySet<string> = new Set([
  'email',
  'to',
  'name',
  'password',
  'token',
]);
// Errors are reduced to their name, code and redacted message
const ERROR_FIELDS: ReadonlySet<string> = new Set(['error', 'err']);

type Fields = Record<string, unknown>;
type Level = 'debug' | 'info' | 'warn' | 'error';

/** Logs the fields of a record, then a message, as `logger.error({ error }, 'Failed')`. */
export interface Logger {
  debug(fields: Fields, message: string): void;
  info(fields: Fields, message: string): void;
  warn(fields: Fields, message: string): void;
  error(fields: Fields, message: string): void;
}

function isRecord(value: unknown): value is Fields {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

/** Censors the sensitive fields, at the top level and one level down. */
function censor(fields: Fields, nested = false): Fields {
  return Object.fromEntries(
    Object.entries(fields).map(([key, value]) => {
      if (CENSORED_FIELDS.has(key)) return [key, REDACTED_VALUE];
      if (ERROR_FIELDS.has(key)) return [key, serializeError(value)];
      if (!nested && isRecord(value)) return [key, censor(value, true)];
      return [key, value];
    })
  );
}

const DEBUG_ENABLED = import.meta.env.DEV;
const ENABLED = import.meta.env.MODE !== TEST_MODE;

function write(level: Level, fields: Fields, message: string) {
  if (!ENABLED || (level === 'debug' && !DEBUG_ENABLED)) return;
  console[level](message, censor(fields));
}

/** Browser logger: writes the censored fields to the console. */
export const logger: Logger = {
  debug: (fields, message) => write('debug', fields, message),
  info: (fields, message) => write('info', fields, message),
  warn: (fields, message) => write('warn', fields, message),
  error: (fields, message) => write('error', fields, message),
};
