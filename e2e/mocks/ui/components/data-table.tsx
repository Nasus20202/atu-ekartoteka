import type { ReactNode } from 'react';

interface Props {
  title: string;
  /** Short values stay on one line; a long text column may wrap */
  columns: { label: string; wraps?: boolean }[];
  /** Cells in the order of the columns, newest row first */
  rows: ReactNode[][] | undefined;
  emptyText: string;
}

export function DataTable({ title, columns, rows, emptyText }: Props) {
  return (
    <section className="grid min-w-0 content-start gap-3">
      <h2 className="text-base font-semibold">{title}</h2>
      {rows?.length ? (
        <div className="overflow-x-auto rounded-xl border shadow-sm">
          <table className="w-full min-w-xl text-left">
            <thead className="bg-muted/50 text-muted-foreground">
              <tr>
                {columns.map(({ label }) => (
                  <th
                    key={label}
                    scope="col"
                    className="px-4 py-2.5 font-medium whitespace-nowrap"
                  >
                    {label}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {rows.map((cells, index) => (
                <tr
                  key={rows.length - index}
                  className="hover:bg-muted/50 border-t"
                >
                  {cells.map((cell, column) => (
                    <td
                      key={columns[column].label}
                      className={`px-4 py-2.5 tabular-nums ${columns[column].wraps ? 'wrap-anywhere' : 'whitespace-nowrap'}`}
                    >
                      {cell}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      ) : (
        <p className="text-muted-foreground">{emptyText}</p>
      )}
    </section>
  );
}
