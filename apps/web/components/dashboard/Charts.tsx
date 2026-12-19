"use client";

import { useMemo, useRef, useState, type PointerEvent as ReactPointerEvent } from "react";



export type SalesChartPoint = {
  key: string;
  label: string;
  fullLabel: string;
  verified: number;
  received: number;
};

const WIDTH = 1200;
const HEIGHT = 320;
const PAD = { top: 22, right: 18, bottom: 40, left: 56 };
const INNER_WIDTH = WIDTH - PAD.left - PAD.right;
const INNER_HEIGHT = HEIGHT - PAD.top - PAD.bottom;
const BASELINE = PAD.top + INNER_HEIGHT;

type ChartCoordinate = SalesChartPoint & {
  x: number;
  yVerified: number;
  yReceived: number;
};

function coordinateY(value: number, max: number) {
  return PAD.top + INNER_HEIGHT - (value / max) * INNER_HEIGHT;
}

function smoothPath(points: { x: number; y: number }[]) {
  if (points.length === 0) return "";
  if (points.length === 1) return `M${points[0].x.toFixed(1)},${points[0].y.toFixed(1)}`;
  let path = `M${points[0].x.toFixed(1)},${points[0].y.toFixed(1)}`;
  for (let index = 0; index < points.length - 1; index += 1) {
    const previous = points[index - 1] ?? points[index];
    const current = points[index];
    const next = points[index + 1];
    const after = points[index + 2] ?? next;
    const controlOneX = current.x + (next.x - previous.x) / 6;
    const controlOneY = current.y + (next.y - previous.y) / 6;
    const controlTwoX = next.x - (after.x - current.x) / 6;
    const controlTwoY = next.y - (after.y - current.y) / 6;
    path += ` C${controlOneX.toFixed(1)},${controlOneY.toFixed(1)} ${controlTwoX.toFixed(1)},${controlTwoY.toFixed(1)} ${next.x.toFixed(1)},${next.y.toFixed(1)}`;
  }
  return path;
}

function tickIndices(count: number, range: string) {
  if (count <= 1) return [0];
  if (range === "12m") return Array.from({ length: count }, (_, index) => index);
  const maxTicks = 7;
  const result: number[] = [];
  for (let index = 0; index < maxTicks; index += 1) {
    result.push(Math.round((index * (count - 1)) / (maxTicks - 1)));
  }
  return Array.from(new Set(result));
}

/* A compact BDT label for the Y axis. Input is in paisa. */
function axisLabel(paisa: number) {
  const taka = paisa / 100;
  if (taka >= 10_000_000) return `৳${(taka / 10_000_000).toFixed(taka >= 100_000_000 ? 0 : 1)}Cr`;
  if (taka >= 100_000) return `৳${(taka / 100_000).toFixed(taka >= 1_000_000 ? 0 : 1)}L`;
  if (taka >= 1_000) return `৳${(taka / 1_000).toFixed(taka >= 10_000 ? 0 : 1)}k`;
  return `৳${Math.round(taka)}`;
}

