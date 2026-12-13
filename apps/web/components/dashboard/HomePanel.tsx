"use client";

import { useState } from "react";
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
  Toolbar,
} from "@/components/ui/Primitives";
import { BarList, StackedBar, TrendChart } from "./Charts";
import { ProviderLabel } from "@/components/ui/ProviderLogo";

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
  // The API returns YYYY-MM-DD; show a short, locale-neutral month/day.
  const [, month, date] = day.split("-");
  return `${date}/${month}`;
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

  const data = metrics.data?.metrics;
  const totals = summary.data?.summary;
  const series = data?.series ?? [];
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

  return (
    <div className="stack">
      <Toolbar>
        <FilterBar>
          {RANGES.map((option) => (
            <FilterChip key={option.id} active={range === option.id} onClick={() => setRange(option.id)}>
              {option.label}
            </FilterChip>
          ))}
        </FilterBar>
        <Button
          variant="quiet"
          size="sm"
          onClick={() => {
            metrics.reload();
            summary.reload();
          }}
        >
          Refresh
        </Button>
      </Toolbar>

      <ErrorLine message={metrics.error || summary.error} />
      {!data ? (
        <Loading label="Loading payment activity" />
      ) : (
        <>
          {/* One row of numbers across the width, the way a statement is read:
              the totals first, then the shape of the period beneath them. */}
          <div className="stat-grid stat-grid-wide">
            <StatTile
              label="Verified payments"
              value={data.verified_payments}
              note={`${formatBDT(data.verified_amount_paisa)} in total`}
              tone="verified"
            />
            <StatTile
              label="Success rate"
              value={percent(data.verification_success_rate)}
              note="Of the payments that reached a decision"
              tone="verified"
            />
            <StatTile label="Awaiting review" value={data.under_review} note="Needs your decision" tone="review" />
            <StatTile label="Suspicious" value={data.suspicious_transactions} note="Quarantined by the checks" tone="fraud" />
            <StatTile label="Rejected" value={data.rejected_transactions} note="Amount or reference mismatch" tone="rejected" />
            <StatTile label="Transactions" value={data.total_transactions} note="In this period" />
          </div>

          <div className="overview-grid">
            <Panel
              title="Verified volume"
              description="What was confirmed each day in this period."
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
              title="Payment states"
              description="Where the payments in this period ended up."
              className="span-4"
            >
              <StackedBar segments={stateSegments} />
            </Panel>

            <Panel title="By provider" description="Verified payments per provider." className="span-6">
              <BarList items={providerRows} emptyLabel="No payment arrived in this period." />
            </Panel>

            <Panel
              title="Needs attention"
              description="Anything waiting for a person rather than a rule."
              className="span-6"
            >
              {data.under_review === 0 && (totals?.open_fraud_events ?? 0) === 0 ? (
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
                </div>
              )}
            </Panel>

            <Panel
              title="Recent payments"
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
                <ul className="record-list">
                  {recent.data.transactions.map((item) => (
                    <li className="record" key={item.id}>
                      <div className="record-top">
                        <span className="record-title">
                          {formatBDT(item.amount_paisa)} · <ProviderLabel provider={item.provider} />
                        </span>
                        <Badge tone={stateTone(item.state)}>{stateLabel(item.state)}</Badge>
                      </div>
                      <p className="record-meta">
                        <span className="mono">{item.trx_id}</span> · {formatSince(item.created_at)}
                      </p>
                    </li>
                  ))}
                </ul>
              )}
            </Panel>

            <Panel
              title="Monitoring"
              description="Whether the phone that reads payments is connected."
              className="span-4"
            >
              {devices.error ? <ErrorLine message={devices.error} /> : null}
              {!devices.data ? (
                <Loading label="Loading devices" />
              ) : devices.data.devices.length === 0 ? (
                <EmptyState title="No phone is paired yet.">
                  <a href="#pair-phone">Pair the phone</a> that receives your payment messages before Paylix
                  can verify anything.
                </EmptyState>
              ) : (
                <ul className="record-list">
                  {devices.data.devices.map((device) => (
                    <li className="record" key={device.id}>
                      <div className="record-top">
                        <span className="record-title">{device.name}</span>
                        <Badge
                          tone={device.revoked_at ? "rejected" : device.paused_at ? "review" : device.monitoring_enabled ? "verified" : "pending"}
                        >
                          {device.revoked_at
                            ? "Revoked"
                            : device.paused_at
                              ? "Paused"
                              : device.monitoring_enabled
                                ? "Monitoring"
                                : "Monitoring off"}
                        </Badge>
                      </div>
                      <p className="record-meta">
                        Last sync {formatSince(device.last_seen_at)} · config v{device.config_version}
                      </p>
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