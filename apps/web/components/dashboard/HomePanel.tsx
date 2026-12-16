"use client";

import { useMemo, useState } from "react";
import { ChevronDown } from "lucide-react";
import { formatBDT, formatDate, stateLabel, stateTone } from "@/lib/format";
import { useApi } from "@/lib/useApi";
import type {
  DashboardMetrics,
  DashboardSummary,
  ListPagination,
  PaymentTransaction,
  RiskLevel,
} from "@/lib/types";
import { Badge, EmptyState, ErrorLine, Loading, Pagination } from "@/components/ui/Primitives";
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
  return new Intl.NumberFormat("en-BD", {
    style: "currency",
    currency: "BDT",
    maximumFractionDigits: 0,
  }).format(paisa / 100);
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

export function HomePanel() {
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
  const cards = [
    {
      label: "Today's Sales",
      value: todayMetrics.data ? formatBDTWhole(todayMetrics.data.metrics.verified_amount_paisa) : "—",
      note: "Verified today",
    },
    {
      label: "Total Sales",
      value: totals ? formatBDTWhole(totals.verified_amount_paisa) : "—",
      note: "Verified all time",
    },
    {
      label: "Total Orders",
      value: totals ? formatInteger(totals.total_transactions) : "—",
      note: "Recorded orders",
    },
    {
      label: "Total Customers",
      value:
        totals && typeof totals.unique_customers === "number"
          ? formatInteger(totals.unique_customers)
          : "—",
      note: "Unique payers",
    },
  ];

  const rows = transactions.data?.transactions ?? [];
  const meta = transactions.data?.pagination;
  const rangeLabel = RANGES.find((option) => option.id === range)?.label ?? "Last 12 Months";

  return (
    <div className="home-refined">
      <ErrorLine message={summary.error || todayMetrics.error} />

      <section className="sum-grid" aria-label="Sales summary">
        {cards.map((card) => (
          <article className="sum-card" key={card.label}>
            <span className="sum-label">{card.label}</span>
            <strong className="sum-value">{card.value}</strong>
            <span className="sum-note">{card.note}</span>
          </article>
        ))}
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
            <ChevronDown className="sales-select-icon" size={16} aria-hidden="true" />
          </div>
        </div>
        {graphMetrics.error && !graphMetrics.data ? (
          <ErrorLine message={graphMetrics.error} />
        ) : !graphMetrics.data ? (
          <Loading label="Loading sales report" />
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
          <h2 id="transactions-title">Transactions</h2>
        </div>

        <ErrorLine message={transactions.error} />
        {!transactions.data ? (
          <Loading label="Loading transactions" />
        ) : rows.length === 0 ? (
          <EmptyState title="No transactions yet.">
            Verified payment records will appear here once your phone forwards them.
          </EmptyState>
        ) : (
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
                    <td>
                      <ProviderLabel provider={item.provider} />
                    </td>
                    <td className="tx-date">{formatDate(item.created_at)}</td>
                    <td>
                      <Badge tone={stateTone(item.state)}>{stateLabel(item.state)}</Badge>
                    </td>
                    <td>
                      <span className="mono tx-id" title={item.trx_id}>
                        {item.trx_id}
                      </span>
                    </td>
                    <td className="num tx-amount">{formatBDT(item.amount_paisa)}</td>
                    <td>
                      <RiskPercent score={item.risk_score} level={item.risk_level} />
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}

        {meta ? (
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
