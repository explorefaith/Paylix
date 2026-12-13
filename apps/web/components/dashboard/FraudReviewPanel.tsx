"use client";

import { useState } from "react";

import { api } from "@/lib/api";
import { useApi } from "@/lib/useApi";
import {
  formatBDT,
  formatDate,
  fraudKindLabel,
  fraudReason,
  providerName,
  riskLabel,
  stateLabel,
  stateTone,
} from "@/lib/format";
import type { DashboardSummary, FraudEvent, PaymentOrder, RestrictedIdentifier, SmsEvidence } from "@/lib/types";
import {
  Badge,
  Dialog,
  EmptyState,
  ErrorLine,
  FilterBar,
  FilterChip,
  KeyValueList,
  Loading,
  Notice,
  Panel,
  RiskMeter,
  StatTile,
  Toast,
} from "@/components/ui/Primitives";

type Tab = "events" | "review" | "evidence" | "identifiers";

/**
 * Fraud review.
 *
 * Everything suspicious is listed with the reason it was recorded, so the
 * merchant can decide. A payment can only become verified here through an
 * explicit review that carries an independent verification reference: the
 * merchant's word alone is never treated as proof of payment.
 */
export function FraudReviewPanel() {
  const [tab, setTab] = useState<Tab>("events");
  // The reviewer's first question is "how much is waiting for me", so the
  // workload is answered above the tabs rather than by opening each one.
  const summary = useApi<{ summary: DashboardSummary }>("/v1/dashboard/summary", "Could not load the risk summary.");
  const totals = summary.data?.summary;

  const counts: Record<Tab, number> = {
    events: Number(totals?.open_fraud_events ?? 0),
    review: Number(totals?.under_review ?? 0),
    evidence: Number(totals?.unparsed_evidence ?? 0),
    identifiers: Number(totals?.restricted_identifiers ?? 0),
  };

  return (
    <div className="stack">
      <div className="stat-grid">
        <StatTile
          label="Open events"
          value={counts.events}
          note="Each one records why a payment was held back"
          tone="review"
        />
        <StatTile
          label="Orders under review"
          value={counts.review}
          note="A payment is waiting for your decision"
          tone="review"
        />
        <StatTile
          label="Restricted payers"
          value={counts.identifiers}
          note="Blocked until you lift the restriction"
          tone="fraud"
        />
        <StatTile
          label="Unreadable messages"
          value={counts.evidence}
          note="Kept as evidence, never verified"
          tone="pending"
        />
      </div>

      <FilterBar>
        <FilterChip active={tab === "events"} onClick={() => setTab("events")}>
          Suspicious events {counts.events}
        </FilterChip>
        <FilterChip active={tab === "review"} onClick={() => setTab("review")}>
          Orders under review {counts.review}
        </FilterChip>
        <FilterChip active={tab === "evidence"} onClick={() => setTab("evidence")}>
          Message evidence {counts.evidence}
        </FilterChip>
        <FilterChip active={tab === "identifiers"} onClick={() => setTab("identifiers")}>
          Restricted payers {counts.identifiers}
        </FilterChip>
      </FilterBar>
      {tab === "events" ? <EventsSection /> : null}
      {tab === "review" ? <ReviewSection /> : null}
      {tab === "evidence" ? <EvidenceSection /> : null}
      {tab === "identifiers" ? <IdentifiersSection /> : null}
    </div>
  );
}

