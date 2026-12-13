"use client";

import { useEffect, useRef, type ReactNode } from "react";

/**
 * The small set of shared pieces the dashboard is built from. They compose the
 * global classes in globals.css, so every screen keeps one visual identity
 * instead of restyling itself with inline overrides.
 */

export type Tone = "neutral" | "pending" | "progress" | "verified" | "review" | "rejected" | "fraud";

export function StatTile({
  label,
  value,
  note,
  tone = "neutral",
}: {
  label: string;
  value: string | number;
  note?: string;
  tone?: Tone;
}) {
  return (
    <div className="stat-tile" data-tone={tone}>
      <span className="stat-label">{label}</span>
      <span className="stat-value">{value}</span>
      {note ? <span className="stat-note">{note}</span> : null}
    </div>
  );
}

export function Badge({ tone = "neutral", children }: { tone?: Tone; children: ReactNode }) {
  return (
    <span className="badge" data-tone={tone}>
      {children}
    </span>
  );
}

export function Panel({
  title,
  description,
  actions,
  children,
}: {
  title: string;
  description?: string;
  actions?: ReactNode;
  children: ReactNode;
}) {
  return (
    <section className="panel">
      <div className="panel-head">
        <div>
          <h2>{title}</h2>
          {description ? <p>{description}</p> : null}
        </div>
        {actions ? <div className="actions-row">{actions}</div> : null}
      </div>
      {children}
    </section>
  );
}

export function FilterBar({ children }: { children: ReactNode }) {
  return (
    <div className="filter-bar" role="group">
      {children}
    </div>
  );
}

export function FilterChip({
  active,
  onClick,
  children,
}: {
  active: boolean;
  onClick: () => void;
  children: ReactNode;
}) {
  return (
    <button type="button" className="filter-chip" aria-pressed={active} onClick={onClick}>
      {children}
    </button>
  );
}

export function EmptyState({ title, children }: { title: string; children?: ReactNode }) {
  return (
    <div className="empty-state">
      <strong>{title}</strong>
      {children}
    </div>
  );
}

export function Notice({ tone = "info", children }: { tone?: "info" | "warn"; children: ReactNode }) {
  return (
    <p className="notice" data-tone={tone}>
      {children}
    </p>
  );
}

export function KeyValueList({ items }: { items: { label: string; value: ReactNode }[] }) {
  return (
    <dl className="kv-list">
      {items.map((item) => (
        <div className="kv-row" key={item.label}>
          <dt>{item.label}</dt>
          <dd>{item.value}</dd>
        </div>
      ))}
    </dl>
  );
}

export function RiskMeter({ level, score, label }: { level: string; score: number; label: string }) {
  const clamped = Math.max(0, Math.min(100, score));
  return (
    <span className="risk-meter" style={{ color: `var(--risk-${level === "none" ? "none" : level})` }}>
      <span className="risk-bar">
        <span style={{ width: `${clamped}%` }} />
      </span>
      <span style={{ color: "var(--muted)" }}>
        {label} · {clamped}
      </span>
    </span>
  );
}

/** A modal dialog. It traps nothing and is closed with Escape or the backdrop. */
export function Dialog({
  open,
  title,
  onClose,
  children,
  actions,
}: {
  open: boolean;
  title: string;
  onClose: () => void;
  children: ReactNode;
  actions?: ReactNode;
}) {
  const ref = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    if (!open) return;
    function onKey(event: KeyboardEvent) {
      if (event.key === "Escape") onClose();
    }
    document.addEventListener("keydown", onKey);
    ref.current?.focus();
    return () => document.removeEventListener("keydown", onKey);
  }, [open, onClose]);

  if (!open) return null;
  return (
    <div
      className="dialog-backdrop"
      onClick={(event) => {
        if (event.target === event.currentTarget) onClose();
      }}
    >
      <div className="dialog" role="dialog" aria-modal="true" aria-label={title} ref={ref} tabIndex={-1}>
        <h2>{title}</h2>
        {children}
        {actions ? <div className="dialog-actions">{actions}</div> : null}
      </div>
    </div>
  );
}

export function Toast({ message, tone }: { message: string; tone: "info" | "success" | "error" }) {
  return (
    <div className="toast" data-tone={tone} role="status" aria-live="polite">
      {message}
    </div>
  );
}

export function Loading({ label }: { label: string }) {
  return (
    <div className="stack-tight" aria-busy="true" aria-label={label}>
      <div className="skeleton" style={{ width: "40%" }} />
      <div className="skeleton" style={{ width: "72%" }} />
      <div className="skeleton" style={{ width: "58%" }} />
    </div>
  );
}

export function ErrorLine({ message }: { message: string }) {
  if (!message) return null;
  return (
    <p className="form-error" role="alert">
      {message}
    </p>
  );
}
