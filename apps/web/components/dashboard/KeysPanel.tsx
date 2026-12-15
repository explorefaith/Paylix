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
  const [kind, setKind] = useState<KeyKind>("secret");
  const [secret, setSecret] = useState("");
  const [revealedKind, setRevealedKind] = useState<KeyKind>("secret");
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
      const result = await api<{ key: string }>("/v1/api-keys", {
        method: "POST",
        body: { name, type: kind },
      });
      setSecret(result.key);
      setRevealedKind(kind);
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
        description="Two kinds of key, for two different places. A secret key stays on your server and calls the verify API. A publishable key goes in your shop's page and can only open a checkout window."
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
          <fieldset className="key-kind">
            <legend>Key type</legend>
            <label>
              <input
                type="radio"
                name="key-kind"
                checked={kind === "secret"}
                onChange={() => setKind("secret")}
              />
              <span>
                <strong>Secret key</strong>
                <small>
                  For <code>POST /v1/verify</code> from your own server. Never put it in a page.
                </small>
              </span>
            </label>
            <label>
              <input
                type="radio"
                name="key-kind"
                checked={kind === "publishable"}
                onChange={() => setKind("publishable")}
              />
              <span>
                <strong>Publishable key</strong>
                <small>
                  For the hosted checkout. Safe in front of a buyer: it can open a checkout window and
                  nothing else.
                </small>
              </span>
            </label>
          </fieldset>
          <button className="button button-quiet" type="submit" disabled={busy}>
            {busy ? "Creating..." : kind === "publishable" ? "Create publishable key" : "Create secret key"}
          </button>
        </form>

        {secret ? (
          <div className="secret-reveal">
            <p>
              <strong>Copy this key now.</strong> It will not be shown again.{" "}
              {revealedKind === "publishable"
                ? "This one is meant to be readable in your page — it is not a secret."
                : "Keep this one on your server only."}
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
          A secret key goes to <code>POST /v1/verify</code> as{" "}
          <code>Authorization: Bearer plx_...</code>. A publishable key goes into your page for the
          checkout snippet and starts with <code>pk_</code>. Each key is refused at the other one&apos;s
          endpoint, so a leaked page key cannot verify a payment.
        </Notice>
      </Panel>

      <Panel title="Keys" description="Only a hash of each key is stored, so a lost key must be replaced.">
        {!data ? (
          <Loading label="Loading API keys" />
        ) : keys.length === 0 ? (
          <EmptyState title="No API key yet.">
            Create one for your store. SwipPay stores only a hash, so a lost key must be replaced.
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
                  <p>{keyKindLabel(key.scopes)}</p>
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
          {revokeTarget?.name} will stop working straight away: a server calling the verify API with it,
          or a shop page opening a checkout window with it, will start receiving 401 responses.
        </p>
      </Dialog>

      {toast ? <Toast message={toast} tone="success" /> : null}
    </div>
  );
}

type KeyKind = "secret" | "publishable";

/**
 * What a key can do, in words. The scope is what the API actually enforces; this
 * only names it, so an operator can tell a page key from a server key at a
 * glance and never has to guess which one a row is.
 */
function keyKindLabel(scopes: string[]) {
  if (scopes.includes("checkout")) return "Publishable — hosted checkout only";
  if (scopes.includes("verify")) return "Secret — verify API";
  return scopes.join(", ") || "No purpose set";
}
