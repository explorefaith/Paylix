"use client";

import { useState } from "react";
import { formatBDT, formatSince, providerName, stateLabel, stateTone } from "@/lib/format";
import { useApi } from "@/lib/useApi";
import type {
  APIKeySummary,
  BreakdownRow,
  DashboardMetrics,
  DashboardSummary,
  Device,
  PaymentTransaction,
  WebhookSettings,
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
  const keys = useApi<{ api_keys: APIKeySummary[] }>("/v1/api-keys", "Could not load your API keys.");
  const webhook = useApi<{ webhook: WebhookSettings | null }>(
    "/v1/webhook",
    "Could not load the webhook.",
  );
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

  const checklist = [
    {
      label: "Pair the phone that receives payments",
      done: (totals?.devices ?? 0) > 0,
      href: "#devices",
      action: "Pair a phone",
    },
    {
      label: "Choose trusted senders on the phone",
      done: (totals?.trusted_senders_active ?? 0) > 0,
      href: "#devices",
      action: "See senders",
    },
    {
      label: "Create an API key for your checkout",
      done: (keys.data?.api_keys.length ?? 0) > 0,
      href: "#keys",
      action: "Create a key",
    },
    {
      label: "Save a webhook to hear about matches",
      done: Boolean(webhook.data?.webhook),
      href: "#webhook",
      action: "Set up the webhook",
    },
  ];
  const remaining = checklist.filter((item) => !item.done).length;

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
          <div className="stat-grid">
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

          <Panel
            title="Verified volume"
            description="What was confirmed each day in this period."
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

          <div className="split-2">
            <Panel title="Payment states" description="Where the payments in this period ended up.">
              <StackedBar segments={stateSegments} />
            </Panel>
            <Panel title="By provider" description="Verified payments per provider.">
              <BarList items={providerRows} emptyLabel="No payment arrived in this period." />
            </Panel>
          </div>

          <Panel
            title="Needs attention"
            description="Anything waiting for a person rather than a rule."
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

          {remaining > 0 ? (
            <Panel
              title="Set up Paylix"
              description={`${checklist.length - remaining} of ${checklist.length} done. Each step makes verification more useful.`}
            >
              <ul className="setup-list">
                {checklist.map((item) => (
                  <li key={item.label} data-done={item.done}>
                    <span className="setup-mark" aria-hidden="true">
                      {item.done ? "✓" : "•"}
                    </span>
                    <span>{item.label}</span>
                    {item.done ? (
                      <span className="muted-line">Done</span>
                    ) : (
                      <a href={item.href}>{item.action}</a>
                    )}
                  </li>
                ))}
              </ul>
            </Panel>
          ) : null}

          <Panel
            title="Recent payments"
            description="The newest messages the phone forwarded."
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
                        {formatBDT(item.amount_paisa)} · {providerName(item.provider)}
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

          <Panel title="Monitoring" description="Whether the phone that reads payments is connected.">
            {devices.error ? <ErrorLine message={devices.error} /> : null}
            {!devices.data ? (
              <Loading label="Loading devices" />
            ) : devices.data.devices.length === 0 ? (
              <EmptyState title="No phone is paired yet.">
                <a href="#devices">Pair the phone</a> that receives your payment messages before Paylix
                can verify anything.
              </EmptyState>
            ) : (
              <ul className="record-list">
                {devices.data.devices.map((device) => (
                  <li className="record" key={device.id}>
                    <div className="record-top">
                      <span className="record-title">{device.name}</span>
                      <Badge tone={device.monitoring_enabled ? "verified" : "pending"}>
                        {device.monitoring_enabled ? "Monitoring" : "Paused"}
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
        </>
      )}
    </div>
  );
}