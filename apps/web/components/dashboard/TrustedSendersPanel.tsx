"use client";

import { useState } from "react";

import { formatBDT, formatDate, formatSince, stateLabel, stateTone, trustedSourceLabel } from "@/lib/format";
import type { SmsEvidence, TrustedSender } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import {
  Badge,
  Drawer,
  EmptyState,
  ErrorLine,
  KeyValueList,
  Loading,
  Notice,
  Panel,
  Table,
} from "@/components/ui/Primitives";
import { ProviderLabel } from "@/components/ui/ProviderLogo";

/**
 * The senders the phone watches, and every message each one has produced.
 *
 * Read only by design: SMS configuration lives in the Android app, and the
 * server rechecks every arriving message against what the phone declared. What
 * this page is for is answering "has this sender ever actually paid me?" — so a
 * sender opens into its own message history, newest first.
 */
export function TrustedSendersPanel() {
  const senders = useApi<{ trusted_senders: TrustedSender[] }>(
    "/v1/allowed-senders",
    "Could not load trusted senders.",
  );
  const [selected, setSelected] = useState<TrustedSender | null>(null);

  const list = senders.data?.trusted_senders ?? [];
  const active = list.filter((sender) => sender.status === "active").length;

  return (
    <div className="stack">
      <Notice>
        <strong>SMS configuration is managed in the SwipPay Android app.</strong> This page shows what the phone is
        watching and cannot change it — that is what stops a stolen dashboard session from quietly adding a sender it
        controls.
      </Notice>

      <Panel
        title="Trusted senders"
        description="One row per sender the phone declared. Open one to see the messages it has produced."
      >
        <ErrorLine message={senders.error} />
        {!senders.data ? (
          <Loading label="Loading trusted senders" />
        ) : list.length === 0 ? (
          <EmptyState title="No sender is trusted yet.">
            Open the app, choose SMS configuration, and add your payment senders from the message inbox.
          </EmptyState>
        ) : (
          <>
            <p className="data-meta panel-count">
              {list.length} sender{list.length === 1 ? "" : "s"} · {active} active
            </p>
            <Table label="Trusted senders">
              <thead>
                <tr>
                  <th scope="col">Sender</th>
                  <th scope="col">Provider</th>
                  <th scope="col">Status</th>
                  <th scope="col">Messages</th>
                  <th scope="col">Last message</th>
                </tr>
              </thead>
              <tbody>
                {list.map((sender) => (
                  <tr
                    key={sender.id}
                    tabIndex={0}
                    onClick={() => setSelected(sender)}
                    onKeyDown={(event) => {
                      if (event.key === "Enter" || event.key === " ") {
                        event.preventDefault();
                        setSelected(sender);
                      }
                    }}
                  >
                    <td>
                      <strong className="mono">{sender.sender_id}</strong>
                      <p className="data-meta">{trustedSourceLabel(sender.source)}</p>
                    </td>
                    <td><ProviderLabel provider={sender.provider} /></td>
                    <td>
                      <Badge tone={sender.status === "active" ? "verified" : "neutral"}>
                        {sender.status === "active" ? "Active" : "Paused"}
                      </Badge>
                      {sender.provider_confidence === "unconfirmed" ? (
                        <p className="data-meta">Address unconfirmed</p>
                      ) : null}
                    </td>
                    <td className="numeric">{sender.message_count}</td>
                    <td>{formatSince(sender.last_seen_at)}</td>
                  </tr>
                ))}
              </tbody>
            </Table>
          </>
        )}
      </Panel>

      <SenderDrawer sender={selected} onClose={() => setSelected(null)} />
    </div>
  );
}

/** One sender's history: what arrived, for how much, and what SwipPay decided. */
function SenderDrawer({ sender, onClose }: { sender: TrustedSender | null; onClose: () => void }) {
  const path = sender ? `/v1/evidence?sender=${encodeURIComponent(sender.sender_id)}&limit=100` : "";
  const history = useApi<{ evidence: SmsEvidence[] }>(path, "Could not load this sender's messages.");
  const items = history.data?.evidence ?? [];

  const matched = items.filter((item) => item.state === "VERIFIED").length;
  const total = items
    .filter((item) => item.state === "VERIFIED")
    .reduce((sum, item) => sum + (item.amount_paisa ?? 0), 0);

  return (
    <Drawer open={sender !== null} title={sender ? `Messages from ${sender.sender_id}` : "Messages"} onClose={onClose}>
      {sender ? (
        <>
          <KeyValueList
            items={[
              { label: "Provider", value: <ProviderLabel provider={sender.provider} /> },
              { label: "Trusted", value: formatDate(sender.created_at) },
              { label: "Source", value: trustedSourceLabel(sender.source) },
              { label: "Address confidence", value: sender.provider_confidence === "confirmed" ? "Confirmed" : "Unconfirmed" },
            ]}
          />
          <ErrorLine message={history.error} />
          {!sender.message_count ? (
            <Notice>
              No message from this sender has reached the server yet. The phone uploads one as it arrives, and imports
              the messages already in its inbox when you trust a sender.
            </Notice>
          ) : !history.data ? (
            <Loading label="Loading this sender's messages" />
          ) : items.length === 0 ? (
            <Notice>
              {sender.message_count} message{sender.message_count === 1 ? "" : "s"} came from this sender, but none is
              still stored — messages and their evidence expire after the retention window.
            </Notice>
          ) : (
            <>
              <p className="data-meta">
                {items.length >= 100
                  ? `Newest 100 of ${sender.message_count} messages`
                  : `${items.length} message${items.length === 1 ? "" : "s"}`}
                {" · "}
                {matched} verified · {formatBDT(total)} verified in total
              </p>
              <ul className="record-list">
                {items.map((item) => (
                  <li className="record" key={item.id}>
                    <div className="record-top">
                      <span className="record-title mono">{item.trx_id || "no TrxID"}</span>
                      <Badge tone={stateTone(item.state)}>{stateLabel(item.state)}</Badge>
                    </div>
                    <div className="record-top">
                      <span className="record-amount">
                        {item.amount_paisa ? formatBDT(item.amount_paisa) : "amount not read"}
                      </span>
                      <span className="data-meta">{formatSince(item.received_at)}</span>
                    </div>
                    <p className="record-meta">
                      {item.payer_number ? `From ${item.payer_number} · ` : ""}
                      {item.parse_status === "parsed" ? "Read by the provider parser" : `Not readable (${item.parse_status})`}
                      {item.transaction_id ? " · matched to a transaction" : ""}
                    </p>
                    {item.rejection_reason ? <p className="record-reason">{item.rejection_reason}</p> : null}
                  </li>
                ))}
              </ul>
            </>
          )}
        </>
      ) : null}
    </Drawer>
  );
}