export function SalesReportChart({
  points,
  range,
  formatValue,
  label,
}: {
  points: SalesChartPoint[];
  range: string;
  formatValue: (value: number) => string;
  label: string;
}) {
  const [hoverIndex, setHoverIndex] = useState<number | null>(null);
  const svgRef = useRef<SVGSVGElement | null>(null);

  const hasData = points.some((point) => point.verified > 0 || point.received > 0);

  const { coordinates, step, max } = useMemo(() => {
    const highest = Math.max(1, ...points.flatMap((point) => [point.verified, point.received]));
    const gap = points.length > 1 ? INNER_WIDTH / (points.length - 1) : 0;
    const list: ChartCoordinate[] = points.map((point, index) => ({
      ...point,
      x: points.length === 1 ? PAD.left + INNER_WIDTH / 2 : PAD.left + index * gap,
      yVerified: coordinateY(point.verified, highest),
      yReceived: coordinateY(point.received, highest),
    }));
    return { coordinates: list, step: gap, max: highest };
  }, [points]);

  const verifiedPath = useMemo(
    () => smoothPath(coordinates.map((point) => ({ x: point.x, y: point.yVerified }))),
    [coordinates],
  );
  const receivedPath = useMemo(
    () => smoothPath(coordinates.map((point) => ({ x: point.x, y: point.yReceived }))),
    [coordinates],
  );
  const ticks = useMemo(() => tickIndices(coordinates.length, range), [coordinates.length, range]);

  if (!hasData) {
    return (
      <div className="sales-zero" role="status">
        <span className="sales-zero-mark" aria-hidden="true" />
        <strong>No sales data yet.</strong>
        <span>Verified sales for the selected period will appear here.</span>
      </div>
    );
  }

  const active = hoverIndex === null ? null : coordinates[hoverIndex] ?? null;

  function moveHover(event: ReactPointerEvent<SVGRectElement>) {
    const svg = svgRef.current;
    if (!svg || coordinates.length === 0) return;
    const box = svg.getBoundingClientRect();
    if (box.width <= 0) return;
    const pointerX = ((event.clientX - box.left) / box.width) * WIDTH;
    const index =
      coordinates.length === 1 || step === 0
        ? 0
        : Math.round((pointerX - PAD.left) / step);
    setHoverIndex(Math.max(0, Math.min(coordinates.length - 1, index)));
  }

  return (
    <div className="sales-chart">
      <svg ref={svgRef} viewBox={`0 0 ${WIDTH} ${HEIGHT}`} role="img" aria-label={label}>
        <title>{label}</title>
        {[0, 0.25, 0.5, 0.75, 1].map((fraction) => {
          const y = PAD.top + INNER_HEIGHT * fraction;
          return (
            <g key={fraction}>
              <line
                className="sales-grid-line"
                x1={PAD.left}
                x2={WIDTH - PAD.right}
                y1={y}
                y2={y}
              />
              <text
                className="sales-axis-label sales-axis-label--y"
                x={PAD.left - 10}
                y={y + 4}
                textAnchor="end"
              >
                {axisLabel(max * (1 - fraction))}
              </text>
            </g>
          );
        })}

        {coordinates.length > 1 ? (
          <>
            <path className="sales-line sales-line--received" d={receivedPath} />
            <path className="sales-line sales-line--verified" d={verifiedPath} />
          </>
        ) : null}

        {ticks.map((index) => {
          const point = coordinates[index];
          if (!point) return null;
          const anchor = index === 0 ? "start" : index === coordinates.length - 1 ? "end" : "middle";
          return (
            <text
              key={point.key}
              className="sales-axis-label"
              x={point.x}
              y={HEIGHT - 12}
              textAnchor={anchor}
            >
              {point.label}
            </text>
          );
        })}

        {active ? (
          <>
            <line
              className="sales-hover-line"
              x1={active.x}
              x2={active.x}
              y1={PAD.top}
              y2={BASELINE}
            />
            <circle
              className="sales-dot sales-dot--received"
              cx={active.x}
              cy={active.yReceived}
              r={4.5}
            />
            <circle
              className="sales-dot sales-dot--verified"
              cx={active.x}
              cy={active.yVerified}
              r={5}
            />
          </>
        ) : null}

        <rect
          x={PAD.left}
          y={PAD.top}
          width={INNER_WIDTH}
          height={INNER_HEIGHT}
          fill="transparent"
          onPointerMove={moveHover}
          onPointerDown={moveHover}
          onPointerLeave={() => setHoverIndex(null)}
        />
      </svg>

      {active ? (
        <div
          className="sales-tooltip"
          style={{
            left: `${Math.min(84, Math.max(16, (active.x / WIDTH) * 100))}%`,
            top: `${(Math.min(active.yVerified, active.yReceived) / HEIGHT) * 100}%`,
          }}
          role="status"
        >
          <span className="sales-tooltip-date">{active.fullLabel}</span>
          <span className="sales-tooltip-row">
            <i className="sales-tooltip-dot sales-tooltip-dot--verified" aria-hidden="true" />
            <span>Verified</span>
            <strong>{formatValue(active.verified)}</strong>
          </span>
          {active.received !== active.verified ? (
            <span className="sales-tooltip-row">
              <i className="sales-tooltip-dot sales-tooltip-dot--received" aria-hidden="true" />
              <span>Recorded</span>
              <strong>{formatValue(active.received)}</strong>
            </span>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}
