import type { MetricView } from '../../otlp/view';
import { SplitView } from '../components/split-view';
import { matchesText } from '../lib/format';
import { seriesLabel } from './series-label';
import { SeriesRow } from './series-row';
import type { SignalViewProps } from './telemetry-page';

/** Keeps the whole metric when its name matches, else only its matching series. */
function filterMetric(metric: MetricView, filter: string): MetricView {
  if (matchesText(metric.name, filter)) return metric;
  const series = metric.series.filter((item) =>
    matchesText(item.attributes, filter)
  );
  return { ...metric, series };
}

export function MetricsView({ data, id, filter }: SignalViewProps<MetricView>) {
  const visible = data
    ?.map((metric) => filterMetric(metric, filter))
    .filter(({ series }) => series.length > 0);
  const selected = visible?.find(({ name }) => name === id);
  // Compared with every series, so a filter does not rename the ones left
  const all = data?.find(({ name }) => name === id)?.series ?? [];
  const isAverage = selected?.series.some(({ histogram }) => histogram);
  return (
    <SplitView
      to="/telemetry/metrics/{-$id}"
      label="Metrics"
      detailLabel="Metric"
      items={visible}
      selected={selected}
      keyOf={({ name }) => name}
      emptyText={
        data?.length
          ? 'No metrics match the filter.'
          : 'No metrics received yet.'
      }
      placeholder="Select a metric to see its history."
      renderItem={({ name, series }) => (
        <>
          <span className="font-medium">{name}</span>
          <span className="text-muted-foreground">{series.length} series</span>
        </>
      )}
    >
      {selected && (
        <>
          <h2 className="text-lg font-semibold wrap-anywhere">
            {selected.name}
          </h2>
          <p className="text-muted-foreground">
            Each row is one series with its latest value
            {isAverage && ' (the average of its samples)'}. Every line has its
            own scale, starting at zero. Open a row for the full chart.
          </p>
          <div className="border-b">
            {selected.series.map((series) => (
              <SeriesRow
                key={series.key}
                series={series}
                label={seriesLabel(series, all)}
                unit={selected.unit}
              />
            ))}
          </div>
        </>
      )}
    </SplitView>
  );
}
