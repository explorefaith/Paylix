"use client";

import { FormEvent, useCallback, useEffect, useState } from "react";
import { api } from "@/lib/api";
import { formatDate } from "@/lib/format";
import type { APIKeySummary } from "@/lib/types";

export function KeysPanel() {
  const [keys, setKeys] = useState<APIKeySummary[]>([]);
  const [name, setName] = useState("");
  const [secret, setSecret] = useState("");
  const [copied, setCopied] = useState(false);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    try {
      const data = await api<{ api_keys: APIKeySummary[] }>("/v1/api-keys");
      setKeys(data.api_keys);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not load API keys.");
    }
  }, []);

  useEffect(() => {
    let active = true;
    api<{ api_keys: APIKeySummary[] }>("/v1/api-keys")
      .then((data) => {
        if (active) setKeys(data.api_keys);
      })
      .catch((cause) => {
        if (active) setError(cause instanceof Error ? cause.message : "Could not load API keys.");
      });
    return () => {
      active = false;
    };
  }, []);

  async function create(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    setError("");
    setCopied(false);
    try {
      const data = await api<{ key: string }>("/v1/api-keys", { method: "POST", body: { name } });
      setSecret(data.key);
      setName("");
      await load();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not create the API key.");
    } finally {
      setBusy(false);
    }
  }

  async function revoke(id: string) {
    if (!window.confirm("Revoke this API key? Your store will stop verifying with it.")) return;
    try {
      await api(`/v1/api-keys/${id}`, { method: "DELETE" });
      await load();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not revoke the key.");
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
    <>
      <form className="inline-form" onSubmit={create}>
        <div className="field-group">
          <label htmlFor="key-name">Key name</label>
          <input
            className="input"
            id="key-name"
            value={name}
            onChange={(event) => setName(event.target.value)}
            placeholder="Main store"
            minLength={1}
            maxLength={60}
            required
          />
        </div>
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
          <div className="data-actions" style={{ justifyContent: "flex-start", marginTop: 8 }}>
            <button className="text-button" type="button" onClick={copy}>
              {copied ? "Copied" : "Copy key"}
            </button>
          </div>
        </div>
      ) : null}
      {error ? (
        <p className="form-error" role="alert" style={{ marginTop: 16 }}>
          {error}
        </p>
      ) : null}
      <p className="form-hint" style={{ marginTop: 16 }}>
        Send it as <code>Authorization: Bearer plx_...</code> to <code>POST /v1/verify</code>. Never
        put an API key in client-side store code.
      </p>
      <div className="data-list" style={{ marginTop: 24 }}>
        {keys.length === 0 ? (
          <div className="empty-state">
            <strong>No API key yet.</strong>
            Create one for your store. Paylix stores only a hash, so a lost key must be replaced.
          </div>
        ) : (
          keys.map((key) => (
            <div className="data-row" key={key.id}>
              <div>
                <strong>{key.name}</strong>
                <p className="data-meta">{key.prefix}...</p>
              </div>
              <p className="data-meta">
                Last used: {formatDate(key.last_used_at)}
                <br />
                Created: {formatDate(key.created_at)}
              </p>
              <div className="data-actions">
                <button className="text-button danger" type="button" onClick={() => revoke(key.id)}>
                  Revoke
                </button>
              </div>
            </div>
          ))
        )}
      </div>
    </>
  );
}
