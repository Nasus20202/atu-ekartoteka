import { Link } from '@tanstack/react-router';
import { useState } from 'react';

import type { LogView } from '../../otlp/view';
import { Choice } from '../components/choice';
import { matchesText } from '../lib/format';
import { LogRow } from './log-row';
import type { SignalViewProps } from './telemetry-page';
import { TraceLink } from './trace-link';

const LEVELS = [
  { value: 'all', label: 'All' },
  { value: 'info', label: 'Info and up' },
  { value: 'warn', label: 'Warnings and errors' },
  { value: 'error', label: 'Errors' },
] as const;
type Level = (typeof LEVELS)[number]['value'];

const HIDDEN_BELOW: Record<Level, string[]> = {
  all: [],
  info: ['TRACE', 'DEBUG'],
  warn: ['TRACE', 'DEBUG', 'INFO'],
  error: ['TRACE', 'DEBUG', 'INFO', 'WARN'],
};

export function LogsView({ data, id, filter }: SignalViewProps<LogView>) {
  const [level, setLevel] = useState<Level>('all');
  if (!data) return null;
  const visible = data.filter(
    (log) =>
      (!id || log.traceId === id) &&
      !HIDDEN_BELOW[level].includes(log.severity) &&
      matchesText(log, filter)
  );
  return (
    <div className="grid gap-4 p-4 md:p-6">
      <div className="flex flex-wrap items-center gap-x-6 gap-y-2">
        <Choice
          label="Level"
          options={LEVELS}
          value={level}
          onChange={setLevel}
        />
        {id && (
          <p>
            Only trace <TraceLink traceId={id} />.{' '}
            <Link
              to="/telemetry/logs/{-$id}"
              params={{ id: undefined }}
              className="inline-link"
            >
              Show all logs
            </Link>
          </p>
        )}
      </div>
      {visible.length === 0 ? (
        <p className="text-muted-foreground">
          {data.length ? 'No logs match the filter.' : 'No logs received yet.'}
        </p>
      ) : (
        <ul
          className="overflow-hidden rounded-xl border shadow-sm *:first:*:border-t-0"
          aria-label="Logs"
        >
          {visible.map((log) => (
            <li key={log.id}>
              <LogRow log={log} />
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
