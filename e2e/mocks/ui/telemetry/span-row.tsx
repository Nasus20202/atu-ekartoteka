import type { TraceView } from '../../otlp/view';
import { Attributes } from '../components/attributes';
import { Row } from '../components/row';
import { formatDuration } from '../lib/format';
import { SPAN_COLUMNS } from './span-columns';
import { TraceLink } from './trace-link';

const MIN_BAR_PERCENT = 0.5;
const INDENT_REM = 0.9;
const MAX_INDENT_DEPTH = 8;
const KINDS = ['', 'internal', 'server', 'client', 'producer', 'consumer'];

interface Props {
  span: TraceView['spans'][number];
  trace: TraceView;
  /** Background class of the span's service */
  color: string | undefined;
}

export function SpanRow({ span, trace, color }: Props) {
  const total = trace.durationMs || 1;
  const offsetMs = span.startMs - trace.startMs;
  const durationMs = span.endMs - span.startMs;
  const left = Math.min((offsetMs / total) * 100, 100 - MIN_BAR_PERCENT);
  const width = Math.max((durationMs / total) * 100, MIN_BAR_PERCENT);
  const indent = Math.min(span.depth, MAX_INDENT_DEPTH) * INDENT_REM;
  return (
    <Row
      columns={SPAN_COLUMNS}
      summary={
        <>
          <span
            className="truncate"
            style={{ paddingLeft: `${indent}rem` }}
            title={span.name}
          >
            {span.isError && <span className="text-failed">✕ </span>}
            {span.name}
          </span>
          <span className="bg-muted relative h-3 rounded-sm">
            <span
              className={`absolute inset-y-0 rounded-sm ${color}`}
              style={{ left: `${left}%`, width: `${width}%` }}
            />
          </span>
          <span className="text-right tabular-nums">
            {formatDuration(durationMs)}
          </span>
        </>
      }
    >
      {span.statusMessage && (
        <p className="text-failed">{span.statusMessage}</p>
      )}
      <Attributes
        values={{
          ...span.attributes,
          service: span.serviceName,
          kind: KINDS[span.kind] ?? '',
          scope: span.scope,
          'starts at': `+${formatDuration(offsetMs)}`,
          'span id': span.spanId,
        }}
      />
      {span.events.map((event, index) => (
        <section key={index} className="grid gap-1">
          <h3 className="font-medium">
            {event.name} at +{formatDuration(event.timeMs - trace.startMs)}
          </h3>
          <Attributes values={event.attributes} />
        </section>
      ))}
      {span.links.map((link) => (
        <p key={link.spanId}>
          Linked trace: <TraceLink traceId={link.traceId} />
        </p>
      ))}
    </Row>
  );
}
