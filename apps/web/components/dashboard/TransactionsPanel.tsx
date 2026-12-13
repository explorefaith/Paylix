"use client";

import { useState } from "react";

import { useApi } from "@/lib/useApi";
import {
  confidenceLabel,
  formatBDT,
  formatDate,
  fraudReason,
  providerName,
  riskLabel,
  stateLabel,
  stateTone,
} from "@/lib/format";
import type { FraudEvent, PaymentOrder, PaymentTransaction, SmsEvidence } from "@/lib/types";
import {
  Badge,
  Dialog,
  EmptyState,
  ErrorLine,
  FilterBar,
  FilterChip,
  KeyValueList,
  Loading,
  Panel,
  RiskMeter,
} from "@/components/ui/Primitives";

type Detail = {
  transaction: PaymentTransaction;
  evidence: SmsEvidence[];
  orders: PaymentOrder[];
  fraud_events: FraudEvent[];
};

const filters: { id: string; label: string }[] = [
  { id: "", label: "All" },
  { id: "VERIFIED", label: "Verified" },
  { id: "SMS_RECEIVED", label: "Received" },
  { id: "UNDER_REVIEW", label: "Under review" },
  { id: "REJECTED", label: "Rejected" },
  { id: "FRAUD_SUSPECTED", label: "Fraud suspected" },
];

/** The payment ledger, with the full validation history behind each row. */
export function TransactionsPanel() {
  const [state, setState] = useState("");
  const [openId, setOpenId] = useState<string | null>(null);
  const list = useApi<{ transactions: PaymentTransaction[] }>(
    `/v1/transactions?limit=100${state ? `&state=${state}` : ""}`,
    "Could not load transactions.",
  );
  const detail = useApi<Detail>(openId ? `/v1/transactions/${openId}` : "", "Could not load the transaction.");

  const transactions = list.data?.transactions ?? [];

  return (
    <div className="stack">
      <Panel
        title="Payment ledger"
        description="Every payment message the phone forwarded, with the state the server decided and the risk it found."
        actions={
          <button type="button" className="button-quiet button-small" onClick={list.reload}>
            Refresh
          </button>
        }
      >
        <FilterBar>
          {filters.map((filter) => (
            <FilterChip key={filter.id || "all"} active={state === filter.id} onClick={() => setState(filter.id)}>
              {filter.label}
            </FilterChip>
          ))}
        </FilterBar>

        {list.error ? <ErrorLine message={list.error} /> : null}
        {!list.data ? (
          <Loading label="Loading transactions" />
        ) : transactions.length === 0 ? (
          <EmptyState title={state ? "No payment in this state." : "No payment has arrived yet."}>
            {state
              ? "Choose another state to see the rest of the ledger."
              : "Once the paired phone forwards a payment message from a trusted sender, it appears here."}
          </EmptyState>
        ) : (
          <div className="data-list" role="list">
            {transactions.map((item) => (
              <article className="transaction-row" role="listitem" key={item.id}>
                <div>
                  <p className="amount">{formatBDT(item.amount_paisa)}</p>
                  <p className="data-meta">{providerName(item.provider)}</p>
                </div>
                <div>
                  <p className="mono">{item.trx_id}</p>
                  <p className="data-meta">
                    {item.sender_number}
                    {item.reference ? ` · ${item.reference}` : ""}
                  </p>
                </div>
                <div className="data-meta">
                  <p>{formatDate(item.occurred_at)}</p>
                  <RiskMeter level={item.risk_level} score={item.risk_score} label={riskLabel(item.risk_level)} />
                </div>
                <div className="data-actions">
                  <Badge tone={stateTone(item.state)}>{stateLabel(item.state)}</Badge>
                  <button type="button" className="text-button" onClick={() => setOpenId(item.id)}>
                    Details
                  </button>
                </div>
              </article>
            ))}
          </div>
        )}
      </Panel>

      <Dialog
        open={openId !== null}
        title="Transaction detail"
        onClose={() => setOpenId(null)}
        actions={
          <button type="button" className="button-secondary" onClick={() => setOpenId(null)}>
            Close
          </button>
        }
      >
        {detail.error ? <ErrorLine message={detail.error} /> : null}
        {!detail.data ? <Loading label="Loading transaction detail" /> : <TransactionDetail detail={detail.data} />}
      </Dialog>
    </div>
  );
}

