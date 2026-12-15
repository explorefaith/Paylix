"use client";

import { useEffect, useMemo, useState } from "react";
import {
  confidenceLabel,
  formatBDT,
  formatDate,
  formatSince,
  fraudKindLabel,
  fraudReason,
  providerName,
  riskLabel,
  riskTone,
  stateLabel,
  stateTone,
} from "@/lib/format";
import { api } from "@/lib/api";
import { useApi } from "@/lib/useApi";
import type {
  FraudEvent,
  ListPagination,
  PaymentOrder,
  PaymentTransaction,
  Refund,
  SmsEvidence,
} from "@/lib/types";
import { ProviderLabel } from "@/components/ui/ProviderLogo";
import { CircleCheck, CircleX, Download, Eye } from "lucide-react";
import {
  Badge,
  Button,
  CopyButton,
  Drawer,
  EmptyState,
  ErrorLine,
  Field,
  FilterBar,
  FilterChip,
  Input,
  KeyValueList,
  Loading,
  Notice,
  Pagination,
  RiskMeter,
  Select,
  Table,
  Toolbar,
} from "@/components/ui/Primitives";

const STATES = [
  { id: "", label: "All" },
  { id: "VERIFIED", label: "Verified" },
  { id: "SMS_RECEIVED", label: "Received" },
  { id: "UNDER_REVIEW", label: "Under review" },
  { id: "REJECTED", label: "Rejected" },
  { id: "FRAUD_SUSPECTED", label: "Suspected" },
] as const;

const PROVIDERS = [
  { id: "", label: "All providers" },
  { id: "bkash", label: "bKash" },
  { id: "nagad", label: "Nagad" },
  { id: "rocket", label: "Rocket" },
] as const;

const PAGE_SIZE = 25;

