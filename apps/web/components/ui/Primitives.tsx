"use client";

import {
  useEffect,
  useRef,
  useState,
  type ButtonHTMLAttributes,
  type InputHTMLAttributes,
  type ReactNode,
  type RefObject,
  type SelectHTMLAttributes,
} from "react";
import {
  BadgeCheck,
  CircleX,
  Clock,
  LoaderCircle,
  ShieldAlert,
  WifiOff,
  type LucideIcon,
} from "lucide-react";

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
  icon: Icon,
  trend,
  sparkline,
}: {
  label: string;
  value: string | number;
  note?: string;
  tone?: Tone;
  icon?: LucideIcon;
  trend?: string;
  sparkline?: number[];
}) {
  return (
    <div className="stat-tile" data-tone={tone}>
      <div className="stat-tile-head">
        <span className="stat-label">{label}</span>
        {Icon ? (
          <span className="stat-tile-icon" aria-hidden="true">
            <Icon size={17} />
          </span>
        ) : null}
      </div>
      <span className="stat-value">{value}</span>
      {sparkline && sparkline.length > 1 ? (
        <svg className="stat-sparkline" viewBox="0 0 120 28" preserveAspectRatio="none" aria-hidden="true">
          <polyline
            points={sparkline
              .map((v, i) => {
                const max = Math.max(1, ...sparkline);
                const x = (i / (sparkline.length - 1)) * 120;
                const y = 28 - (v / max) * 28;
                return `${x.toFixed(1)},${y.toFixed(1)}`;
              })
              .join(" ")}
            fill="none"
            stroke="currentColor"
            strokeWidth="1.5"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </svg>
      ) : null}
      <span className="stat-note">
        {note}
        {trend ? <span className="stat-tile-trend"> · {trend}</span> : null}
      </span>
    </div>
  );
}

const STATUS_ICONS: Record<Tone, LucideIcon> = {
  neutral: WifiOff,
  pending: Clock,
  progress: LoaderCircle,
  verified: BadgeCheck,
  review: Clock,
  rejected: CircleX,
  fraud: ShieldAlert,
};

export function Badge({ tone = "neutral", children }: { tone?: Tone; children: ReactNode }) {
  const Icon = STATUS_ICONS[tone] ?? WifiOff;
  return (
    <span className="badge" data-tone={tone}>
      <Icon size={13} aria-hidden="true" />
      {children}
    </span>
  );
}