function TransactionDetail({ detail }: { detail: Detail }) {
  const { transaction, evidence, orders, fraud_events: events } = detail;
  // The claim on the transaction and the order that points at it are the same
  // fact recorded from two sides; show whichever side has it rather than
  // contradicting the order list below.
  const associatedOrder =
    transaction.claimed_order_id ?? orders.find((order) => order.matched_transaction_id)?.order_id ?? "";
  return (
    <div className="stack">
      <div className="detail-header">
        <div>
          <p className="detail-amount">{formatBDT(transaction.amount_paisa)}</p>
          <p className="data-meta">Transaction {transaction.id}</p>
        </div>
        <div className="stack-tight">
          <Badge tone={stateTone(transaction.state)}>{stateLabel(transaction.state)}</Badge>
          <RiskMeter
            level={transaction.risk_level}
            score={transaction.risk_score}
            label={riskLabel(transaction.risk_level)}
          />
        </div>
      </div>

      <KeyValueList
        items={[
          { label: "Provider", value: providerName(transaction.provider) },
          { label: "Transaction ID", value: <span className="mono">{transaction.trx_id}</span> },
          { label: "Payer number", value: transaction.sender_number },
          { label: "Reference", value: transaction.reference || "Not given" },
          { label: "Received", value: formatDate(transaction.occurred_at) },
          { label: "Recorded", value: formatDate(transaction.created_at) },
          { label: "Associated order", value: associatedOrder || "No order has claimed it" },
          { label: "Confidence", value: confidenceLabel(transaction.confidence) },
          ...(transaction.fingerprint
            ? [{ label: "Fingerprint", value: <span className="mono">{transaction.fingerprint.slice(0, 24)}…</span> }]
            : []),
          ...(transaction.review_verification_ref
            ? [{ label: "Review reference", value: transaction.review_verification_ref }]
            : []),
          ...(transaction.review_note ? [{ label: "Review note", value: transaction.review_note }] : []),
        ]}
      />

      <section>
        <h3>Validation history</h3>
        <ol className="timeline">
          {evidence.length === 0 ? (
            <li>
              <div className="timeline-body">
                <p className="record-reason">No message evidence is attached to this transaction.</p>
              </div>
            </li>
          ) : (
            evidence.map((item) => (
              <li key={item.id} data-active={item.state === transaction.state}>
                <div className="timeline-body">
                  <strong>{stateLabel(item.state)}</strong>
                  <p className="record-reason">{evidenceReason(item)}</p>
                  <p className="data-meta">
                    {formatDate(item.received_at)} · sender {item.sender_trusted ? "trusted" : "not trusted"} ·{" "}
                    {item.device_signature_verified ? "device signature verified" : "device signature not verified"}
                  </p>
                </div>
              </li>
            ))
          )}
        </ol>
      </section>

      {orders.length > 0 ? (
        <section>
          <h3>Orders</h3>
          <div className="data-list">
            {orders.map((order) => (
              <div className="data-row" key={order.id}>
                <div>
                  <strong>{order.order_id}</strong>
                  <p className="data-meta">
                    {order.expected_amount_paisa
                      ? `Expected ${formatBDT(order.expected_amount_paisa)}`
                      : "No expected amount"}
                  </p>
                </div>
                <div className="data-meta">
                  <p>Updated {formatDate(order.updated_at)}</p>
                  {order.reviewed_at ? <p>Reviewed {formatDate(order.reviewed_at)}</p> : null}
                </div>
                <div className="data-actions">
                  <Badge tone={stateTone(order.state)}>{stateLabel(order.state)}</Badge>
                </div>
              </div>
            ))}
          </div>
        </section>
      ) : null}

      {events.length > 0 ? (
        <section>
          <h3>Fraud events</h3>
          <div className="stack-tight">
            {events.map((event) => (
              <p className="record-reason" key={event.id}>
                <Badge tone={event.severity === "critical" || event.severity === "high" ? "fraud" : "review"}>
                  {event.severity}
                </Badge>{" "}
                {fraudReason(event.detail) || "A suspicious condition was recorded."}
              </p>
            ))}
          </div>
        </section>
      ) : null}
    </div>
  );
}

function evidenceReason(item: SmsEvidence) {
  if (item.parse_status === "rejected") {
    return item.rejection_reason || "The sender was refused and the text was not kept.";
  }
  if (item.parse_status === "unparsed") {
    return item.rejection_reason || "The message could not be read as a complete payment.";
  }
  return `Read as a ${providerName(item.provider)} payment from ${item.sender_address} on configuration version ${item.config_version}.`;
}
