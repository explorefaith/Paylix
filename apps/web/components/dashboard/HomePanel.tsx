"use client";

import { useMemo, useState } from "react";
import { formatBDT, formatSince, providerName, stateLabel, stateTone } from "@/lib/format";
import { useApi } from "@/lib/useApi";
import type {
  BreakdownRow,
  DashboardMetrics,
  DashboardSummary,
  Device,
  PaymentTransaction,
} from "@/lib/types";
import {
  Badge,
  Button,
  EmptyState,
  ErrorLine,
  FilterBar,
  FilterChip,
  Loading,
  Notice,
  Panel,
  StatTile,
} from "@/components/ui/Primitives";
import { BarList, DonutChart, TrendChart } from "./Charts";
import {
  BadgeCheck,
  Clock,
  CreditCard,
  DollarSign,
  RefreshCw,
  ShieldAlert,
  TrendingDown,
  TrendingUp,
  Users,
  Wallet,
} from "lucide-react";
import { ProviderLabel } from "@/components/ui/ProviderLogo";

const EMPTY_SERIES: import("@/lib/types").MetricPoint[] = [];

const RANGES = [
  { id: "today", label: "Today" },
  { id: "7d", label: "7 days" },
  { id: "30d", label: "30 days" },
  { id: "90d", label: "90 days" },
] as const;

type Range = (typeof RANGES)[number]["id"];

function percent(value: number) {
  return `${(value * 100).toFixed(1)}%`;
}

function dayLabel(day: string) {
  const [, month, date] = day.split("-");
  return `${date}/${month}`;
}

function formatBDTCompact(value: number) {
  // Compact BDT for headline tiles so large totals stay readable.
  const taka = value / 100;
  if (taka >= 1_000_000) return `৳${(taka / 1_000_000).toFixed(2)}M`;
  if (taka >= 1_000) return `৳${(taka / 1_000).toFixed(1)}K`;
  return formatBDT(value);
}

