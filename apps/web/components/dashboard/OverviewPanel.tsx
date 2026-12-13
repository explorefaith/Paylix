"use client";

import { useApi } from "@/lib/useApi";
import { formatBDT, formatSince, monitorStatusLabel, monitorStatusTone } from "@/lib/format";
import type { DashboardSummary, Device } from "@/lib/types";
import { Badge, EmptyState, ErrorLine, Loading, Notice, Panel, StatTile } from "@/components/ui/Primitives";

/**
 * Payment activity. Every number is a live aggregate over this account's rows:
 * transactions, evidence, orders and fraud events. Nothing is estimated and
 * nothing is hardcoded.
 */
export function OverviewPanel() {
  const summary = useApi<{ summary: DashboardSummary }>("/v1/dashboard/summary", "Could not load payment activity.");
  const devices = useApi<{ devices: Device[] }>("/v1/devices", "Could not load devices.");

  if (summary.error) return <ErrorLine message={summary.error} />;
  if (!summary.data) return <Loading label="Loading payment activity" />;

  const activity = summary.data.summary;
  const deviceList = devices.data?.devices ?? [];
  const monitoring = activity.device_monitoring_status;

  return (
    <div className="stack">
      <Panel
        title="Monitoring"
        description="Whether the phone that reads your payment messages is connected and switched on."
        actions={<Badge tone={monitorStatusTone(monitoring)}>{monitorStatusLabel(monitoring)}</Badge>}
      >
        {deviceList.length === 0 ? (
          <Notice tone="warn">
            <strong>No phone is paired yet.</strong> Pair the phone that receives your payment messages before Paylix
            can verify anything.
          </Notice>
        ) : (
          <Notice tone={monitoring === "monitoring" ? "info" : "warn"}>
            <strong>{deviceList.length === 1 ? deviceList[0].name : `${deviceList.length} phones`}</strong>
            {` · last sync ${formatSince(activity.last_device_sync_at)} · ${activity.trusted_senders_active} trusted sender(s) active`}
            {monitoring === "monitoring_off" ? " · monitoring is switched off on the phone." : ""}
            {monitoring === "never_synced" ? " · the phone has not synced yet." : ""}
          </Notice>
        )}
      </Panel>

      <Panel
        title="Payment activity"
        description="Counts and totals for this account, taken from the payment records themselves."
      >
        <div className="stat-grid">
          <StatTile label="Total transactions" value={activity.total_transactions} />
          <StatTile
            label="Verified payments"
            value={activity.verified_payments}
            tone="verified"
            note={`${formatBDT(activity.verified_amount_paisa)} in total`}
          />
          <StatTile label="Pending payments" value={activity.pending_payments} tone="pending" note="Waiting for a match" />
          <StatTile label="Rejected transactions" value={activity.rejected_transactions} tone="rejected" />
          <StatTile
            label="Suspicious transactions"
            value={activity.suspicious_transactions}
            tone="fraud"
            note="Flagged by the monitoring checks"
          />
          <StatTile label="Under review" value={activity.under_review} tone="review" note="Needs your decision" />
        </div>
      </Panel>

      <Panel title="Verification controls" description="What the monitoring side is checking and holding back.">
        <div className="stat-grid">
          <StatTile label="Trusted senders" value={activity.trusted_senders} note={`${activity.trusted_senders_active} active`} />
          <StatTile label="Paired phones" value={activity.devices} note={`${activity.devices_monitoring} monitoring`} />
          <StatTile label="Messages recorded" value={activity.sms_evidence_total} note="Evidence rows kept for review" />
          <StatTile
            label="Rejected sender messages"
            value={activity.sender_rejected_evidence}
            tone="rejected"
            note="Text is not stored for these"
          />
          <StatTile
            label="Unreadable messages"
            value={activity.unparsed_evidence}
            tone="pending"
            note="Kept for review, never verified"
          />
          <StatTile
            label="Open fraud events"
            value={activity.open_fraud_events}
            tone="fraud"
            note={`${activity.restricted_identifiers} restricted payer(s)`}
          />
        </div>
      </Panel>

      <Panel title="Orders" description="Order intents this account has been asked to verify.">
        <div className="stat-grid">
          <StatTile label="Verified orders" value={activity.verified_orders} tone="verified" />
          <StatTile label="Pending orders" value={activity.pending_order_count} tone="pending" />
          <StatTile label="Rejected orders" value={activity.rejected_order_count} tone="rejected" />
        </div>
        {activity.total_transactions === 0 ? (
          <EmptyState title="No payment has arrived yet.">
            Once the paired phone forwards a payment message from a trusted sender, it appears here.
          </EmptyState>
        ) : null}
      </Panel>
    </div>
  );
}