function EventsSection() {
  const events = useApi<{ fraud_events: FraudEvent[] }>("/v1/fraud/events?limit=100", "Could not load fraud events.");
  const list = events.data?.fraud_events ?? [];

  return (
    <Panel
      title="Suspicious events"
      description="Untrusted senders, duplicates, mismatches and unusual patterns, each with the reason it was recorded."
      actions={
        <button type="button" className="button-quiet button-small" onClick={events.reload}>
          Refresh
        </button>
      }
    >
      {events.error ? <ErrorLine message={events.error} /> : null}
      {!events.data ? (
        <Loading label="Loading fraud events" />
      ) : list.length === 0 ? (
        <EmptyState title="Nothing suspicious has been recorded.">
          A payment message from an untrusted sender, a reused transaction ID or a mismatch would appear here.
        </EmptyState>
      ) : (
        <ul className="record-list">
          {list.map((event) => (
            <li className="record" key={event.id} data-severity={event.severity}>
              <div className="record-top">
                <div>
                  <p className="record-title">{fraudKindLabel(event.kind)}</p>
                  <p className="record-reason">{fraudReason(event.detail) || "A suspicious condition was recorded."}</p>
                </div>
                <div className="record-actions">
                  <Badge tone={event.severity === "critical" || event.severity === "high" ? "fraud" : "review"}>
                    {riskLabel(event.severity)}
                  </Badge>
                  <Badge tone="neutral">{event.state}</Badge>
                </div>
              </div>
              <div className="record-meta">
                <span>Recorded {formatDate(event.created_at)}</span>
                <span>Confidence: {event.confidence}</span>
                {event.provider ? <span>{providerName(event.provider)}</span> : null}
                {event.identifier_masked ? <span>Payer {event.identifier_masked}</span> : null}
                {event.order_id ? <span>Order {event.order_id}</span> : null}
                <RiskMeter level={event.severity} score={event.risk_score} label={riskLabel(event.severity)} />
              </div>
              {event.state === "open" ? <ResolveActions event={event} onDone={events.reload} /> : null}
            </li>
          ))}
        </ul>
      )}
    </Panel>
  );
}

