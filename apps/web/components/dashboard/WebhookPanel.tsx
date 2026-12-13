"use client";

import { FormEvent, useState } from "react";
import { api } from "@/lib/api";
import type { WebhookSettings } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { Dialog, ErrorLine, Loading, Notice, Panel, Toast } from "@/components/ui/Primitives";

export function WebhookPanel() {
  const { data, error, setError } = useApi<{ webhook: WebhookSettings | null }>(
    "/v1/webhook",
    "Could not load webhook settings.",
  );

  if (!data) {
    return error ? <ErrorLine message={error} /> : <Loading label="Loading webhook settings" />;
  }

  return <WebhookForm initial={data.webhook} error={error} onError={setError} />;
}

function WebhookForm({
  initial,
  error,
  onError,
}: {
  initial: WebhookSettings | null;
  error: string;
  onError: (message: string) => void;
}) {
  const [hook, setHook] = useState(initial);
  const [url, setUrl] = useState(initial?.url ?? "");
  const [active, setActive] = useState(initial?.active ?? false);
  const [secret, setSecret] = useState("");
  const [busy, setBusy] = useState(false);
  const [rotateOpen, setRotateOpen] = useState(false);
  const [toast, setToast] = useState("");

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    onError("");
    try {
      const result = await api<{ webhook: WebhookSettings; secret?: string }>("/v1/webhook", {
        method: "PUT",
        body: { url, active },
      });
      setHook(result.webhook);
      if (result.secret) setSecret(result.secret);
      setToast("Webhook saved.");
    } catch (cause) {
      onError(cause instanceof Error ? cause.message : "Could not save the webhook.");
    } finally {
      setBusy(false);
    }
  }

  async function rotate() {
    onError("");
    try {
      const result = await api<{ secret: string }>("/v1/webhook/rotate", { method: "POST" });
      setSecret(result.secret);
      setRotateOpen(false);
      setToast("The signing secret was rotated.");
    } catch (cause) {
      onError(cause instanceof Error ? cause.message : "Could not rotate the secret.");
    }
  }

  return (
    <div className="stack">
      <Panel
        title={hook ? "Webhook endpoint" : "Add a webhook"}
        description="Paylix sends a signed delivery when a payment is verified, so your system can fulfil the order."
      >
        <form className="auth-form" onSubmit={save}>
          <label className="field-group">
            <span>Endpoint URL</span>
            <input
              type="url"
              value={url}
              onChange={(event) => setUrl(event.target.value)}
              placeholder="https://example.com/paylix"
              required
            />
            <span className="data-meta">
              HTTPS only. Private, loopback and link-local addresses are blocked, and redirects are not followed.
            </span>
          </label>

          <div className="checkbox-row">
            <input
              id="webhook-active"
              type="checkbox"
              checked={active}
              onChange={(event) => setActive(event.target.checked)}
            />
            <label htmlFor="webhook-active">Send webhook deliveries</label>
          </div>

          <div className="actions-row">
            <button className="button button-quiet" type="submit" disabled={busy}>
              {busy ? "Saving..." : hook ? "Save webhook" : "Add webhook"}
            </button>
            {hook ? (
              <button className="text-button danger" type="button" onClick={() => setRotateOpen(true)}>
                Rotate signing secret
              </button>
            ) : null}
          </div>
        </form>

        <ErrorLine message={error} />

        {secret ? (
          <div className="secret-reveal">
            <p>
              <strong>Signing secret. Copy it now.</strong> It is shown once.
            </p>
            <code>{secret}</code>
          </div>
        ) : null}
      </Panel>

      <Panel title="Verifying a delivery" description="What your endpoint needs to check on every delivery.">
        <Notice>
          Paylix sends <code>verification.verified</code> with an <code>X-Paylix-Signature</code> header of the form{" "}
          <code>t=&lt;unix&gt;,v1=&lt;hmac&gt;</code>. Sign <code>timestamp + &quot;.&quot; + raw_body</code> with
          HMAC-SHA256, compare in constant time, reject old timestamps and deduplicate with{" "}
          <code>X-Paylix-Delivery</code>. Failed deliveries retry with backoff and stop after five attempts.
        </Notice>
      </Panel>

      <Dialog
        open={rotateOpen}
        title="Rotate the signing secret?"
        onClose={() => setRotateOpen(false)}
        actions={
          <>
            <button type="button" className="button-secondary" onClick={() => setRotateOpen(false)}>
              Cancel
            </button>
            <button type="button" className="button" onClick={rotate}>
              Rotate now
            </button>
          </>
        }
      >
        <p>
          The current secret stops working immediately. Update your endpoint with the new secret before your next
          verified payment, or deliveries will fail verification.
        </p>
      </Dialog>

      {toast ? <Toast message={toast} tone="success" /> : null}
    </div>
  );
}
