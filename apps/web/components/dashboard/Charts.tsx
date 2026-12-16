"use client";

/**
 * Charts drawn as plain SVG. No charting dependency is added: these are small,
 * accessible, and share the dashboard's colour tokens. Every chart carries a
 * text label so it is not invisible to a screen reader.
 */

const CHART_WIDTH = 640;
const PADDING = { top: 16, right: 12, bottom: 8, left: 12 };

export function TrendChart({
  points,
  label,
  formatValue,
  height = 180,
}: {
  points: { label: string; value: number }[];
  label: string;
  formatValue?: (value: number) => string;
  height?: number;
}) {
  const innerWidth = CHART_WIDTH - PADDING.left - PADDING.right;
  const innerHeight = height - PADDING.top - PADDING.bottom;
  const max = Math.max(1, ...points.map((point) => point.value));
  const step = points.length > 1 ? innerWidth / (points.length - 1) : 0;
  const coordinates = points.map((point, index) => ({
    ...point,
    x: PADDING.left + index * step,
    y: PADDING.top + innerHeight - (point.value / max) * innerHeight,
  }));
  const line = coordinates
    .map((point, index) => `${index === 0 ? "M" : "L"}${point.x.toFixed(1)},${point.y.toFixed(1)}`)
    .join(" ");
  const baseline = PADDING.top + innerHeight;
  const area = coordinates.length
    ? `${line} L${coordinates[coordinates.length - 1].x.toFixed(1)},${baseline} L${coordinates[0].x.toFixed(1)},${baseline} Z`
    : "";

  return (
    <figure className="chart">
      <svg viewBox={`0 0 ${CHART_WIDTH} ${height}`} role="img" aria-label={label}>
        <title>{label}</title>
        {[0, 0.5, 1].map((fraction) => (
          <line
            key={fraction}
            className="chart-grid"
            x1={PADDING.left}
            x2={CHART_WIDTH - PADDING.right}
            y1={PADDING.top + innerHeight * fraction}
            y2={PADDING.top + innerHeight * fraction}
          />
        ))}
        {area ? <path className="chart-area" d={area} /> : null}
        {line ? <path className="chart-line" d={line} /> : null}
        {coordinates.map((point) => (
          <circle key={point.label} className="chart-dot" cx={point.x} cy={point.y} r={2.5}>
            <title>{`${point.label}: ${formatValue ? formatValue(point.value) : point.value}`}</title>
          </circle>
        ))}
      </svg>
      {points.length > 0 ? (
        <figcaption className="chart-legend">
          <span>{points[0].label}</span>
          {points.length > 2 ? <span>{points[Math.floor(points.length / 2)].label}</span> : null}
          <span>{points[points.length - 1].label}</span>
        </figcaption>
      ) : null}
    </figure>
  );
}

export function BarList({
  items,
  formatValue,
  emptyLabel = "Nothing to show yet.",
}: {
  items: { label: string; value: number; note?: string }[];
  formatValue?: (value: number) => string;
  emptyLabel?: string;
}) {
  if (items.length === 0) return <p className="muted-line">{emptyLabel}</p>;
  const max = Math.max(1, ...items.map((item) => item.value));
  return (
    <div className="bar-list">
      {items.map((item) => (
        <div className="bar-row" key={item.label}>
          <span className="bar-label">{item.label}</span>
          <span className="bar-track">
            <span className="bar-fill" style={{ width: `${(item.value / max) * 100}%` }} />
          </span>
          <span className="bar-value">
            {formatValue ? formatValue(item.value) : item.value}
            {item.note ? <span className="bar-note">{item.note}</span> : null}
          </span>
        </div>
      ))}
    </div>
  );
}