export function PaymentsPanel({ role }: { role: string }) {
  const [search, setSearch] = useState("");
  const [queryText, setQueryText] = useState("");
  const [state, setState] = useState("");
  const [provider, setProvider] = useState("");
  const [from, setFrom] = useState("");
  const [to, setTo] = useState("");
  const [sort, setSort] = useState<"newest" | "oldest">("newest");
  const [minAmount, setMinAmount] = useState("");
  const [maxAmount, setMaxAmount] = useState("");
  const [checked, setChecked] = useState<Set<string>>(new Set());
  const [cursors, setCursors] = useState<string[]>([]);
  const [selected, setSelected] = useState<string | null>(null);

  // Debounce the search box and restart paging from the first page.
  useEffect(() => {
    const id = window.setTimeout(() => {
      setQueryText(search.trim());
      setCursors([]);
    }, 300);
    return () => window.clearTimeout(id);
  }, [search]);

  const query = useMemo(() => {
    const params = new URLSearchParams({ limit: String(PAGE_SIZE) });
    if (queryText) params.set("q", queryText);
    if (state) params.set("state", state);
    if (provider) params.set("provider", provider);
    if (from) params.set("from", from);
    if (to) params.set("to", to);
    if (sort !== "newest") params.set("sort", sort);
    const cursor = cursors[cursors.length - 1];
    if (cursor) params.set("cursor", cursor);
    return params.toString();
  }, [queryText, state, provider, from, to, sort, cursors]);

  const list = useApi<{ transactions: PaymentTransaction[]; pagination: ListPagination }>(
    `/v1/transactions?${query}`,
    "Could not load the payment ledger.",
  );

  // The export follows the same filters, but always starts at the first row.
  const exportQuery = useMemo(() => {
    const params = new URLSearchParams();
    if (queryText) params.set("q", queryText);
    if (state) params.set("state", state);
    if (provider) params.set("provider", provider);
    if (from) params.set("from", from);
    if (to) params.set("to", to);
    return params.toString();
  }, [queryText, state, provider, from, to]);

  const rows = useMemo(() => {
    const allRows = list.data?.transactions ?? [];
    const min = Number(minAmount) * 100;
    const max = Number(maxAmount) * 100;
    return allRows.filter((item) => {
      if (minAmount && Number.isFinite(min) && min > 0 && item.amount_paisa < min) return false;
      if (maxAmount && Number.isFinite(max) && max > 0 && item.amount_paisa > max) return false;
      return true;
    });
  }, [list.data, minAmount, maxAmount]);
  const meta = list.data?.pagination;
  const allChecked = rows.length > 0 && rows.every((item) => checked.has(item.id));

  function toggleRow(id: string) {
    setChecked((current) => {
      const next = new Set(current);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }

  function toggleAll() {
    setChecked((current) => {
      if (allChecked) return new Set();
      const next = new Set(current);
      rows.forEach((item) => next.add(item.id));
      return next;
    });
  }

  function resetCursors() {
    setCursors([]);
  }

  return (
    <div className="stack">
      <Toolbar>
        <Field label="Search">
          <Input
            value={search}
            onChange={(event) => setSearch(event.target.value)}
            placeholder="TrxID, reference or payer"
            aria-label="Search transactions"
          />
        </Field>
        <Field label="Provider">
          <Select
            value={provider}
            onChange={(event) => {
              setProvider(event.target.value);
              resetCursors();
            }}
            aria-label="Filter by provider"
          >
            {PROVIDERS.map((option) => (
              <option key={option.id} value={option.id}>
                {option.label}
              </option>
            ))}
          </Select>
        </Field>
        <Field label="From">
          <Input
            type="date"
            value={from}
            onChange={(event) => {
              setFrom(event.target.value);
              resetCursors();
            }}
            aria-label="From date"
          />
        </Field>
        <Field label="To">
          <Input
            type="date"
            value={to}
            onChange={(event) => {
              setTo(event.target.value);
              resetCursors();
            }}
            aria-label="To date"
          />
        </Field>
        <Field label="Min amount (BDT)">
          <Input
            type="number"
            min="0"
            step="0.01"
            value={minAmount}
            onChange={(event) => setMinAmount(event.target.value)}
            placeholder="0"
          />
        </Field>
        <Field label="Max amount (BDT)">
          <Input
            type="number"
            min="0"
            step="0.01"
            value={maxAmount}
            onChange={(event) => setMaxAmount(event.target.value)}
            placeholder="Any"
          />
        </Field>
        <Button
          variant="secondary"
          size="sm"
          onClick={() => {
            setSort(sort === "newest" ? "oldest" : "newest");
            resetCursors();
          }}
        >
          {sort === "newest" ? "Newest first" : "Oldest first"}
        </Button>
        <a className="button button-secondary button-small" href={`/backend/v1/transactions/export.csv?${exportQuery}`}>
          <Download size={16} aria-hidden="true" />
          Export CSV
        </a>
      </Toolbar>

      <FilterBar>
        {STATES.map((option) => (
          <FilterChip
            key={option.id}
            active={state === option.id}
            onClick={() => {
              setState(option.id);
              resetCursors();
            }}
          >
            {option.label}
          </FilterChip>
        ))}
      </FilterBar>
      {checked.size > 0 ? (
        <div className="actions-row" style={{ marginBottom: 12, fontSize: "0.8125rem", color: "var(--text-secondary)" }}>
          <span>{checked.size} selected</span>
          <button type="button" className="text-button" onClick={() => setChecked(new Set())}>
            Clear selection
          </button>
        </div>
      ) : null}

      <ErrorLine message={list.error} />
      {!list.data ? (
        <Loading label="Loading transactions" />
      ) : rows.length === 0 ? (
        <EmptyState title="No transaction matches these filters.">
          Clear the search or widen the date or amount range to see more.
        </EmptyState>
      ) : (
        <>
          <Table label="Transactions">
            <thead>
              <tr>
                <th style={{ width: 36 }}>
                  <input
                    type="checkbox"
                    className="tx-checkbox"
                    checked={allChecked}
                    onChange={toggleAll}
                    aria-label="Select all transactions on this page"
                  />
                </th>
                <th>Transaction ID</th>
                <th>Provider</th>
                <th>Sender</th>
                <th className="numeric">Amount</th>
                <th>Reference</th>
                <th>Received at</th>
                <th>Verification status</th>
                <th>Action</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((item) => (
                <tr
                  key={item.id}
                  tabIndex={0}
                  onClick={() => setSelected(item.id)}
                  onKeyDown={(event) => {
                    if (event.key === "Enter" || event.key === " ") {
                      event.preventDefault();
                      setSelected(item.id);
                    }
                  }}
                >
                  <td onClick={(event) => event.stopPropagation()}>
                    <input
                      type="checkbox"
                      className="tx-checkbox"
                      checked={checked.has(item.id)}
                      onChange={() => toggleRow(item.id)}
                      aria-label={`Select transaction ${item.trx_id}`}
                    />
                  </td>
                  <td>
                    <span className="mono" title={item.trx_id}>{item.trx_id}</span>
                  </td>
                  <td><ProviderLabel provider={item.provider} /></td>
                  <td><span className="mono">{item.sender_number}</span></td>
                  <td className="numeric amount-cell">{formatBDT(item.amount_paisa)}</td>
                  <td>{item.reference || "—"}</td>
                  <td>{formatDate(item.created_at)}</td>
                  <td>
                    <Badge tone={stateTone(item.state)}>{stateLabel(item.state)}</Badge>
                    {item.refunded_paisa > 0 ? (
                      <>
                        {" "}
                        <Badge tone="neutral">Refunded</Badge>
                      </>
                    ) : null}
                  </td>
                  <td>
                    <button
                      type="button"
                      className="row-action-btn"
                      aria-label={`View details for ${item.trx_id}`}
                      title="View details"
                      onClick={(event) => {
                        event.stopPropagation();
                        setSelected(item.id);
                      }}
                    >
                      <Eye size={16} aria-hidden="true" />
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </Table>
          {meta ? (
            <Pagination
              total={meta.total}
              shown={rows.length}
              hasMore={meta.has_more}
              canPrevious={cursors.length > 0}
              onNext={() => {
                if (meta.next_cursor) setCursors([...cursors, meta.next_cursor]);
              }}
              onPrevious={() => setCursors(cursors.slice(0, -1))}
            />
          ) : null}
        </>
      )}

      <TransactionDrawer id={selected} role={role} onClose={() => setSelected(null)} onChanged={() => list.reload()} />
    </div>
  );
}

function TransactionDrawer({
  id,
  role,
  onClose,
  onChanged,
}: {
  id: string | null;
  role: string;
  onClose: () => void;
  onChanged: () => void;
}) {
  const detail = useApi<{
    transaction: PaymentTransaction;
    evidence: SmsEvidence[];
    orders: PaymentOrder[];
    fraud_events: FraudEvent[];
    refunds: Refund[];
  }>(id ? `/v1/transactions/${id}` : "", "Could not load this payment.");

  const transaction = detail.data?.transaction;
  const evidence = detail.data?.evidence ?? [];
  const orders = detail.data?.orders ?? [];
  const events = detail.data?.fraud_events ?? [];
  const refunds = detail.data?.refunds ?? [];

  return (
    <Drawer open={Boolean(id)} title="Payment detail" onClose={onClose}>
      <ErrorLine message={detail.error} />
      {!id ? null : !transaction ? (
        <Loading label="Loading the payment" />
      ) : (
        <>
          <div className="detail-header">
            <span className="detail-amount">{formatBDT(transaction.amount_paisa)}</span>
            <Badge tone={stateTone(transaction.state)}>{stateLabel(transaction.state)}</Badge>
            {transaction.refunded_paisa > 0 ? <Badge tone="neutral">Refunded</Badge> : null}
          </div>

          <KeyValueList
            items={[
              { label: "Provider", value: <ProviderLabel provider={transaction.provider} /> },
              {
                label: "TrxID",
                value: (
                  <span className="inline-copy">
                    <span className="mono">{transaction.trx_id}</span>
                    <CopyButton value={transaction.trx_id} label="Copy" />
                  </span>
                ),
              },
              { label: "Payer", value: <span className="mono">{transaction.sender_number}</span> },
              { label: "Reference", value: transaction.reference || "—" },
              { label: "Occurred", value: formatDate(transaction.occurred_at) },
              { label: "Recorded", value: formatSince(transaction.created_at) },
              { label: "Claimed order", value: transaction.claimed_order_id || "—" },
              { label: "Confidence", value: confidenceLabel(transaction.confidence) },
              {
                label: "Risk",
                value: (
                  <RiskMeter
                    level={transaction.risk_level}
                    score={transaction.risk_score}
                    label={riskLabel(transaction.risk_level)}
                  />
                ),
              },
            ]}
          />

          <VerificationChecks
            transaction={transaction}
            evidence={evidence}
            orders={orders}
            events={events}
          />

          <RefundSection
            key={transaction.id}
            transactionId={transaction.id}
            amountPaisa={transaction.amount_paisa}
            refundedPaisa={transaction.refunded_paisa}
            state={transaction.state}
            role={role}
            refunds={refunds}
            onChanged={() => {
              detail.reload();
              onChanged();
            }}
          />

          <section>
            <h3>Evidence</h3>
            {evidence.length === 0 ? (
              <p className="muted-line">No evidence row is attached.</p>
            ) : (
              <ol className="timeline">
                {evidence.map((item) => (
                  <li key={item.id}>
                    {/* The marker occupies the first grid column, so everything
                        else belongs in a single body cell. */}
                    <div className="timeline-body">
                      <div className="record-top">
                        <span className="record-title">
                          {item.parse_status} · {providerName(item.provider)}
                        </span>
                        <Badge tone={stateTone(item.state)}>{stateLabel(item.state)}</Badge>
                      </div>
                      <p className="record-meta">
                        From <span className="mono">{item.sender_address}</span> ·{" "}
                        {item.device_signature_verified ? "signature verified" : "signature not verified"} ·{" "}
                        {item.sender_trusted ? "trusted sender" : "sender not trusted"} · config v
                        {item.config_version}
                      </p>
                      {item.rejection_reason ? <p className="record-reason">{item.rejection_reason}</p> : null}
                      <p className="record-meta">Received {formatSince(item.received_at)}</p>
                    </div>
                  </li>
                ))}
              </ol>
            )}
          </section>

          {orders.length > 0 ? (
            <section>
              <h3>Orders</h3>
              <ul className="record-list">
                {orders.map((order) => (
                  <li className="record" key={order.id}>
                    <div className="record-top">
                      <span className="record-title mono">{order.order_id}</span>
                      <Badge tone={stateTone(order.state)}>{stateLabel(order.state)}</Badge>
                    </div>
                    <p className="record-meta">
                      Expected{" "}
                      {order.expected_amount_paisa === null ? "—" : formatBDT(order.expected_amount_paisa)}
                      {order.review_verification_ref ? ` · verified by ${order.review_verification_ref}` : ""}
                    </p>
                  </li>
                ))}
              </ul>
            </section>
          ) : null}

          {events.length > 0 ? (
            <section>
              <h3>Fraud events</h3>
              <ul className="record-list">
                {events.map((event) => (
                  <li className="record" key={event.id} data-severity={event.severity}>
                    <div className="record-top">
                      <span className="record-title">{fraudKindLabel(event.kind)}</span>
                      <Badge tone={riskTone(event.severity)}>
                        {event.state}
                      </Badge>
                    </div>
                    <p className="record-reason">{fraudReason(event.detail)}</p>
                    <p className="record-meta">
                      {riskLabel(event.severity)} · score {event.risk_score} · {formatSince(event.created_at)}
                    </p>
                  </li>
                ))}
              </ul>
            </section>
          ) : null}

          {transaction.risk_level !== "none" ? (
            <Notice tone="warn">
              This payment was held back by the monitoring checks. Open the risk review to resolve it.
            </Notice>
          ) : null}
        </>
      )}
    </Drawer>
  );
}
function VerificationChecks({
  transaction,
  evidence,
  orders,
  events,
}: {
  transaction: PaymentTransaction;
  evidence: SmsEvidence[];
  orders: PaymentOrder[];
  events: FraudEvent[];
}) {
  const primary = evidence[0];
  const smsReceived = evidence.length > 0;
  const senderMatched = evidence.some((item) => item.sender_trusted && item.address_provider_match);
  const providerMatched = smsReceived && primary?.provider === transaction.provider && Boolean(primary?.address_provider_match);
  const amountMatched = smsReceived && evidence.some((item) => item.amount_paisa === transaction.amount_paisa);
  const trxChecked = smsReceived && evidence.some((item) => item.trx_id === transaction.trx_id);
  const duplicateFlag = events.some((event) => String(event.kind).toLowerCase().includes("duplicate"));
  const duplicateOk = transaction.state !== "FRAUD_SUSPECTED" && !duplicateFlag;
  const referenceMatched = Boolean(transaction.reference) && orders.some((order) => order.reference === transaction.reference);
  const verified = transaction.state === "VERIFIED";
  const checks: { label: string; ok: boolean; detail?: string }[] = [
    { label: "SMS received", ok: smsReceived },
    { label: "Sender matched", ok: senderMatched },
    { label: "Provider matched", ok: providerMatched },
    { label: "Amount matched", ok: amountMatched },
    { label: "Transaction ID checked", ok: trxChecked },
    { label: "Duplicate check", ok: duplicateOk },
    { label: "Reference matched", ok: referenceMatched },
  ];
  return (
    <section>
      <h3>Verification checks</h3>
      <ul className="check-list">
        {checks.map((check) => (
          <li key={check.label} data-ok={check.ok ? "true" : "false"}>
            {check.ok ? <CircleCheck aria-hidden="true" /> : <CircleX aria-hidden="true" />}
            <span>{check.label}</span>
          </li>
        ))}
        <li data-ok={verified ? "true" : "false"}>
          {verified ? <CircleCheck aria-hidden="true" /> : <CircleX aria-hidden="true" />}
          <span>
            Final decision: <strong>{stateLabel(transaction.state)}</strong>
          </span>
        </li>
      </ul>
      <p className="muted-line" style={{ marginTop: 8 }}>
        SMS detection alone does not mark a payment verified. The final decision comes from the server check.
      </p>
    </section>
  );
}

function RefundSection({
  transactionId,
  amountPaisa,
  refundedPaisa,
  state,
  role,
  refunds,
  onChanged,
}: {
  transactionId: string;
  amountPaisa: number;
  refundedPaisa: number;
  state: string;
  role: string;
  refunds: Refund[];
  onChanged: () => void;
}) {
  const remaining = Math.max(amountPaisa - refundedPaisa, 0);
  const canManageRefunds = role === "owner" || role === "admin";
  const canRefund = canManageRefunds && state === "VERIFIED" && remaining > 0;
  const remainingTaka = (remaining / 100).toFixed(2);
  // null follows the current balance, so a partial refund leaves a smaller amount ready.
  const [taka, setTaka] = useState<string | null>(null);
  const amountText = taka ?? remainingTaka;
  const [reason, setReason] = useState("");
  const [reference, setReference] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [done, setDone] = useState("");

  async function submit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const amountPaisa = Math.round(Number(amountText) * 100);
    if (!Number.isFinite(amountPaisa) || amountPaisa <= 0) {
      setError("Enter an amount in Taka.");
      return;
    }
    setBusy(true);
    setError("");
    setDone("");
    try {
      await api(`/v1/transactions/${transactionId}/refunds`, {
        method: "POST",
        body: { amount_paisa: amountPaisa, reason, reference },
      });
      setTaka(null);
      setReason("");
      setReference("");
      setDone("Refund recorded. The payment state did not change.");
      onChanged();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not record the refund.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <section>
      <h3>Refunds</h3>
      {refunds.length > 0 ? (
        <ul className="record-list">
          {refunds.map((refund) => (
            <li className="record" key={refund.id}>
              <div className="record-top">
                <span className="record-title">{formatBDT(refund.amount_paisa)}</span>
                <Badge tone="neutral">Recorded</Badge>
              </div>
              <p className="record-meta">
                Ref {refund.reference} · {refund.reason}
              </p>
              <p className="record-meta">Recorded {formatSince(refund.created_at)}</p>
            </li>
          ))}
        </ul>
      ) : (
        <p className="muted-line">No refund is recorded for this payment.</p>
      )}

      {refundedPaisa > 0 ? (
        <p className="record-meta">
          {formatBDT(refundedPaisa)} of {formatBDT(amountPaisa)} is marked refunded
          {refundedPaisa >= amountPaisa ? ". A fully refunded TrxID cannot settle another order." : "."}
        </p>
      ) : null}

      {canRefund ? (
        <form className="auth-form" onSubmit={submit}>
          <Notice>
            Recording a refund does not move money. Pay the customer yourself, then record the amount and reference
            here.
          </Notice>
          <Field label="Refund amount (BDT)">
            <Input
              type="number"
              min="0.01"
              step="0.01"
              value={amountText}
              onChange={(event) => setTaka(event.target.value)}
              required
            />
          </Field>
          <Field label="Reason">
            <Input
              value={reason}
              onChange={(event) => setReason(event.target.value)}
              placeholder="Customer returned the item"
              maxLength={500}
              required
            />
          </Field>
          <Field label="Reference">
            <Input
              value={reference}
              onChange={(event) => setReference(event.target.value)}
              placeholder="bKash refund TrxID or receipt number"
              maxLength={120}
              required
            />
          </Field>
          <ErrorLine message={error} />
          <div className="actions-row">
            <Button type="submit" disabled={busy}>
              {busy ? "Recording..." : "Record refund"}
            </Button>
          </div>
        </form>
      ) : state !== "VERIFIED" ? (
        <p className="muted-line">Only a verified payment can be recorded as refunded.</p>
      ) : !canManageRefunds ? (
        <p className="muted-line">Only an owner or admin can record refunds.</p>
      ) : null}
      {done ? <p className="record-meta">{done}</p> : null}
    </section>
  );
}
