import type { TraceView } from '../../otlp/view';
import { SplitView } from '../components/split-view';
import { formatDuration, formatTime, matchesText, plural } from '../lib/format';
import type { SignalViewProps } from './telemetry-page';
import { TraceDetail } from './trace-detail';

export function TracesView({ data, id, filter }: SignalViewProps<TraceView>) {
  const selected = data?.find(({ traceId }) => traceId === id);
  return (
    <SplitView
      to="/telemetry/traces/{-$id}"
      label="Traces"
      detailLabel="Trace"
      items={data?.filter((trace) => matchesText(trace, filter))}
      selected={selected}
      keyOf={({ traceId }) => traceId}
      emptyText={
        data?.length ? 'No traces match the filter.' : 'No traces received yet.'
      }
      placeholder="Select a trace to see its spans."
      renderItem={(trace) => (
        <>
          <span className="truncate font-medium" title={trace.name}>
            {trace.name}
          </span>
          <span className="text-muted-foreground flex justify-between gap-2 tabular-nums">
            <span>
              {formatTime(trace.startMs)} · {plural(trace.spans.length, 'span')}
            </span>
            <span>{formatDuration(trace.durationMs)}</span>
          </span>
          {trace.errorCount > 0 && (
            <span className="text-failed">✕ {trace.errorCount} failed</span>
          )}
        </>
      )}
    >
      {selected && <TraceDetail key={selected.traceId} trace={selected} />}
    </SplitView>
  );
}
