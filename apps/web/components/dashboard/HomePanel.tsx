"use client";

import { useMemo, useState } from "react";
import {
  ArrowRight,
  BarChart3,
  Check,
  ChevronDown,
  ReceiptText,
  RefreshCw,
  ShoppingBag,
  TrendingUp,
  Users,
  Wallet,
  type LucideIcon,
} from "lucide-react";
import { formatBDT, formatDate, stateLabel, stateTone } from "@/lib/format";
import { useApi } from "@/lib/useApi";
import type {
  DashboardMetrics,
  DashboardSummary,
  ListPagination,
  PaymentTransaction,
  RiskLevel,
} from "@/lib/types";
import { Badge, Button, EmptyState, ErrorLine, Pagination, Skeleton } from "@/components/ui/Primitives";
import { ProviderLabel } from "@/components/ui/ProviderLogo";
import { SalesReportChart, type SalesChartPoint } from "./Charts";

const RANGES = [
  { id: "today", label: "Today" },
  { id: "7d", label: "Last 7 Days" },
  { id: "30d", label: "Last 30 Days" },
  { id: "90d", label: "Last 90 Days" },
  { id: "12m", label: "Last 12 Months" },
] as const;

type Range = (typeof RANGES)[number]["id"];

export type HomeSection = "transactions" | "pair-phone" | "trusted-senders" | "connected-phone";

const TX_PAGE_SIZE = 8;

function utcDay(value: Date) {
  return value.toISOString().slice(0, 10);
}

function rangeQuery(range: Range) {
  const now = new Date();
  const today = new Date(Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate()));
  if (range === "12m") {
    const from = new Date(Date.UTC(today.getUTCFullYear(), today.getUTCMonth() - 11, 1));
    return `range=custom&from=${utcDay(from)}&to=${utcDay(today)}`;
  }
  return `range=${range}`;
}

function formatBDTWhole(paisa: number) {
  return `৳${new Intl.NumberFormat("en-US", { maximumFractionDigits: 0 }).format(paisa / 100)}`;
}

function formatInteger(value: number) {
  return new Intl.NumberFormat("en-US").format(value);
}

function shortDay(day: string) {
  const [, month, date] = day.split("-");
  return `${date}/${month}`;
}

function fullDay(day: string) {
  return new Intl.DateTimeFormat("en-GB", {
    day: "numeric",
    month: "long",
    year: "numeric",
    timeZone: "UTC",
  }).format(new Date(`${day}T00:00:00Z`));
}

function monthShort(monthKey: string) {
  const [year, month] = monthKey.split("-").map(Number);
  return new Intl.DateTimeFormat("en-GB", { month: "short", timeZone: "UTC" }).format(
    new Date(Date.UTC(year, month - 1, 1)),
  );
}

function monthLong(monthKey: string) {
  const [year, month] = monthKey.split("-").map(Number);
  return new Intl.DateTimeFormat("en-GB", {
    month: "long",
    year: "numeric",
    timeZone: "UTC",
  }).format(new Date(Date.UTC(year, month - 1, 1)));
}

function RiskPercent({ score, level }: { score: number; level: RiskLevel }) {
  const value = Math.max(0, Math.min(100, Math.round(score)));
  return (
    <span className="tx-risk" data-level={level}>
      <span className="tx-risk-track" aria-hidden="true">
        <span className="tx-risk-fill" style={{ width: `${value}%` }} />
      </span>
      <span className="tx-risk-value">{value}%</span>
    </span>
  );
}

type KpiCard = {
  key: string;
  label: string;
  icon: LucideIcon;
  value: string | null;
  note: string;
  loading: boolean;
  failed: boolean;
};

type SetupStep = {
  key: string;
  title: string;
  description: string;
  done: boolean;
  cta: string;
  target: HomeSection;
};

