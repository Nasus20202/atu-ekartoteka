import { Link } from '@tanstack/react-router';

interface Props {
  traceId: string;
}

export function TraceLink({ traceId }: Props) {
  return (
    <Link
      to="/telemetry/traces/{-$id}"
      params={{ id: traceId }}
      className="inline-link"
    >
      {traceId}
    </Link>
  );
}
