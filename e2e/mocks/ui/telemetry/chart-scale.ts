import type { SeriesView } from '../../otlp/view';

type Points = SeriesView['points'];

const NICE_STEPS = [1, 2, 2.5, 5, 10];
const TICK_COUNT = 4;

/** A round step, so the axis reads 0, 5, 10 instead of 0, 4.3, 8.6. */
function niceStep(max: number): number {
  const raw = max / TICK_COUNT;
  const magnitude = 10 ** Math.floor(Math.log10(raw));
  const step = NICE_STEPS.find((nice) => nice * magnitude >= raw) ?? 10;
  return step * magnitude;
}

/** Axis values from zero up to or above the highest point. */
export function valueTicks(points: Points): number[] {
  const max = Math.max(...points.map(({ value }) => value));
  if (max <= 0) return [0, 1];
  const step = niceStep(max);
  const count = Math.ceil(max / step - 1e-9);
  return Array.from({ length: count + 1 }, (_, index) => index * step);
}

interface Area {
  width: number;
  height: number;
  top: number;
}

/** Puts the points in an area, oldest at the left edge and zero at the bottom. */
export function placePoints(points: Points, max: number, area: Area) {
  const start = points[0].timeMs;
  const span = points[points.length - 1].timeMs - start;
  return points.map(({ timeMs, value }) => ({
    x: span ? ((timeMs - start) / span) * area.width : area.width,
    y: area.top + area.height * (1 - Math.max(value, 0) / max),
  }));
}

export const toPath = (placed: { x: number; y: number }[]) =>
  placed
    .map(
      ({ x, y }, index) => `${index ? 'L' : 'M'}${x.toFixed(1)},${y.toFixed(1)}`
    )
    .join('');

export const LINE_CLASS =
  'stroke-series-1 fill-none stroke-2 [stroke-linecap:round] [stroke-linejoin:round] [vector-effect:non-scaling-stroke]';