export function HomePanel() {
  const [range, setRange] = useState<Range>("7d");

  const metrics = useApi<{ metrics: DashboardMetrics }>(
    `/v1/dashboard/metrics?range=${range}`,
    "Could not load the payment metrics.",
  );
  const summary = useApi<{ summary: DashboardSummary }>(
    "/v1/dashboard/summary",
    "Could not load the summary.",
  );
  const devices = useApi<{ devices: Device[] }>("/v1/devices", "Could not load your devices.");
  const recent = useApi<{ transactions: PaymentTransaction[] }>(
    "/v1/transactions?limit=8",
    "Could not load recent payments.",
  );
  // A wider page of transactions lets the overview show real refund and loss
  // figures instead of placeholders. It is still the merchant's own rows.
  const agg = useApi<{ transactions: PaymentTransaction[] }>(
    "/v1/transactions?limit=100",
    "Could not load transaction aggregates.",
  );

  const data = metrics.data?.metrics;
  const totals = summary.data?.summary;
  const series = data?.series ?? EMPTY_SERIES;
  const stateSegments = (data?.by_state ?? []).map((row: BreakdownRow) => ({
    label: stateLabel(row.key),
    value: row.count,
    tone: stateTone(row.key),
  }));
  const providerRows = (data?.by_provider ?? []).map((row: BreakdownRow) => ({
    label: providerName(row.key),
    value: row.verified,
    note: `${row.count} total`,
  }));

  const derived = useMemo(() => {
    const list = agg.data?.transactions ?? [];
    const refundedTotal = list.reduce((sum, t) => sum + (t.refunded_paisa ?? 0), 0);
    const refundCount = list.filter((t) => (t.refunded_paisa ?? 0) > 0).length;
    const rejectedAmount = list
      .filter((t) => t.state === "REJECTED" || t.state === "FRAUD_SUSPECTED" || t.state === "SENDER_REJECTED")
      .reduce((sum, t) => sum + t.amount_paisa, 0);
    const rejectedCount = list.filter(
      (t) => t.state === "REJECTED" || t.state === "FRAUD_SUSPECTED" || t.state === "SENDER_REJECTED",
    ).length;
    const distinctPayers = new Set(list.map((t) => t.sender_number).filter(Boolean)).size;
    const refundPending = list.filter(
      (t) => (t.refunded_paisa ?? 0) > 0 && (t.refunded_paisa ?? 0) < t.amount_paisa,
    ).length;
    const volumeSeries = series.map((p) => p.verified_amount_paisa);
    const receivedSeries = series.map((p) => p.received_count);
    return {
      refundedTotal,
      refundCount,
      rejectedAmount,
      rejectedCount,
      distinctPayers,
      refundPending,
      volumeSeries,
      receivedSeries,
    };
  }, [agg.data, series]);

  const donutColors = ["#2b37b8", "#1f6b4f", "#8a4b00", "#a11d1d", "#754669", "#6d9eff"];
  const donutSegments = stateSegments.map((s, i) => ({
    label: s.label,
    value: s.value,
    color: donutColors[i % donutColors.length],
  }));
  const successRate = Math.max(0, Math.min(1, data?.verification_success_rate ?? 0));

  return (
    <div className="stack ov-page">
      <div className="ov-toolbar">
        <div className="ov-range">
          <span className="ov-range-label">Period</span>
          <FilterBar>
            {RANGES.map((option) => (
              <FilterChip key={option.id} active={range === option.id} onClick={() => setRange(option.id)}>
                {option.label}
              </FilterChip>
            ))}
          </FilterBar>
        </div>
        <Button
          variant="quiet"
          size="sm"
          onClick={() => {
            metrics.reload();
            summary.reload();
            agg.reload();
            recent.reload();
            devices.reload();
          }}
        >
          <RefreshCw size={14} /> Refresh
        </Button>
      </div>

      <ErrorLine message={metrics.error || summary.error || agg.error} />
      {!data ? (
        <Loading label="Loading payment activity" />
      ) : (
        <>
          {/* Financial overview: the four numbers a merchant checks first. */}
          <div className="ov-hero">
            <div className="ov-hero-card ov-hero-card--primary">
              <div className="ov-hero-head">
                <span>Total payment volume</span>
                <TrendingUp size={16} />
              </div>
              <div className="ov-hero-value">{formatBDTCompact(data.verified_amount_paisa)}</div>
              <div className="ov-hero-foot">
                <span>Confirmed in this period</span>
                <span className="ov-hero-badge">{percent(data.verification_success_rate)} success</span>
              </div>
              {derived.volumeSeries.length > 1 ? (
                <svg className="ov-hero-spark" viewBox="0 0 200 48" preserveAspectRatio="none" aria-hidden="true">
                  <polyline
                    points={derived.volumeSeries
                      .map((v, i) => {
                        const max = Math.max(1, ...derived.volumeSeries);
                        const x = (i / (derived.volumeSeries.length - 1)) * 200;
                        const y = 48 - (v / max) * 48;
                        return `${x.toFixed(1)},${y.toFixed(1)}`;
                      })
                      .join(" ")}
                    fill="none"
                    stroke="rgba(255,255,255,0.9)"
                    strokeWidth="2"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                  />
                </svg>
              ) : null}
            </div>

            <div className="ov-hero-card">
              <div className="ov-hero-head">
                <span>Verified payments</span>
                <BadgeCheck size={16} />
              </div>
              <div className="ov-hero-value">{data.verified_payments}</div>
              <div className="ov-hero-foot">
                <span>{percent(data.verification_success_rate)} success rate</span>
              </div>
            </div>

            <div className="ov-hero-card">
              <div className="ov-hero-head">
                <span>Pending payments</span>
                <Clock size={16} />
              </div>
              <div className="ov-hero-value">{totals ? totals.pending_payments : "—"}</div>
              <div className="ov-hero-foot">
                <span>{data.under_review} need review</span>
              </div>
            </div>

            <div className="ov-hero-card">
              <div className="ov-hero-head">
                <span>Failed / unmatched</span>
                <ShieldAlert size={16} />
              </div>
              <div className="ov-hero-value">{data.rejected_transactions}</div>
              <div className="ov-hero-foot">
                <span>{data.suspicious_transactions} suspicious</span>
              </div>
            </div>
          </div>

          {/* Revenue, customer and refund detail from the merchant's own rows. */}
          <div className="stat-grid stat-grid-wide ov-secondary">
            <StatTile
              label="Total revenue"
              value={formatBDTCompact(data.verified_amount_paisa)}
              note="Confirmed in this period"
              tone="verified"
              icon={DollarSign}
              sparkline={derived.volumeSeries}
            />
            <StatTile
              label="Total earning"
              value={formatBDTCompact(Math.max(0, data.verified_amount_paisa - derived.refundedTotal))}
              note={`After ${formatBDTCompact(derived.refundedTotal)} refunded`}
              icon={Wallet}
            />
            <StatTile
              label="Per customer"
              value={derived.distinctPayers}
              note="Distinct payers in this period"
              icon={Users}
            />
            <StatTile
              label="Refunds issued"
              value={formatBDT(derived.refundedTotal)}
              note={`${derived.refundCount} refund(s)`}
              tone="verified"
              icon={CreditCard}
            />
            <StatTile
              label="Refund pending"
              value={derived.refundPending}
              note="Partial refunds open"
              tone="pending"
              icon={Clock}
            />
            <StatTile
              label="Loss (rejected)"
              value={formatBDT(derived.rejectedAmount)}
              note={`${derived.rejectedCount} rejected`}
              tone="fraud"
              icon={TrendingDown}
              sparkline={derived.receivedSeries}
            />
          </div>

          <div className="ov-section-head">
            <div>
              <span className="ov-eyebrow">Analytics</span>
              <h2>Payment activity and verification</h2>
            </div>
          </div>

          <div className="overview-grid ov-grid">
            <Panel
              title="Payment activity"
              description="Verified payment volume over time."
              className="span-8"
            >
              <TrendChart
                label={`Verified payment volume over ${range}`}
                formatValue={(value) => formatBDT(value)}
                points={series.map((point) => ({
                  label: dayLabel(point.day),
                  value: point.verified_amount_paisa,
                }))}
              />
            </Panel>

            <Panel
              title="Verification mix"
              description="How the payments in this period were decided."
              className="span-4"
            >
              {donutSegments.every((s) => s.value === 0) ? (
                <p className="muted-line">Nothing to show yet.</p>
              ) : (
                <DonutChart
                  label="Payment state mix"
                  centerValue={String(data.total_transactions)}
                  centerLabel="total"
                  segments={donutSegments}
                />
              )}
              <div className="ov-rate">
                <div className="ov-rate-head">
                  <span>Verification success rate</span>
                  <strong>{percent(successRate)}</strong>
                </div>
                <span className="ov-rate-track" aria-hidden="true">
                  <span className="ov-rate-fill" style={{ width: `${successRate * 100}%` }} />
                </span>
              </div>
            </Panel>

            <Panel title="Payment providers" description="Verified payments per provider." className="span-4">
              <BarList
                items={providerRows}
                formatValue={(value) => `${value}`}
                emptyLabel="No payment arrived in this period."
              />
            </Panel>

            <Panel
              title="Transaction activity"
              description="Payment messages received each day."
              className="span-4"
            >
              <TrendChart
                label={`Payment messages received over ${range}`}
                formatValue={(value) => `${value}`}
                points={series.map((point) => ({
                  label: dayLabel(point.day),
                  value: point.received_count,
                }))}
              />
            </Panel>

            <Panel
              title="Needs attention"
              description="Anything waiting for a person rather than a rule."
              className="span-4"
            >
              {data.under_review === 0 &&
              (totals?.open_fraud_events ?? 0) === 0 &&
              derived.refundPending === 0 ? (
                <EmptyState title="Nothing is waiting.">
                  Every payment in this period was decided automatically.
                </EmptyState>
              ) : (
                <div className="stack-tight">
                  {data.under_review > 0 ? (
                    <Notice tone="warn">
                      <a href="#transactions">{data.under_review} payment(s) need a decision.</a> Open the
                      ledger, or review the order in the risk section.
                    </Notice>
                  ) : null}
                  {(totals?.open_fraud_events ?? 0) > 0 ? (
                    <Notice tone="warn">
                      <a href="#fraud">{totals?.open_fraud_events} open fraud event(s).</a> Each one records
                      why a payment was held back.
                    </Notice>
                  ) : null}
                  {derived.refundPending > 0 ? (
                    <Notice tone="warn">
                      {derived.refundPending} partial refund(s) are still open.
                    </Notice>
                  ) : null}
                </div>
              )}
            </Panel>
          </div>

          <div className="ov-section-head">
            <div>
              <span className="ov-eyebrow">Recent activity</span>
              <h2>Latest payments and connected devices</h2>
            </div>
          </div>

          <div className="overview-grid ov-grid">
            <Panel
              title="Recent transactions"
              description="The newest messages the phone forwarded."
              className="span-8"
              actions={
                <a className="text-button" href="#transactions">
                  Open the ledger
                </a>
              }
            >
              <ErrorLine message={recent.error} />
              {!recent.data ? (
                <Loading label="Loading recent payments" />
              ) : recent.data.transactions.length === 0 ? (
                <EmptyState title="No payment has arrived yet.">
                  Once the paired phone forwards a payment message from a trusted sender, it appears here.
                </EmptyState>
              ) : (
                <ul className="ov-list">
                  {recent.data.transactions.map((item) => (
                    <li className="ov-list-row" key={item.id}>
                      <div className="ov-list-main">
                        <span className="ov-list-title">
                          {formatBDT(item.amount_paisa)}
                          <span className="ov-dot">·</span>
                          <ProviderLabel provider={item.provider} />
                        </span>
                        <span className="ov-list-meta">
                          <span className="mono">{item.trx_id}</span> · {formatSince(item.created_at)}
                          {item.refunded_paisa > 0 ? (
                            <span> · refunded {formatBDT(item.refunded_paisa)}</span>
                          ) : null}
                        </span>
                      </div>
                      <Badge tone={stateTone(item.state)}>{stateLabel(item.state)}</Badge>
                    </li>
                  ))}
                </ul>
              )}
            </Panel>

            <Panel
              title="Connected devices"
              description="Phone and SMS monitoring status."
              className="span-4"
            >
              <div className="ov-mini-stats">
                <div>
                  <strong>{totals?.devices_monitoring ?? 0}</strong>
                  <span>monitoring</span>
                </div>
                <div>
                  <strong>{totals?.trusted_senders_active ?? 0}</strong>
                  <span>active senders</span>
                </div>
              </div>
              {devices.error ? <ErrorLine message={devices.error} /> : null}
              {!devices.data ? (
                <Loading label="Loading devices" />
              ) : devices.data.devices.length === 0 ? (
                <EmptyState title="No phone is paired yet.">
                  <a href="#pair-phone">Pair the phone</a> that receives your payment messages before SwipPay
                  can verify anything.
                </EmptyState>
              ) : (
                <ul className="ov-list">
                  {devices.data.devices.map((device) => (
                    <li className="ov-list-row" key={device.id}>
                      <div className="ov-list-main">
                        <span className="ov-list-title">{device.name}</span>
                        <span className="ov-list-meta">
                          Last sync {formatSince(device.last_seen_at)} · config v{device.config_version}
                        </span>
                      </div>
                      <Badge
                        tone={
                          device.revoked_at
                            ? "rejected"
                            : device.paused_at
                              ? "review"
                              : device.monitoring_enabled
                                ? "verified"
                                : "pending"
                        }
                      >
                        {device.revoked_at
                          ? "Revoked"
                          : device.paused_at
                            ? "Paused"
                            : device.monitoring_enabled
                              ? "Monitoring"
                              : "Monitoring off"}
                      </Badge>
                    </li>
                  ))}
                </ul>
              )}
            </Panel>
          </div>
        </>
      )}
    </div>
  );
}