export function Panel({
  title,
  description,
  actions,
  className,
  children,
}: {
  title: string;
  description?: string;
  actions?: ReactNode;
  /** Layout only, so a grid can place the panel without a wrapper element. */
  className?: string;
  children: ReactNode;
}) {
  return (
    <section className={className ? `panel ${className}` : "panel"}>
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

/** The page title at the top of a dashboard section. */
export function PageHeader({
  title,
  description,
  actions,
}: {
  title: string;
  description?: string;
  actions?: ReactNode;
}) {
  return (
    <header className="dashboard-heading">
      <div>
        <h1>{title}</h1>
        {description ? <p>{description}</p> : null}
      </div>
      {actions ? <div className="actions-row">{actions}</div> : null}
    </header>
  );
}

export function Toolbar({ children }: { children: ReactNode }) {
  return <div className="toolbar">{children}</div>;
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

/** Tabs behave like filter chips but announce themselves as a tab list. */
export function Tabs({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="filter-bar" role="tablist" aria-label={label}>
      {children}
    </div>
  );
}

export function Tab({
  active,
  onClick,
  children,
}: {
  active: boolean;
  onClick: () => void;
  children: ReactNode;
}) {
  return (
    <button type="button" role="tab" aria-selected={active} className="filter-chip" onClick={onClick}>
      {children}
    </button>
  );
}

type ButtonVariant = "primary" | "secondary" | "quiet" | "danger";

export function Button({
  variant = "primary",
  size = "md",
  children,
  className,
  ...props
}: ButtonHTMLAttributes<HTMLButtonElement> & { variant?: ButtonVariant; size?: "sm" | "md" }) {
  const classes = [
    "button",
    size === "sm" ? "button-small" : "",
    variant === "secondary" ? "button-secondary" : "",
    variant === "quiet" ? "button-quiet" : "",
    variant === "danger" ? "button-danger" : "",
    className ?? "",
  ]
    .filter(Boolean)
    .join(" ");
  return (
    // Default type is button: a form submit must be explicit.
    <button type="button" className={classes} {...props}>
      {children}
    </button>
  );
}

export function Field({
  label,
  hint,
  children,
}: {
  label: string;
  hint?: string;
  children: ReactNode;
}) {
  return (
    <label className="field-group">
      <span className="field-label">{label}</span>
      {children}
      {hint ? <span className="field-hint">{hint}</span> : null}
    </label>
  );
}

export function Input(props: InputHTMLAttributes<HTMLInputElement>) {
  return <input {...props} />;
}

export function Select({ children, ...props }: SelectHTMLAttributes<HTMLSelectElement>) {
  return <select {...props}>{children}</select>;
}

/** A table wrapper. Panels compose thead/tbody, so columns stay explicit. */
export function Table({ label, children }: { label?: string; children: ReactNode }) {
  return (
    <div className="table-wrap">
      <table className="data-table" aria-label={label}>
        {children}
      </table>
    </div>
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
    <span className="risk-meter" data-level={level}>
      <span className="risk-bar">
        <span style={{ width: `${clamped}%` }} />
      </span>
      <span className="risk-caption">
        {label} · {clamped}
      </span>
    </span>
  );
}

/**
 * Escape closes a modal, Tab is kept inside it, and the page behind cannot
 * scroll. Focus returns to wherever it was when the modal closes.
 */
function useModal(open: boolean, onClose: () => void, ref: RefObject<HTMLElement | null>) {
  useEffect(() => {
    if (!open) return;
    const previous = document.activeElement as HTMLElement | null;
    function onKey(event: KeyboardEvent) {
      if (event.key === "Escape") {
        onClose();
        return;
      }
      if (event.key !== "Tab" || !ref.current) return;
      const focusable = ref.current.querySelectorAll<HTMLElement>(
        'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])',
      );
      if (focusable.length === 0) return;
      const first = focusable[0];
      const last = focusable[focusable.length - 1];
      if (event.shiftKey && document.activeElement === first) {
        event.preventDefault();
        last.focus();
      } else if (!event.shiftKey && document.activeElement === last) {
        event.preventDefault();
        first.focus();
      }
    }
    document.addEventListener("keydown", onKey);
    const overflow = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    ref.current?.focus();
    return () => {
      document.removeEventListener("keydown", onKey);
      document.body.style.overflow = overflow;
      previous?.focus?.();
    };
  }, [open, onClose, ref]);
}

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
  useModal(open, onClose, ref);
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

/** A side sheet for record detail, so the list stays visible behind it. */
export function Drawer({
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
  useModal(open, onClose, ref);
  if (!open) return null;
  return (
    <div
      className="dialog-backdrop drawer-backdrop"
      onClick={(event) => {
        if (event.target === event.currentTarget) onClose();
      }}
    >
      <aside className="drawer" role="dialog" aria-modal="true" aria-label={title} ref={ref} tabIndex={-1}>
        <div className="drawer-head">
          <h2>{title}</h2>
          <Button variant="quiet" size="sm" onClick={onClose} aria-label="Close">
            Close
          </Button>
        </div>
        <div className="drawer-body">{children}</div>
        {actions ? <div className="dialog-actions">{actions}</div> : null}
      </aside>
    </div>
  );
}

/** Shows a success or error message and clears itself after a few seconds. */
export function Toast({ message, tone }: { message: string; tone: "info" | "success" | "error" }) {
  // Visibility is keyed by the message, so a new message appears even after an
  // earlier one has faded. The timer is the only place that sets it.
  const [hidden, setHidden] = useState<string | null>(null);
  useEffect(() => {
    const id = window.setTimeout(() => setHidden(message), 4500);
    return () => window.clearTimeout(id);
  }, [message]);
  if (!message || hidden === message) return null;
  return (
    <div className="toast" data-tone={tone} role="status" aria-live="polite">
      {message}
    </div>
  );
}

export function Loading({ label }: { label: string }) {
  return (
    <div className="stack-tight" aria-busy="true" aria-label={label}>
      <Skeleton width="40%" />
      <Skeleton width="72%" />
      <Skeleton width="58%" />
    </div>
  );
}

export function Skeleton({ width = "100%" }: { width?: string }) {
  return <div className="skeleton" style={{ width }} />;
}

export function ErrorLine({ message }: { message: string }) {
  if (!message) return null;
  return (
    <p className="form-error" role="alert">
      {message}
    </p>
  );
}

/** Copies a value to the clipboard and confirms it, without a toast. */
export function CopyButton({ value, label = "Copy" }: { value: string; label?: string }) {
  const [copied, setCopied] = useState(false);
  async function copy() {
    try {
      await navigator.clipboard.writeText(value);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1500);
    } catch {
      // Clipboard access can be refused; the value is still on screen to select.
    }
  }
  return (
    <button type="button" className="text-button" onClick={copy} aria-label={`${label}: ${value}`}>
      {copied ? "Copied" : label}
    </button>
  );
}

export function Pagination({
  total,
  shown,
  hasMore,
  onNext,
  onPrevious,
  canPrevious = true,
}: {
  total: number;
  shown: number;
  hasMore: boolean;
  onNext: () => void;
  onPrevious: () => void;
  canPrevious?: boolean;
}) {
  if (total === 0) return null;
  return (
    <div className="pagination">
      <span className="pagination-count">
        Showing {shown} of {total}
      </span>
      <div className="actions-row">
        <Button variant="secondary" size="sm" onClick={onPrevious} disabled={!canPrevious}>
          Previous
        </Button>
        <Button variant="secondary" size="sm" onClick={onNext} disabled={!hasMore}>
          Next
        </Button>
      </div>
    </div>
  );
}