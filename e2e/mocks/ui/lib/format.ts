const MS_PER_SECOND = 1000;
const BYTE_UNITS = ['B', 'KB', 'MB', 'GB'];
const BYTE_STEP = 1024;
const SECONDS_UNIT = 's';
const BYTES_UNIT = 'By';
// UCUM annotations such as `{connection}` name what is counted
const ANNOTATION_PATTERN = /^\{(.*)\}$/;

const timeFormat = new Intl.DateTimeFormat('en-GB', { timeStyle: 'medium' });
const dateTimeFormat = new Intl.DateTimeFormat('en-GB', {
  dateStyle: 'medium',
  timeStyle: 'medium',
});
const numberFormat = new Intl.NumberFormat('en', {
  maximumSignificantDigits: 4,
});

export const formatTime = (ms: number) => timeFormat.format(ms);
export const formatDateTime = (value: number | string) =>
  dateTimeFormat.format(new Date(value));

export function formatDuration(ms: number): string {
  if (ms >= MS_PER_SECOND) return `${(ms / MS_PER_SECOND).toFixed(2)} s`;
  if (ms >= 1) return `${ms.toFixed(1)} ms`;
  return `${Math.round(ms * MS_PER_SECOND)} µs`;
}

function formatBytes(bytes: number): string {
  let value = bytes;
  let unit = 0;
  while (Math.abs(value) >= BYTE_STEP && unit < BYTE_UNITS.length - 1) {
    value /= BYTE_STEP;
    unit += 1;
  }
  return `${numberFormat.format(value)} ${BYTE_UNITS[unit]}`;
}

/** A metric value in its OpenTelemetry unit. */
export function formatValue(value: number, unit: string): string {
  if (unit === SECONDS_UNIT) return formatDuration(value * MS_PER_SECOND);
  if (unit === BYTES_UNIT) return formatBytes(value);
  if (ANNOTATION_PATTERN.test(unit) || unit === '1' || !unit) {
    return numberFormat.format(value);
  }
  return `${numberFormat.format(value)} ${unit}`;
}

export const plural = (count: number, noun: string) =>
  `${numberFormat.format(count)} ${noun}${count === 1 ? '' : 's'}`;

/** Case-insensitive search through everything an item holds. */
export function matchesText(item: unknown, query: string): boolean {
  const wanted = query.trim().toLowerCase();
  return !wanted || JSON.stringify(item).toLowerCase().includes(wanted);
}
