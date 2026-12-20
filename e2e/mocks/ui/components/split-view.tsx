import { Link } from '@tanstack/react-router';
import type { ReactNode } from 'react';

interface Props<T> {
  /** The page whose address holds the key of the selected item */
  to:
    '/inbox/{-$id}' | '/telemetry/traces/{-$id}' | '/telemetry/metrics/{-$id}';
  label: string;
  detailLabel: string;
  items: T[] | undefined;
  selected: T | undefined;
  keyOf: (item: T) => string;
  renderItem: (item: T) => ReactNode;
  emptyText: string;
  placeholder: string;
  /** The selected item */
  children: ReactNode;
}

/** A list and the selected item, side by side and scrolling on their own. */
export function SplitView<T>({
  to,
  label,
  detailLabel,
  items,
  selected,
  keyOf,
  renderItem,
  emptyText,
  placeholder,
  children,
}: Props<T>) {
  if (!items) return null;
  if (items.length === 0) {
    return <p className="text-muted-foreground p-4">{emptyText}</p>;
  }
  return (
    <div className="md:grid md:h-full md:grid-cols-[minmax(16rem,24rem)_minmax(0,1fr)]">
      <section
        className="max-h-[40vh] overflow-y-auto overscroll-contain border-b md:max-h-none md:border-r md:border-b-0"
        aria-label={label}
      >
        <ul>
          {items.map((item) => (
            <li key={keyOf(item)} className="border-b">
              <Link
                to={to}
                params={{ id: keyOf(item) }}
                className="hover:bg-muted/50 aria-[current=page]:border-l-primary aria-[current=page]:bg-muted grid gap-0.5 border-l-3 border-l-transparent px-4 py-2.5 -outline-offset-2 wrap-anywhere *:min-w-0"
              >
                {renderItem(item)}
              </Link>
            </li>
          ))}
        </ul>
      </section>
      {/* The key starts every newly selected item at its top */}
      <section
        key={selected && keyOf(selected)}
        className="min-w-0 overscroll-contain p-4 md:overflow-y-auto md:p-6"
        aria-label={detailLabel}
      >
        {selected ? (
          <article className="grid gap-4 *:min-w-0">{children}</article>
        ) : (
          <p className="text-muted-foreground">{placeholder}</p>
        )}
      </section>
    </div>
  );
}
