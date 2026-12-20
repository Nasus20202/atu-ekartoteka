import { Link } from '@tanstack/react-router';

import type { TraceView } from '../../otlp/view';
import { formatDateTime, formatDuration, plural } from '../lib/format';
import { SERIES_COLORS, SPAN_COLUMNS } from './span-columns';
import { SpanRow } from './span-row';

const AXIS_STEPS = [0, 0.25, 0.5, 0.75, 1];

interface Props {
  trace: TraceView;
}

export function TraceDetail({ trace }: Props) {
  const services = [...trace.serviceNames].sort();
  return (
    <>
      <h2 className="text-lg font-semibold wrap-anywhere">{trace.name}</h2>
      <p className="text-muted-foreground">
        {formatDateTime(trace.startMs)} · {formatDuration(trace.durationMs)} ·{' '}
        {plural(trace.spans.length, 'span')} ·{' '}
        <Link
          to="/telemetry/logs/{-$id}"
          params={{ id: trace.traceId }}
          className="inline-link"
        >
          Logs of this trace
        </Link>
      </p>
      <p className="text-muted-foreground font-mono text-xs wrap-anywhere">
        {trace.traceId}
      </p>
      {services.length > 1 && (
        <ul className="flex flex-wrap gap-x-5 gap-y-1" aria-label="Services">
          {services.map((service, index) => (
            <li key={service} className="flex items-center gap-1.5">
              <span className={`size-3 rounded-sm ${SERIES_COLORS[index]}`} />
              {service}
            </li>
          ))}
        </ul>
      )}
      <div className="border-b">
        <div
          className={`text-muted-foreground grid gap-3 px-3 py-1.5 text-xs tabular-nums ${SPAN_COLUMNS}`}
          aria-hidden="true"
        >
          <span />
          <span className="flex justify-between max-md:*:not-first:not-last:hidden">
            {AXIS_STEPS.map((step) => (
              <span key={step}>{formatDuration(trace.durationMs * step)}</span>
            ))}
          </span>
          <span />
        </div>
        {trace.spans.map((span) => (
          <SpanRow
            key={span.spanId}
            span={span}
            trace={trace}
            color={SERIES_COLORS[services.indexOf(span.serviceName)]}
          />
        ))}
      </div>
    </>
  );
}
