import { Link, useParams } from '@tanstack/react-router';
import { useState } from 'react';

import { SEGMENT_CLASS, SEGMENTS_CLASS } from '../components/segment';
import { Toolbar } from '../components/toolbar';
import { useLive } from '../lib/use-live';
import { LogsView } from './logs-view';
import { MetricsView } from './metrics-view';
import { TracesView } from './traces-view';

const SIGNALS = [
  { signal: 'traces', to: '/telemetry/traces/{-$id}', label: 'Traces' },
  { signal: 'logs', to: '/telemetry/logs/{-$id}', label: 'Logs' },
  { signal: 'metrics', to: '/telemetry/metrics/{-$id}', label: 'Metrics' },
] as const;
type Signal = (typeof SIGNALS)[number]['signal'];

export interface SignalViewProps<T> {
  data: T[] | undefined;
  /** From the address: the selected trace or metric, or the trace of the logs */
  id: string;
  filter: string;
}

const VIEWS = { traces: TracesView, logs: LogsView, metrics: MetricsView };

interface Props {
  signal: Signal;
}

export function TelemetryPage({ signal }: Props) {
  const { id = '' } = useParams({ strict: false });
  const [filter, setFilter] = useState('');
  const { data, online, refresh } = useLive<never>(
    signal,
    `/otlp/view/${signal}`
  );
  const View = VIEWS[signal];
  return (
    <>
      <Toolbar
        title="Telemetry"
        online={online}
        filter={{
          label: 'Filter telemetry',
          placeholder: 'Filter by name, attribute or trace ID',
          value: filter,
          onChange: setFilter,
        }}
        clear={{
          url: '/otlp/captured',
          question: 'Delete all captured telemetry?',
          onCleared: refresh,
        }}
      >
        <div className={SEGMENTS_CLASS} role="group" aria-label="Signal">
          {SIGNALS.map(({ to, label }) => (
            <Link
              key={to}
              to={to}
              params={{ id: undefined }}
              className={SEGMENT_CLASS}
            >
              {label}
            </Link>
          ))}
        </div>
      </Toolbar>
      <main className="min-h-0 flex-1 overflow-y-auto">
        <View data={data} id={id} filter={filter} />
      </main>
    </>
  );
}
