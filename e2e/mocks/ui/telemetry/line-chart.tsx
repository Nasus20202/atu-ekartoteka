import { type KeyboardEvent, type PointerEvent, useState } from 'react';

import type { SeriesView } from '../../otlp/view';
import { formatTime, formatValue } from '../lib/format';
import { LINE_CLASS, placePoints, toPath, valueTicks } from './chart-scale';
import { useWidth } from './use-width';

const HEIGHT = 180;
const MARGIN = { top: 12, right: 12, bottom: 24, left: 72 };
const PLOT_HEIGHT = HEIGHT - MARGIN.top - MARGIN.bottom;
const PLOT_BOTTOM = MARGIN.top + PLOT_HEIGHT;
const KEY_STEPS: Record<string, number> = { ArrowLeft: -1, ArrowRight: 1 };

interface Props {
  points: SeriesView['points'];
  unit: string;
  label: string;
}

export function LineChart({ points, unit, label }: Props) {
  const { ref, width } = useWidth();
  const [active, setActive] = useState<number>();
  const last = points.length - 1;
  const plotWidth = Math.max(width - MARGIN.left - MARGIN.right, 1);
  const ticks = valueTicks(points);
  const max = ticks[ticks.length - 1];
  const placed = placePoints(points, max, {
    width: plotWidth,
    height: PLOT_HEIGHT,
    top: MARGIN.top,
  });
  const shown = Math.min(active ?? last, last);

  const onPointerMove = (event: PointerEvent<SVGSVGElement>) => {
    const bounds = event.currentTarget.getBoundingClientRect();
    const x = event.clientX - bounds.left - MARGIN.left;
    const distances = placed.map((point) => Math.abs(point.x - x));
    setActive(distances.indexOf(Math.min(...distances)));
  };
  const onKeyDown = (event: KeyboardEvent) => {
    const step = KEY_STEPS[event.key];
    if (!step) return;
    event.preventDefault();
    setActive(Math.min(Math.max(shown + step, 0), last));
  };

  return (
    <figure className="min-w-0" ref={ref}>
      <figcaption>
        <strong>{formatValue(points[shown].value, unit)}</strong>{' '}
        <span className="text-muted-foreground">
          at {formatTime(points[shown].timeMs)}
        </span>
      </figcaption>
      <svg
        className="[&_text]:fill-muted-foreground block touch-pan-y text-xs tabular-nums"
        width={width}
        height={HEIGHT}
        role="img"
        aria-label={`History of ${label}. Use the arrow keys to read the points.`}
        tabIndex={0}
        onPointerMove={onPointerMove}
        onPointerLeave={() => setActive(undefined)}
        onKeyDown={onKeyDown}
      >
        {ticks.map((tick) => {
          const y = PLOT_BOTTOM - (tick / max) * PLOT_HEIGHT;
          return (
            <g key={tick}>
              <line
                className="stroke-border"
                x1={MARGIN.left}
                x2={MARGIN.left + plotWidth}
                y1={y}
                y2={y}
              />
              <text x={MARGIN.left - 8} y={y + 4} textAnchor="end">
                {formatValue(tick, unit)}
              </text>
            </g>
          );
        })}
        <text x={MARGIN.left} y={HEIGHT - 6}>
          {last > 0 && formatTime(points[0].timeMs)}
        </text>
        <text x={MARGIN.left + plotWidth} y={HEIGHT - 6} textAnchor="end">
          {formatTime(points[last].timeMs)}
        </text>
        <g transform={`translate(${MARGIN.left},0)`}>
          {active !== undefined && (
            <line
              className="stroke-muted-foreground"
              x1={placed[shown].x}
              x2={placed[shown].x}
              y1={MARGIN.top}
              y2={PLOT_BOTTOM}
            />
          )}
          <path className={LINE_CLASS} d={toPath(placed)} />
          <circle
            className="fill-series-1 stroke-background stroke-2"
            cx={placed[shown].x}
            cy={placed[shown].y}
            r={5}
          />
        </g>
      </svg>
    </figure>
  );
}
