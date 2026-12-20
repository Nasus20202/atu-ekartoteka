import { type ReactNode, useState } from 'react';

interface Props {
  /** The columns of the row */
  columns: string;
  summary: ReactNode;
  children: ReactNode;
}

/** A line that opens to its details, which are rendered only while it is open. */
export function Row({ columns, summary, children }: Props) {
  const [open, setOpen] = useState(false);
  return (
    <details
      className="border-t"
      onToggle={(event) => setOpen(event.currentTarget.open)}
    >
      <summary
        className={`hover:bg-muted in-open:bg-muted grid cursor-pointer items-center gap-3 px-3 py-1.5 ${columns}`}
      >
        {summary}
      </summary>
      {open && <div className="bg-muted/40 grid gap-3 p-3">{children}</div>}
    </details>
  );
}