export function HomePanel({
  onNavigate,
}: {
  onNavigate?: (section: HomeSection) => void;
}) {
  const [range, setRange] = useState<Range>("12m");
  const [cursors, setCursors] = useState<string[]>([]);

  const todayMetrics = useApi<{ metrics: DashboardMetrics }>(
    "/v1/dashboard/metrics?range=today",
    "Could not load today's sales.",
  );
  const summary = useApi<{ summary: DashboardSummary }>(
    "/v1/dashboard/summary",
    "Could not load the sales summary.",
  );
  const graphMetrics = useApi<{ metrics: DashboardMetrics }>(
    `/v1/dashboard/metrics?${rangeQuery(range)}`,
    "Could not load the sales report.",
  );

  const txQuery = useMemo(() => {
    const params = new URLSearchParams({ limit: String(TX_PAGE_SIZE) });
    const cursor = cursors[cursors.length - 1];
    if (cursor) params.set("cursor", cursor);
    return params.toString();
  }, [cursors]);

  const transactions = useApi<{ transactions: PaymentTransaction[]; pagination: ListPagination }>(
    `/v1/transactions?${txQuery}`,
    "Could not load transactions.",
  );

  const graphPoints = useMemo<SalesChartPoint[]>(() => {
    const series = graphMetrics.data?.metrics.series ?? [];
    if (range === "12m") {
      const buckets = new Map<string, { verified: number; received: number }>();
      for (const point of series) {
        const key = point.day.slice(0, 7);
        const current = buckets.get(key) ?? { verified: 0, received: 0 };
        current.verified += point.verified_amount_paisa;
        current.received += point.received_amount_paisa ?? point.verified_amount_paisa;
        buckets.set(key, current);
      }
      return Array.from(buckets.entries()).map(([key, value]) => ({
        key,
        label: monthShort(key),
        fullLabel: monthLong(key),
        verified: value.verified,
        received: value.received,
      }));
    }
    return series.map((point) => ({
      key: point.day,
      label: range === "today" ? "Today" : shortDay(point.day),
      fullLabel: range === "today" ? `Today, ${fullDay(point.day)}` : fullDay(point.day),
      verified: point.verified_amount_paisa,
      received: point.received_amount_paisa ?? point.verified_amount_paisa,
    }));
  }, [graphMetrics.data, range]);

  const totals = summary.data?.summary;

  const todayValue = todayMetrics.data ? todayMetrics.data.metrics.verified_amount_paisa : null;
  const cards: KpiCard[] = [
    {
      key: "today",
      label: "Today's Sales",
      icon: TrendingUp,
      value: todayValue === null ? null : formatBDTWhole(todayValue),
      note: "Verified payments received today",
      loading: todayMetrics.loading,
      failed: todayValue === null && Boolean(todayMetrics.error),
    },
    {
      key: "total",
      label: "Total Sales",
      icon: Wallet,
      value: totals ? formatBDTWhole(totals.verified_amount_paisa) : null,
      note: "All verified payments to date",
      loading: summary.loading,
      failed: !totals && Boolean(summary.error),
    },
    {
      key: "orders",
      label: "Total Orders",
      icon: ShoppingBag,
      value: totals ? formatInteger(totals.total_transactions) : null,
      note: "Payment records received",
      loading: summary.loading,
      failed: !totals && Boolean(summary.error),
    },
    {
      key: "customers",
      label: "Total Customers",
      icon: Users,
      value:
        totals && typeof totals.unique_customers === "number"
          ? formatInteger(totals.unique_customers)
          : null,
      note: "Unique payers with a payment record",
      loading: summary.loading,
      failed: !totals && Boolean(summary.error),
    },
  ];

  const setupSteps: SetupStep[] = totals
    ? [
        {
          key: "device",
          title: "Pair a phone",
          description: "Connect the phone that receives your payment messages.",
          done: totals.devices > 0,
          cta: "Pair a phone",
          target: "pair-phone",
        },
        {
          key: "providers",
          title: "Configure payment providers",
          description: "Trust the bKash, Nagad or Rocket senders in the app.",
          done: (totals.trusted_senders_active ?? 0) > 0 || (totals.trusted_senders ?? 0) > 0,
          cta: "Open providers",
          target: "trusted-senders",
        },
        {
          key: "messages",
          title: "Confirm messages arrive",
          description: "Payment messages from the phone start reaching SwipPay.",
          done: (totals.sms_evidence_total ?? 0) > 0,
          cta: "Check connected devices",
          target: "connected-phone",
        },
        {
          key: "verified",
          title: "Receive a verified payment",
          description: "A payment is verified when it matches a recorded order.",
          done: (totals.verified_payments ?? 0) > 0,
          cta: "View transactions",
          target: "transactions",
        },
      ]
    : [];
  const setupDone = setupSteps.filter((step) => step.done).length;
  const showSetup = setupSteps.length > 0 && setupDone < setupSteps.length;

  const rows = transactions.data?.transactions ?? [];
  const meta = transactions.data?.pagination;
  const hasSales = graphPoints.some((point) => point.verified > 0 || point.received > 0);
  const rangeLabel = RANGES.find((option) => option.id === range)?.label ?? "Last 12 Months";
  const summaryFailed = (summary.error && !summary.data) || (todayMetrics.error && !todayMetrics.data);

  function retrySummary() {
    if (todayMetrics.error) todayMetrics.reload();
    if (summary.error) summary.reload();
  }

  return (
    <div className="home-refined">
      {summaryFailed ? (
        <div className="dash-alert" role="alert">
          <span>Some summary figures could not be loaded right now.</span>
          <Button variant="secondary" size="sm" onClick={retrySummary}>
            <RefreshCw size={14} aria-hidden="true" />
            Try again
          </Button>
        </div>
      ) : null}

      {showSetup ? (
        <section className="setup-card" aria-labelledby="setup-title">
          <div className="setup-head">
            <div>
              <h2 id="setup-title">Finish setting up SwipPay</h2>
              <p>
                {setupDone} of {setupSteps.length} steps complete
              </p>
            </div>
            <div
              className="setup-progress"
              role="progressbar"
              aria-valuemin={0}
              aria-valuemax={setupSteps.length}
              aria-valuenow={setupDone}
              aria-label="Setup progress"
            >
              <span style={{ width: `${(setupDone / setupSteps.length) * 100}%` }} />
            </div>
          </div>
          <ol className="setup-steps">
            {setupSteps.map((step, index) => (
              <li key={step.key} className="setup-step" data-done={step.done ? "true" : "false"}>
                <span className="setup-marker" aria-hidden="true">
                  {step.done ? <Check size={13} /> : index + 1}
                </span>
                <div className="setup-step-body">
                  <strong>{step.title}</strong>
                  <p>{step.description}</p>
                  {!step.done && onNavigate ? (
                    <button
                      type="button"
                      className="setup-link"
                      onClick={() => onNavigate(step.target)}
                    >
                      {step.cta}
                      <ArrowRight size={13} aria-hidden="true" />
                    </button>
                  ) : null}
                </div>
              </li>
            ))}
          </ol>
        </section>
      ) : null}

      <section className="sum-grid" aria-label="Sales summary">
        {cards.map((card) => {
          const Icon = card.icon;
          return (
            <article className="sum-card" key={card.key}>
              <div className="sum-card-top">
                <span className="sum-label">{card.label}</span>
                <span className="sum-icon" aria-hidden="true">
                  <Icon size={16} />
                </span>
              </div>
              {card.loading ? (
                <span className="sum-value-skeleton" role="status" aria-label={`Loading ${card.label}`}>
                  <Skeleton width="62%" />
                </span>
              ) : (
                <strong className={card.failed ? "sum-value sum-value--muted" : "sum-value"}>
                  {card.failed ? "Unavailable" : card.value}
                </strong>
              )}
              <span className="sum-note">
                {card.loading ? "Loading…" : card.failed ? "This value could not be loaded." : card.note}
              </span>
            </article>
          );
        })}
      </section>

      <section className="sales-card" aria-labelledby="sales-report-title">
        <div className="sales-card-head">
          <div>
            <h2 id="sales-report-title">Sales Report</h2>
            <p>Verified sales trends over time.</p>
          </div>
          <div className="sales-select-wrap">
            <select
              className="sales-select"
              value={range}
              onChange={(event) => setRange(event.target.value as Range)}
              aria-label="Sales report period"
            >
              {RANGES.map((option) => (
                <option key={option.id} value={option.id}>
                  {option.label}
                </option>
              ))}
            </select>
            <ChevronDown className="sales-select-icon" size={15} aria-hidden="true" />
          </div>
        </div>
        {graphMetrics.data && hasSales ? (
          <div className="sales-legend" aria-hidden="true">
            <span>
              <i className="sales-legend-dot sales-legend-dot--verified" />
              Verified
            </span>
            <span>
              <i className="sales-legend-dot sales-legend-dot--received" />
              Recorded
            </span>
          </div>
        ) : null}
        {graphMetrics.error && !graphMetrics.data ? (
          <div className="sales-state" role="alert">
            <EmptyState icon={BarChart3} title="Could not load the sales report.">
              {graphMetrics.error}
            </EmptyState>
            <Button variant="secondary" size="sm" onClick={graphMetrics.reload}>
              <RefreshCw size={14} aria-hidden="true" />
              Try again
            </Button>
          </div>
        ) : !graphMetrics.data ? (
          <div className="sales-loading" role="status" aria-busy="true" aria-label="Loading sales report">
            <Skeleton width="100%" />
          </div>
        ) : !hasSales ? (
          <div className="sales-state sales-state--empty">
            <EmptyState icon={BarChart3} title="No sales data yet.">
              Verified sales for the selected period will appear here once a payment is verified.
            </EmptyState>
          </div>
        ) : (
          <SalesReportChart
            points={graphPoints}
            range={range}
            formatValue={formatBDTWhole}
            label={`Sales report for ${rangeLabel}`}
          />
        )}
      </section>

      <section className="tx-card" aria-labelledby="transactions-title">
        <div className="tx-card-head">
          <div>
            <h2 id="transactions-title">Transactions</h2>
            <p>Latest payment messages forwarded by your connected devices.</p>
          </div>
          {rows.length > 0 && onNavigate ? (
            <button
              type="button"
              className="card-link"
              onClick={() => onNavigate("transactions")}
            >
              View all
              <ArrowRight size={14} aria-hidden="true" />
            </button>
          ) : null}
        </div>

        {transactions.error && !transactions.data ? (
          <div className="sales-state" role="alert">
            <EmptyState icon={ReceiptText} title="Could not load transactions.">
              {transactions.error}
            </EmptyState>
            <Button variant="secondary" size="sm" onClick={transactions.reload}>
              <RefreshCw size={14} aria-hidden="true" />
              Try again
            </Button>
          </div>
        ) : !transactions.data ? (
          <div className="tx-skeleton" role="status" aria-busy="true" aria-label="Loading transactions">
            {Array.from({ length: 4 }).map((_, index) => (
              <div className="tx-skeleton-row" key={index}>
                <Skeleton width="18px" />
                <Skeleton width="14%" />
                <Skeleton width="12%" />
                <Skeleton width="16%" />
                <Skeleton width="10%" />
              </div>
            ))}
          </div>
        ) : rows.length === 0 ? (
          <div className="tx-empty">
            <EmptyState icon={ReceiptText} title="No transactions yet.">
              Payment messages will appear here once your phone forwards them to SwipPay.
            </EmptyState>
          </div>
        ) : (
          <>
            {transactions.error ? <ErrorLine message={transactions.error} /> : null}
            <div className="tx-table-wrap">
              <table className="tx-table" aria-label="Transactions">
                <thead>
                  <tr>
                    <th>Provider</th>
                    <th>Date</th>
                    <th>Status</th>
                    <th>Trnx ID</th>
                    <th className="num">Amount</th>
                    <th>Risk %</th>
                  </tr>
                </thead>
                <tbody>
                  {rows.map((item) => (
                    <tr key={item.id}>
                      <td data-label="Provider">
                        <ProviderLabel provider={item.provider} />
                      </td>
                      <td data-label="Date" className="tx-date">
                        {formatDate(item.created_at)}
                      </td>
                      <td data-label="Status">
                        <Badge tone={stateTone(item.state)}>{stateLabel(item.state)}</Badge>
                      </td>
                      <td data-label="Trnx ID">
                        <span className="mono tx-id" title={item.trx_id}>
                          {item.trx_id}
                        </span>
                      </td>
                      <td data-label="Amount" className="num tx-amount">
                        {formatBDT(item.amount_paisa)}
                      </td>
                      <td data-label="Risk %">
                        <RiskPercent score={item.risk_score} level={item.risk_level} />
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </>
        )}

        {meta && rows.length > 0 ? (
          <Pagination
            total={meta.total}
            shown={rows.length}
            hasMore={meta.has_more}
            canPrevious={cursors.length > 0}
            onNext={() => {
              if (meta.next_cursor) {
                setCursors((current) => [...current, meta.next_cursor as string]);
              }
            }}
            onPrevious={() => setCursors((current) => current.slice(0, -1))}
          />
        ) : null}
      </section>
    </div>
  );
}
