import type { SeriesView } from '../../otlp/view';
import { Attributes } from '../components/attributes';
import { Row } from '../components/row';
import { formatValue, plural } from '../lib/format';
import { LineChart } from './line-chart';
import { Sparkline } from './sparkline';

interface Props {
  series: SeriesView;
  label: string;
  unit: string;
}

export function SeriesRow({ series, label, unit }: Props) {
  const { attributes, points, histogram } = series;
  const values = points.map(({ value }) => value);
  const limits = histogram
    ? { min: histogram.min, max: histogram.max }
    : { min: Math.min(...values), max: Math.max(...values) };
  return (
    <Row
      columns="grid-cols-[minmax(0,1fr)_minmax(0,1fr)_5rem]"
      summary={
        <>
          <span className="wrap-anywhere">{label}</span>
          <Sparkline points={points} />
          <span className="text-right tabular-nums">
            {formatValue(values[values.length - 1], unit)}
          </span>
        </>
      }
    >
      <LineChart points={points} unit={unit} label={label} />
      <Attributes
        values={{
          ...attributes,
          ...(limits.min !== undefined && {
            lowest: formatValue(limits.min, unit),
          }),
          ...(limits.max !== undefined && {
            highest: formatValue(limits.max, unit),
          }),
          ...(histogram && {
            samples: plural(histogram.count, 'sample'),
          }),
          service: series.serviceName,
        }}
      />
    </Row>
  );
}
