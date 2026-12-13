import pino from 'pino';

import { REDACTED_VALUE } from '@/lib/platform/logging/redact';
import { serializeError } from '@/lib/platform/logging/serialize-error';

const TEST_MODE = 'test';

// Fields that must never reach a log line. This is a backstop for a mistake
// that slips past review.
const CENSORED_FIELDS = ['email', 'to', 'name', 'password', 'token'];
const REDACT_PATHS = CENSORED_FIELDS.flatMap((field) => [field, `*.${field}`]);

/** Browser logger: writes objects to the console. */
export const logger = pino({
  level: import.meta.env.DEV ? 'debug' : 'info',
  enabled: import.meta.env.MODE !== TEST_MODE,
  browser: {
    asObject: true,
  },
  serializers: {
    error: serializeError,
    err: serializeError,
  },
  redact: { paths: REDACT_PATHS, censor: REDACTED_VALUE },
});
