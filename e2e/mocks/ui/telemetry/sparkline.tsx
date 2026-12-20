import type { SeriesView } from '../../otlp/view';
import { LINE_CLASS, placePoints, toPath } from './chart-scale';

const WIDTH = 300;
const HEIGHT = 24;
// Keeps the line inside the box at its highest and lowest points
const MARGIN = 2;

interface Props {
  points: SeriesView['points'];
}

/** The shape of a series over time; its numbers are in the row and its chart. */
export function Sparkline({ points }: Props) {
  const max = Math.max(...points.map(({ value }) => value)) || 1;
  const line = toPath(
    placePoints(points, max, {
      width: WIDTH,
      height: HEIGHT - 2 * MARGIN,
      top: MARGIN,
    })
  );
  return (
    <svg
      className="h-6 w-full"
      viewBox={`0 0 ${WIDTH} ${HEIGHT}`}
      preserveAspectRatio="none"
      aria-hidden="true"
    >
      <path className={LINE_CLASS} d={line} />
    </svg>
  );
}