function ResolveActions({ event, onDone }: { event: FraudEvent; onDone: () => void }) {
  const [busy, setBusy] = useState(false);
  const [note, setNote] = useState("");
  const [error, setError] = useState("");

  async function resolve(state: "resolved" | "dismissed") {
    setBusy(true);
    setError("");
    try {
      await api(`/v1/fraud/events/${event.id}/resolve`, { method: "POST", body: { state, note } });
      onDone();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not update the event.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="stack-tight">
      <div className="record-actions">
        <label className="field-group" style={{ flex: "1 1 240px" }}>
          <span className="data-meta">Note</span>
          <input value={note} onChange={(event_) => setNote(event_.target.value)} maxLength={300} />
        </label>
        <button type="button" className="button-quiet button-small" disabled={busy} onClick={() => resolve("resolved")}>
          Mark handled
        </button>
        <button type="button" className="button-quiet button-small" disabled={busy} onClick={() => resolve("dismissed")}>
          Dismiss
        </button>
      </div>
      {error ? <ErrorLine message={error} /> : null}
    </div>
  );
}

function ReviewSection() {
  const orders = useApi<{ orders: PaymentOrder[] }>("/v1/orders?state=UNDER_REVIEW", "Could not load orders.");
  const [target, setTarget] = useState<PaymentOrder | null>(null);
  const list = orders.data?.orders ?? [];

  return (
    <>
      <Panel
        title="Orders under review"
        description="These payments can only be approved by an explicit review, and only with an independent verification reference."
        actions={
          <button type="button" className="button-quiet button-small" onClick={orders.reload}>
            Refresh
          </button>
        }
      >
        <Notice tone="warn">
          <strong>Approving is not a rubber stamp.</strong> You must supply an independent reference, such as the
          provider statement or the reference the customer gave. Without it the payment stays under review.
        </Notice>
        {orders.error ? <ErrorLine message={orders.error} /> : null}
        {!orders.data ? (
          <Loading label="Loading orders" />
        ) : list.length === 0 ? (
          <EmptyState title="No order needs your decision." />
        ) : (
          <ul className="record-list">
            {list.map((order) => (
              <li className="record" key={order.id} data-severity={order.risk_level}>
                <div className="record-top">
                  <div>
                    <p className="record-title">{order.order_id}</p>
                    <p className="record-reason">
                      {order.expected_amount_paisa
                        ? `Expected ${formatBDT(order.expected_amount_paisa)}`
                        : "No expected amount was given"}
                      {order.review_note ? ` · ${order.review_note}` : ""}
                    </p>
                  </div>
                  <div className="record-actions">
                    <Badge tone={stateTone(order.state)}>{stateLabel(order.state)}</Badge>
                    <button type="button" className="button button-small" onClick={() => setTarget(order)}>
                      Review
                    </button>
                  </div>
                </div>
                <div className="record-meta">
                  <span>Updated {formatDate(order.updated_at)}</span>
                  <RiskMeter level={order.risk_level} score={order.risk_score} label={riskLabel(order.risk_level)} />
                </div>
              </li>
            ))}
          </ul>
        )}
      </Panel>
      <ReviewDialog order={target} onClose={() => setTarget(null)} onDone={orders.reload} />
    </>
  );
}

function ReviewDialog({
  order,
  onClose,
  onDone,
}: {
  order: PaymentOrder | null;
  onClose: () => void;
  onDone: () => void;
}) {
  const [decision, setDecision] = useState<"approve" | "reject">("approve");
  const [reference, setReference] = useState("");
  const [note, setNote] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [toast, setToast] = useState("");

  async function submit() {
    if (!order) return;
    setBusy(true);
    setError("");
    try {
      await api(`/v1/orders/${encodeURIComponent(order.order_id)}/review`, {
        method: "POST",
        body: { decision, note, verification_reference: reference },
      });
      setToast(decision === "approve" ? "The payment was approved and verified." : "The payment was rejected.");
      onDone();
      onClose();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not save the review.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      <Dialog
        open={order !== null}
        title={`Review ${order?.order_id ?? ""}`}
        onClose={onClose}
        actions={
          <>
            <button type="button" className="button-secondary" onClick={onClose} disabled={busy}>
              Cancel
            </button>
            <button type="button" className="button" onClick={submit} disabled={busy}>
              {busy ? "Saving..." : decision === "approve" ? "Approve and verify" : "Reject the payment"}
            </button>
          </>
        }
      >
        {order ? (
          <KeyValueList
            items={[
              { label: "Order", value: order.order_id },
              {
                label: "Expected amount",
                value: order.expected_amount_paisa ? formatBDT(order.expected_amount_paisa) : "Not given",
              },
              { label: "State", value: stateLabel(order.state) },
              { label: "Risk", value: `${riskLabel(order.risk_level)} (${order.risk_score})` },
            ]}
          />
        ) : null}

        <div className="stack-tight">
          <span className="data-meta">Decision</span>
          <div className="actions-row">
            <FilterChip active={decision === "approve"} onClick={() => setDecision("approve")}>
              Approve and verify
            </FilterChip>
            <FilterChip active={decision === "reject"} onClick={() => setDecision("reject")}>
              Reject
            </FilterChip>
          </div>
        </div>

        {decision === "approve" ? (
          <label className="field-group">
            <span>Independent verification reference</span>
            <input
              value={reference}
              onChange={(event) => setReference(event.target.value)}
              maxLength={120}
              placeholder="Provider statement, receipt number or the customer's reference"
              required
            />
            <span className="data-meta">
              Required. It is stored with the payment so the decision can be traced later.
            </span>
          </label>
        ) : null}

        <label className="field-group">
          <span>Note (optional)</span>
          <input value={note} onChange={(event) => setNote(event.target.value)} maxLength={300} />
        </label>

        <ErrorLine message={error} />
      </Dialog>
      {toast ? <Toast message={toast} tone="success" /> : null}
    </>
  );
}

function EvidenceSection() {
  const [parseStatus, setParseStatus] = useState("rejected");
  const evidence = useApi<{ evidence: SmsEvidence[] }>(
    `/v1/evidence?parse_status=${parseStatus}&limit=100`,
    "Could not load message evidence.",
  );
  const list = evidence.data?.evidence ?? [];

  return (
    <Panel
      title="Message evidence"
      description="What the phone reported and what the server decided. Payment message text is never shown here."
    >
      <FilterBar>
        <FilterChip active={parseStatus === "rejected"} onClick={() => setParseStatus("rejected")}>
          Refused senders
        </FilterChip>
        <FilterChip active={parseStatus === "unparsed"} onClick={() => setParseStatus("unparsed")}>
          Unreadable messages
        </FilterChip>
        <FilterChip active={parseStatus === "parsed"} onClick={() => setParseStatus("parsed")}>
          Readable payments
        </FilterChip>
      </FilterBar>
      {evidence.error ? <ErrorLine message={evidence.error} /> : null}
      {!evidence.data ? (
        <Loading label="Loading evidence" />
      ) : list.length === 0 ? (
        <EmptyState title="Nothing recorded in this group." />
      ) : (
        <ul className="record-list">
          {list.map((item) => (
            <li className="record" key={item.id} data-severity={item.risk_level}>
              <div className="record-top">
                <div>
                  <p className="record-title">
                    {item.sender_address} <span className="data-meta">· {providerName(item.provider)}</span>
                  </p>
                  <p className="record-reason">{item.rejection_reason || "A payment message was recorded."}</p>
                </div>
                <div className="record-actions">
                  <Badge tone={stateTone(item.state)}>{stateLabel(item.state)}</Badge>
                  <Badge tone={item.sender_trusted ? "verified" : "rejected"}>
                    {item.sender_trusted ? "Trusted sender" : "Not trusted"}
                  </Badge>
                </div>
              </div>
              <div className="record-meta">
                <span>{formatDate(item.received_at)}</span>
                <span>Configuration version {item.config_version}</span>
                <span>{item.device_signature_verified ? "Device signature verified" : "No device signature"}</span>
                {item.payer_number ? <span>Payer {item.payer_number}</span> : null}
                <span>Kept until {formatDate(item.delete_after)}</span>
              </div>
            </li>
          ))}
        </ul>
      )}
    </Panel>
  );
}

function IdentifiersSection() {
  const [includeLifted, setIncludeLifted] = useState(false);
  const identifiers = useApi<{ restricted_identifiers: RestrictedIdentifier[] }>(
    `/v1/fraud/restricted?include_lifted=${includeLifted}&limit=100`,
    "Could not load restricted payers.",
  );
  const [target, setTarget] = useState<RestrictedIdentifier | null>(null);
  const [toast, setToast] = useState("");
  const list = identifiers.data?.restricted_identifiers ?? [];

  return (
    <>
      <Panel
        title="Restricted payers"
        description="A restricted payer cannot have a payment approved automatically. Lifting a restriction is recorded."
        actions={
          <FilterChip active={includeLifted} onClick={() => setIncludeLifted((value) => !value)}>
            {includeLifted ? "Showing lifted too" : "Show lifted too"}
          </FilterChip>
        }
      >
        <Notice>
          <strong>Only a masked number is stored.</strong> A restricted number is a signal from the message flow, not a
          proven attacker, so a lift is always possible.
        </Notice>
        {identifiers.error ? <ErrorLine message={identifiers.error} /> : null}
        {!identifiers.data ? (
          <Loading label="Loading restricted payers" />
        ) : list.length === 0 ? (
          <EmptyState title="No payer is restricted." />
        ) : (
          <ul className="record-list">
            {list.map((item) => (
              <li className="record" key={item.id} data-severity={item.severity}>
                <div className="record-top">
                  <div>
                    <p className="record-title mono">{item.value_masked}</p>
                    <p className="record-reason">{item.reason}</p>
                  </div>
                  <div className="record-actions">
                    <Badge tone={item.lifted_at ? "neutral" : "fraud"}>{item.lifted_at ? "Lifted" : "Restricted"}</Badge>
                    {item.lifted_at ? null : (
                      <button type="button" className="text-button" onClick={() => setTarget(item)}>
                        Lift the restriction
                      </button>
                    )}
                  </div>
                </div>
                <div className="record-meta">
                  <span>Restricted {formatDate(item.created_at)}</span>
                  <span>{riskLabel(item.severity)}</span>
                  {item.lifted_at ? <span>Lifted {formatDate(item.lifted_at)} by {item.lifted_by ?? "a user"}</span> : null}
                </div>
              </li>
            ))}
          </ul>
        )}
      </Panel>
      <LiftDialog
        identifier={target}
        onClose={() => setTarget(null)}
        onDone={() => {
          setToast("The restriction was lifted.");
          identifiers.reload();
        }}
      />
      {toast ? <Toast message={toast} tone="success" /> : null}
    </>
  );
}

function LiftDialog({
  identifier,
  onClose,
  onDone,
}: {
  identifier: RestrictedIdentifier | null;
  onClose: () => void;
  onDone: () => void;
}) {
  const [note, setNote] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  async function lift() {
    if (!identifier) return;
    setBusy(true);
    setError("");
    try {
      await api(`/v1/fraud/restricted/${identifier.id}/lift`, { method: "POST", body: { note } });
      onDone();
      onClose();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not lift the restriction.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <Dialog
      open={identifier !== null}
      title="Lift the restriction"
      onClose={onClose}
      actions={
        <>
          <button type="button" className="button-secondary" onClick={onClose} disabled={busy}>
            Cancel
          </button>
          <button type="button" className="button" onClick={lift} disabled={busy}>
            {busy ? "Lifting..." : "Lift the restriction"}
          </button>
        </>
      }
    >
      <p>
        {identifier?.value_masked} will be able to have payments approved automatically again. Your name and the note
        below are recorded in the audit trail.
      </p>
      <label className="field-group">
        <span>Reason for lifting</span>
        <input value={note} onChange={(event) => setNote(event.target.value)} maxLength={300} />
      </label>
      <ErrorLine message={error} />
    </Dialog>
  );
}
