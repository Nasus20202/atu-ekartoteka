import type { SeriesView } from '../../otlp/view';

const ONLY_SERIES = 'all';

/** Names a series by the attributes that set it apart from the metric's others. */
export function seriesLabel(
  { attributes }: SeriesView,
  all: SeriesView[]
): string {
  const distinct = Object.entries(attributes).filter(([key, value]) =>
    all.some((other) => other.attributes[key] !== value)
  );
  const shown = distinct.length ? distinct : Object.entries(attributes);
  return shown.map(([, value]) => value).join(' · ') || ONLY_SERIES;
}
