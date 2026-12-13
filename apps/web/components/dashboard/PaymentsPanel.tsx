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
import { useApi } from "@/lib/useApi";
import type {
  FraudEvent,
  ListPagination,
  PaymentOrder,
  PaymentTransaction,
  SmsEvidence,
} from "@/lib/types";
import { ProviderLabel } from "@/components/ui/ProviderLogo";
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

export function PaymentsPanel() {
  const [search, setSearch] = useState("");
  const [queryText, setQueryText] = useState("");
  const [state, setState] = useState("");
  const [provider, setProvider] = useState("");
  const [from, setFrom] = useState("");
  const [to, setTo] = useState("");
  const [sort, setSort] = useState<"newest" | "oldest">("newest");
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

  const rows = list.data?.transactions ?? [];
  const meta = list.data?.pagination;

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
            aria-label="Search payments"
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

      <ErrorLine message={list.error} />
      {!list.data ? (
        <Loading label="Loading payments" />
      ) : rows.length === 0 ? (
        <EmptyState title="No payment matches these filters.">
          Clear the search or widen the date range to see more.
        </EmptyState>
      ) : (
        <>
          <Table label="Payments">
            <thead>
              <tr>
                <th>Date</th>
                <th>Provider</th>
                <th>Transaction</th>
                <th className="numeric">Amount</th>
                <th>Payer</th>
                <th>State</th>
                <th>Risk</th>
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
                  <td>{formatDate(item.created_at)}</td>
                  <td><ProviderLabel provider={item.provider} /></td>
                  <td className="mono">{item.trx_id}</td>
                  <td className="numeric">{formatBDT(item.amount_paisa)}</td>
                  <td className="mono">{item.sender_number}</td>
                  <td>
                    <Badge tone={stateTone(item.state)}>{stateLabel(item.state)}</Badge>
                  </td>
                  <td>{item.risk_level === "none" ? "—" : riskLabel(item.risk_level)}</td>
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

      <TransactionDrawer id={selected} onClose={() => setSelected(null)} />
    </div>
  );
}

function TransactionDrawer({ id, onClose }: { id: string | null; onClose: () => void }) {
  const detail = useApi<{
    transaction: PaymentTransaction;
    evidence: SmsEvidence[];
    orders: PaymentOrder[];
    fraud_events: FraudEvent[];
  }>(id ? `/v1/transactions/${id}` : "", "Could not load this payment.");

  const transaction = detail.data?.transaction;
  const evidence = detail.data?.evidence ?? [];
  const orders = detail.data?.orders ?? [];
  const events = detail.data?.fraud_events ?? [];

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