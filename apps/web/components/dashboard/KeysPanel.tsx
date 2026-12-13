"use client";

import { FormEvent, useState } from "react";
import { api } from "@/lib/api";
import { formatDate } from "@/lib/format";
import type { APIKeySummary } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { Dialog, EmptyState, ErrorLine, Loading, Notice, Panel, Toast } from "@/components/ui/Primitives";

export function KeysPanel() {
  const { data, error, setError, reload } = useApi<{ api_keys: APIKeySummary[] }>(
    "/v1/api-keys",
    "Could not load API keys.",
  );
  const keys = data?.api_keys ?? [];
  const [name, setName] = useState("");
  const [secret, setSecret] = useState("");
  const [copied, setCopied] = useState(false);
  const [busy, setBusy] = useState(false);
  const [revokeTarget, setRevokeTarget] = useState<APIKeySummary | null>(null);
  const [toast, setToast] = useState("");

  async function create(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    setError("");
    setCopied(false);
    try {
      const result = await api<{ key: string }>("/v1/api-keys", { method: "POST", body: { name } });
      setSecret(result.key);
      setName("");
      reload();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not create the API key.");
    } finally {
      setBusy(false);
    }
  }

  async function revoke() {
    if (!revokeTarget) return;
    setBusy(true);
    setError("");
    try {
      await api(`/v1/api-keys/${revokeTarget.id}`, { method: "DELETE" });
      setToast(`${revokeTarget.name} was revoked.`);
      setRevokeTarget(null);
      reload();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not revoke the key.");
    } finally {
      setBusy(false);
    }
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(secret);
      setCopied(true);
    } catch {
      setError("Copy failed. Select the key and copy it manually.");
    }
  }

  return (
    <div className="stack">
      <Panel
        title="Create a key"
        description="Your checkout uses this key to call the verify API. A key can be revoked at any time."
      >
        <form className="inline-form" onSubmit={create}>
          <label className="field-group">
            <span>Key name</span>
            <input
              value={name}
              onChange={(event) => setName(event.target.value)}
              placeholder="Main store"
              minLength={1}
              maxLength={60}
              required
            />
          </label>
          <button className="button button-quiet" type="submit" disabled={busy}>
            {busy ? "Creating..." : "Create API key"}
          </button>
        </form>

        {secret ? (
          <div className="secret-reveal">
            <p>
              <strong>Copy this key now.</strong> It will not be shown again.
            </p>
            <code>{secret}</code>
            <div className="actions-row">
              <button className="text-button" type="button" onClick={copy}>
                {copied ? "Copied" : "Copy key"}
              </button>
            </div>
          </div>
        ) : null}

        <ErrorLine message={error} />
        <Notice>
          Send it as <code>Authorization: Bearer plx_...</code> to <code>POST /v1/verify</code>. Never put an API key in
          client-side store code.
        </Notice>
      </Panel>

      <Panel title="Keys" description="Only a hash of each key is stored, so a lost key must be replaced.">
        {!data ? (
          <Loading label="Loading API keys" />
        ) : keys.length === 0 ? (
          <EmptyState title="No API key yet.">
            Create one for your store. Paylix stores only a hash, so a lost key must be replaced.
          </EmptyState>
        ) : (
          <div className="data-list">
            {keys.map((key) => (
              <div className="data-row" key={key.id}>
                <div>
                  <strong>{key.name}</strong>
                  <p className="data-meta mono">{key.prefix}...</p>
                </div>
                <div className="data-meta">
                  <p>Last used: {formatDate(key.last_used_at)}</p>
                  <p>Created: {formatDate(key.created_at)}</p>
                </div>
                <div className="data-actions">
                  <button className="text-button danger" type="button" onClick={() => setRevokeTarget(key)}>
                    Revoke
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}
      </Panel>

      <Dialog
        open={revokeTarget !== null}
        title="Revoke this key?"
        onClose={() => setRevokeTarget(null)}
        actions={
          <>
            <button type="button" className="button-secondary" onClick={() => setRevokeTarget(null)} disabled={busy}>
              Keep it
            </button>
            <button type="button" className="button" onClick={revoke} disabled={busy}>
              {busy ? "Revoking..." : "Revoke the key"}
            </button>
          </>
        }
      >
        <p>
          {revokeTarget?.name} will stop working straight away and the store calling the verify API with it will start
          receiving 401 responses.
        </p>
      </Dialog>

      {toast ? <Toast message={toast} tone="success" /> : null}
    </div>
  );
}
