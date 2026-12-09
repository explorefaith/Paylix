"use client";

import { FormEvent, useCallback, useEffect, useState } from "react";
import { api } from "@/lib/api";
import type { AllowedSender } from "@/lib/types";

export function SendersPanel() {
  const [senders, setSenders] = useState<AllowedSender[]>([]);
  const [provider, setProvider] = useState<"bkash" | "nagad">("bkash");
  const [senderID, setSenderID] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    try {
      const data = await api<{ allowed_senders: AllowedSender[] }>("/v1/allowed-senders");
      setSenders(data.allowed_senders);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not load allowed senders.");
    }
  }, []);

  useEffect(() => {
    let active = true;
    api<{ allowed_senders: AllowedSender[] }>("/v1/allowed-senders")
      .then((data) => {
        if (active) setSenders(data.allowed_senders);
      })
      .catch((cause) => {
        if (active) setError(cause instanceof Error ? cause.message : "Could not load allowed senders.");
      });
    return () => {
      active = false;
    };
  }, []);

  async function add(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    setError("");
    try {
      await api("/v1/allowed-senders", { method: "POST", body: { provider, sender_id: senderID } });
      setSenderID("");
      await load();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not add the sender.");
    } finally {
      setBusy(false);
    }
  }

  async function remove(id: string) {
    try {
      await api(`/v1/allowed-senders/${id}`, { method: "DELETE" });
      await load();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not remove the sender.");
    }
  }

  return (
    <>
      <form className="inline-form" onSubmit={add}>
        <div className="field-group">
          <label htmlFor="provider">Provider</label>
          <select
            className="select"
            id="provider"
            value={provider}
            onChange={(event) => setProvider(event.target.value as "bkash" | "nagad")}
          >
            <option value="bkash">bKash</option>
            <option value="nagad">Nagad</option>
          </select>
        </div>
        <div className="field-group">
          <label htmlFor="sender-id">Sender ID</label>
          <input
            className="input"
            id="sender-id"
            value={senderID}
            onChange={(event) => setSenderID(event.target.value)}
            placeholder={provider === "bkash" ? "bKash" : "Nagad"}
            minLength={3}
            maxLength={32}
            required
          />
        </div>
        <button className="button button-quiet" type="submit" disabled={busy}>
          {busy ? "Adding..." : "Allow sender"}
        </button>
      </form>
      <p className="form-hint" style={{ marginTop: 16 }}>
        Use the sender ID your phone shows on payment messages, not the buyer&apos;s phone number.
        The phone drops messages from every other sender. Nagad parsing is still in development.
      </p>
      {error ? (
        <p className="form-error" role="alert" style={{ marginTop: 16 }}>
          {error}
        </p>
      ) : null}
      <div className="data-list" style={{ marginTop: 24 }}>
        {senders.length === 0 ? (
          <div className="empty-state">
            <strong>No sender is allowed.</strong>
            Add the bKash sender ID before you pair a phone. The app will not forward messages from
            any other sender.
          </div>
        ) : (
          senders.map((sender) => (
            <div className="data-row" key={sender.id}>
              <div>
                <strong>{sender.sender_id}</strong>
                <p className="data-meta">{sender.provider === "bkash" ? "bKash" : "Nagad"}</p>
              </div>
              <span className="status-tag">Allowed</span>
              <div className="data-actions">
                <button className="text-button danger" type="button" onClick={() => remove(sender.id)}>
                  Remove
                </button>
              </div>
            </div>
          ))
        )}
      </div>
    </>
  );
}
