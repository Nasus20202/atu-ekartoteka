import type { LogView } from '../../otlp/view';
import { Attributes } from '../components/attributes';
import { Row } from '../components/row';
import { formatDateTime, formatTime } from '../lib/format';
import { summarizeLog } from './log-summary';
import { TraceLink } from './trace-link';

const SEVERITY_CLASSES: Record<string, string> = {
  WARN: 'text-warning font-semibold',
  ERROR: 'text-failed font-semibold',
  FATAL: 'text-failed font-semibold',
};

interface Props {
  log: LogView;
}

export function LogRow({ log }: Props) {
  const { headline, error, extra } = summarizeLog(log);
  return (
    <Row
      columns="grid-cols-[4rem_3rem_minmax(0,1fr)] items-baseline"
      summary={
        <>
          <time
            className="text-muted-foreground tabular-nums"
            title={formatDateTime(log.timeMs)}
          >
            {formatTime(log.timeMs)}
          </time>
          <span
            className={`text-xs ${SEVERITY_CLASSES[log.severity] ?? 'text-muted-foreground'}`}
          >
            {log.severity}
          </span>
          <span className="wrap-anywhere">
            {headline}
            {error && <span className="text-failed"> {error}</span>}
            {extra.map(([key, value]) => (
              <span key={key} className="text-muted-foreground">
                {' '}
                {key}={value}
              </span>
            ))}
          </span>
        </>
      }
    >
      {log.traceId && (
        <p>
          Trace: <TraceLink traceId={log.traceId} />
        </p>
      )}
      <Attributes
        values={{
          message: log.body,
          ...log.attributes,
          service: log.serviceName,
        }}
      />
    </Row>
  );
}
