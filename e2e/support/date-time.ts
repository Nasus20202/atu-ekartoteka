// Copy of splitDateTime from src/lib/shared/utils/date-time.ts: a local date
// and time as "YYYY-MM-DDTHH:mm", the value of the date picker

const PATTERN = /^(\d{4}-\d{2}-\d{2})T(\d{2}):(\d{2})$/;

export interface DateTimeParts {
  /** "YYYY-MM-DD" */
  day: string;
  hours: number;
  minutes: number;
  /** "HH:mm" */
  time: string;
}

export function splitDateTime(value: string): DateTimeParts | null {
  const match = PATTERN.exec(value);
  if (!match) return null;

  const [, day, hours, minutes] = match;
  return {
    day,
    hours: Number(hours),
    minutes: Number(minutes),
    time: `${hours}:${minutes}`,
  };
}
