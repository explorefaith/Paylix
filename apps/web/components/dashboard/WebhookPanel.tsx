"use client";

import { FormEvent, useState } from "react";
import { api } from "@/lib/api";
import type { WebhookSettings } from "@/lib/types";
import { useApi } from "@/lib/useApi";

export function WebhookPanel() {
  const { data, error, setError } = useApi<{ webhook: WebhookSettings | null }>(
    "/v1/webhook",
    "Could not load webhook settings.",
  );

  if (!data) {
    return error ? (
      <p className="form-error" role="alert">
        {error}
      </p>
    ) : (
      <p className="data-meta">Loading webhook settings...</p>
    );
  }

  return (
    <>
      <WebhookForm initial={data.webhook} onError={setError} />
      {error ? (
        <p className="form-error" role="alert" style={{ marginTop: 16 }}>
          {error}
        </p>
      ) : null}
    </>
  );
}

function WebhookForm({
  initial,
  onError,
}: {
  initial: WebhookSettings | null;
  onError: (message: string) => void;
}) {
  const [hook, setHook] = useState(initial);
  const [url, setUrl] = useState(initial?.url ?? "");
  const [active, setActive] = useState(initial?.active ?? false);
  const [secret, setSecret] = useState("");
  const [saved, setSaved] = useState(false);
  const [busy, setBusy] = useState(false);

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    onError("");
    setSaved(false);
    try {
      const result = await api<{ webhook: WebhookSettings; secret?: string }>("/v1/webhook", {
        method: "PUT",
        body: { url, active },
      });
      setHook(result.webhook);
      if (result.secret) setSecret(result.secret);
      setSaved(true);
    } catch (cause) {
      onError(cause instanceof Error ? cause.message : "Could not save the webhook.");
    } finally {
      setBusy(false);
    }
  }

  async function rotate() {
    if (!window.confirm("Rotate the signing secret? Your endpoint must use the new secret at once.")) return;
    onError("");
    try {
      const result = await api<{ secret: string }>("/v1/webhook/rotate", { method: "POST" });
      setSecret(result.secret);
    } catch (cause) {
      onError(cause instanceof Error ? cause.message : "Could not rotate the secret.");
    }
  }

  return (
    <>
      <form className="auth-form" onSubmit={save} style={{ maxWidth: 560 }}>
        <div className="field-group">
          <label htmlFor="webhook-url">Endpoint URL</label>
          <input
            className="input"
            id="webhook-url"
            type="url"
            value={url}
            onChange={(event) => setUrl(event.target.value)}
            placeholder="https://example.com/paylix"
            required
          />
          <p className="form-hint">
            HTTPS only. Private, loopback, and link-local addresses are blocked. Redirects are not
            followed.
          </p>
        </div>
        <div className="checkbox-row">
          <input
            id="webhook-active"
            type="checkbox"
            checked={active}
            onChange={(event) => setActive(event.target.checked)}
          />
          <label htmlFor="webhook-active">Send webhook deliveries</label>
        </div>
        <button className="button button-quiet" type="submit" disabled={busy} style={{ justifySelf: "start" }}>
          {busy ? "Saving..." : hook ? "Save webhook" : "Add webhook"}
        </button>
      </form>
      {saved ? <p className="form-hint" style={{ color: "var(--verified)", marginTop: 16 }}>Webhook saved.</p> : null}
      {secret ? (
        <div className="secret-reveal" style={{ maxWidth: 560 }}>
          <p>
            <strong>Signing secret. Copy it now.</strong> It is shown once.
          </p>
          <code>{secret}</code>
        </div>
      ) : null}
      <div style={{ marginTop: 32, maxWidth: 560 }}>
        <p className="form-hint">
          Paylix sends <code>verification.verified</code> with an <code>X-Paylix-Signature</code>{" "}
          header in the form <code>t=&lt;unix&gt;,v1=&lt;hmac&gt;</code>. Sign{" "}
          <code>timestamp + &quot;.&quot; + raw_body</code> with HMAC-SHA256. Reject old timestamps
          and duplicate delivery IDs. Failed deliveries stop after five attempts with backoff.
        </p>
        {hook ? (
          <button className="text-button danger" type="button" onClick={rotate} style={{ marginTop: 16 }}>
            Rotate signing secret
          </button>
        ) : null}
      </div>
    </>
  );
}
