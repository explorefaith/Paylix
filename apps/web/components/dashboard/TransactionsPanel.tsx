"use client";

import { formatBDT, formatDate, providerName } from "@/lib/format";
import type { PaymentTransaction } from "@/lib/types";
import { useApi } from "@/lib/useApi";

export function TransactionsPanel() {
  const { data, error, reload } = useApi<{ transactions: PaymentTransaction[] }>(
    "/v1/transactions?limit=50",
    "Could not load transactions.",
  );
  const transactions = data?.transactions ?? [];

  return (
    <>
      <div className="dashboard-toolbar">
        <p className="data-meta">Showing the latest 50 parsed payments.</p>
        <button className="button button-quiet" type="button" onClick={reload}>
          Refresh
        </button>
      </div>
      {error ? (
        <p className="form-error" role="alert">
          {error}
        </p>
      ) : null}
      {transactions.length === 0 ? (
        <div className="empty-state">
          <strong>No payment has arrived yet.</strong>
          Once a paired phone uploads a payment SMS that parses, the transaction will appear here.
          Unparsed messages never create a transaction.
        </div>
      ) : (
        <div className="data-list" role="list">
          {transactions.map((transaction) => (
            <article className="transaction-row" key={transaction.id} role="listitem">
              <div>
                <p className="amount">{formatBDT(transaction.amount_paisa)}</p>
                <p className="data-meta">{providerName(transaction.provider)}</p>
              </div>
              <div className="txid">
                <strong>{transaction.trx_id}</strong>
                <p className="data-meta">
                  {transaction.sender_number}
                  {transaction.reference ? ` · ${transaction.reference}` : ""}
                </p>
              </div>
              <p className="data-meta">{formatDate(transaction.occurred_at)}</p>
              <div>
                {transaction.claimed_order_id ? (
                  <span className="status-tag claimed">Order {transaction.claimed_order_id}</span>
                ) : (
                  <span className="status-tag">Unclaimed</span>
                )}
              </div>
            </article>
          ))}
        </div>
      )}
    </>
  );
}
