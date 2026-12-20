import type { CapturedLog } from '../../otlp/flatten';
import { formatDuration } from '../lib/format';

// Where the log call is in the source: in the details only
const SOURCE_PREFIX = 'code.';
const ERROR_KEY = 'error';
// Shown in the headline of an access log line, or of no use next to it
const REQUEST_KEYS = ['method', 'route', 'status', 'duration_ms', 'bytes'];

interface LogSummary {
  headline: string;
  error: string;
  /** The attributes worth reading next to the message */
  extra: [string, string][];
}

/** The app logs an error as `{ message, name }`, which arrives as JSON. */
function errorMessage(value: string | undefined): string {
  if (!value) return '';
  try {
    const parsed = JSON.parse(value) as { message?: string } | null;
    return parsed?.message ?? value;
  } catch {
    return value;
  }
}

/** One readable line: an access log becomes `GET /api/votings 200 in 1.2 ms`. */
export function summarizeLog({ body, attributes }: CapturedLog): LogSummary {
  const { method, route, status, duration_ms: duration } = attributes;
  const isRequest = Boolean(method && route && status);
  const took = duration ? ` in ${formatDuration(Number(duration))}` : '';
  return {
    headline: isRequest ? `${method} ${route} ${status}${took}` : body,
    error: errorMessage(attributes[ERROR_KEY]),
    extra: Object.entries(attributes).filter(
      ([key]) =>
        key !== ERROR_KEY &&
        !key.startsWith(SOURCE_PREFIX) &&
        !(isRequest && REQUEST_KEYS.includes(key))
    ),
  };
}