/** A single stacked bar, for the payment state mix. */
export function StackedBar({ segments }: { segments: { label: string; value: number; tone: string }[] }) {
  const total = segments.reduce((sum, segment) => sum + segment.value, 0);
  if (total === 0) return <p className="muted-line">Nothing to show yet.</p>;
  return (
    <div className="stacked-wrap">
      <div
        className="stacked-bar"
        role="img"
        aria-label={segments.map((segment) => `${segment.label}: ${segment.value}`).join(", ")}
      >
        {segments
          .filter((segment) => segment.value > 0)
          .map((segment) => (
            <span
              key={segment.label}
              className="stacked-segment"
              data-tone={segment.tone}
              style={{ width: `${(segment.value / total) * 100}%` }}
              title={`${segment.label}: ${segment.value}`}
            />
          ))}
      </div>
      <ul className="stacked-legend">
        {segments.map((segment) => (
          <li key={segment.label}>
            <span className="stacked-swatch" data-tone={segment.tone} />
            {segment.label}: {segment.value}
          </li>
        ))}
      </ul>
    </div>
  );
}

/** A donut chart for a category mix, with a centre label. */
export function DonutChart({
  segments,
  centerLabel,
  centerValue,
  label,
}: {
  segments: { label: string; value: number; color?: string }[];
  centerLabel?: string;
  centerValue?: string;
  label: string;
}) {
  const DONUT_COLORS = ["#2b37b8", "#12663a", "#8a4b00", "#a11d1d", "#5b6070", "#6d9eff"];
  const size = 160;
  const radius = 62;
  const stroke = 22;
  const circumference = 2 * Math.PI * radius;
  const total = Math.max(1, segments.reduce((sum, s) => sum + s.value, 0));
  const arcs = segments.reduce<{ label: string; value: number; color?: string; length: number; offset: number }[]>(
    (acc, segment) => {
      const fraction = segment.value / total;
      const length = fraction * circumference;
      const offset = acc.reduce((s, a) => s + a.length, 0);
      acc.push({ ...segment, length, offset });
      return acc;
    },
    [],
  );
  return (
    <figure className="chart chart--donut">
      <svg viewBox={`0 0 ${size} ${size}`} role="img" aria-label={label}>
        <title>{label}</title>
        <g transform={`translate(${size / 2},${size / 2}) rotate(-90)`}>
          <circle r={radius} cx={0} cy={0} fill="none" stroke="var(--ruled)" strokeWidth={stroke} />
          {arcs.map((arc, index) => (
            <circle
              key={arc.label}
              r={radius}
              cx={0}
              cy={0}
              fill="none"
              stroke={arc.color ?? DONUT_COLORS[index % DONUT_COLORS.length]}
              strokeWidth={stroke}
              strokeDasharray={`${arc.length} ${circumference - arc.length}`}
              strokeDashoffset={-arc.offset}
              strokeLinecap="butt"
            >
              <title>{`${arc.label}: ${arc.value}`}</title>
            </circle>
          ))}
        </g>
        {centerValue ? (
          <text x={size / 2} y={size / 2 - 4} textAnchor="middle" className="donut-center-value">
            {centerValue}
          </text>
        ) : null}
        {centerLabel ? (
          <text x={size / 2} y={size / 2 + 16} textAnchor="middle" className="donut-center-label">
            {centerLabel}
          </text>
        ) : null}
      </svg>
      <ul className="donut-legend">
        {segments.map((segment, index) => (
          <li key={segment.label}>
            <span
              className="donut-swatch"
              style={{ background: segment.color ?? DONUT_COLORS[index % DONUT_COLORS.length] }}
            />
            <span className="donut-legend-label">{segment.label}</span>
            <span className="donut-legend-value">{segment.value}</span>
          </li>
        ))}
      </ul>
    </figure>
  );
}

export function Sparkline({ points, label }: { points: number[]; label: string }) {
  const width = 120;
  const height = 28;
  const max = Math.max(1, ...points);
  const step = points.length > 1 ? width / (points.length - 1) : 0;
  const line = points
    .map((value, index) => `${index === 0 ? "M" : "L"}${(index * step).toFixed(1)},${(height - (value / max) * height).toFixed(1)}`)
    .join(" ");
  return (
    <svg className="sparkline" viewBox={`0 0 ${width} ${height}`} role="img" aria-label={label}>
      <title>{label}</title>
      <path d={line} />
    </svg>
  );
}