"use client";

import { FormEvent, useState } from "react";
import { api } from "@/lib/api";
import type { WebhookSettings } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { Dialog, EmptyState, ErrorLine, Loading, Notice, Panel, Toast } from "@/components/ui/Primitives";

type WebhookList = { webhooks: WebhookSettings[] };
type EndpointResult = { webhook: WebhookSettings; secret?: string };

export function WebhookPanel() {
  const { data, error, setError, reload } = useApi<WebhookList>(
    "/v1/webhooks",
    "Could not load webhook settings.",
  );
  const [secret, setSecret] = useState<{ id: string; label: string; value: string } | null>(null);
  const [toast, setToast] = useState("");

  if (!data) {
    return error ? <ErrorLine message={error} /> : <Loading label="Loading webhook settings" />;
  }

  return (
    <div className="stack">
      {data.webhooks.length === 0 ? (
        <EmptyState title="No webhook endpoints yet.">
          Add one below and SwipPay will send a signed delivery when a payment is verified.
        </EmptyState>
      ) : (
        data.webhooks.map((hook) => (
          <EndpointCard
            key={hook.id}
            hook={hook}
            onError={setError}
            onChanged={(message) => {
              setToast(message);
              reload();
            }}
            onSecret={(value) => setSecret({ id: hook.id, label: hook.name, value })}
            onDeleted={() => setSecret((current) => (current?.id === hook.id ? null : current))}
          />
        ))
      )}

      <AddEndpoint
        onError={setError}
        onCreated={(result) => {
          if (result.secret) setSecret({ id: result.webhook.id, label: result.webhook.name, value: result.secret });
          setToast("Webhook endpoint added.");
          reload();
        }}
      />

      <ErrorLine message={error} />

      {secret ? (
        <Panel title={`Signing secret · ${secret.label}`} description="Shown once. Copy it into your endpoint now.">
          <div className="secret-reveal">
            <p>
              <strong>Signing secret. Copy it now.</strong> It is shown once and cannot be read back.
            </p>
            <code>{secret.value}</code>
          </div>
        </Panel>
      ) : null}

      <Panel title="Verifying a delivery" description="What your endpoint needs to check on every delivery.">
        <Notice>
          SwipPay sends <code>verification.verified</code> with an <code>X-SwipPay-Signature</code> header of the form{" "}
          <code>t=&lt;unix&gt;,v1=&lt;hmac&gt;</code>. Sign <code>timestamp + &quot;.&quot; + raw_body</code> with
          HMAC-SHA256, compare in constant time, reject old timestamps and deduplicate with{" "}
          <code>X-SwipPay-Delivery</code>. Every active endpoint gets its own copy signed with its own secret. Failed
          deliveries retry with backoff and stop after five attempts.
        </Notice>
      </Panel>

      {toast ? <Toast message={toast} tone="success" /> : null}
    </div>
  );
}

function EndpointCard({
  hook,
  onError,
  onChanged,
  onSecret,
  onDeleted,
}: {
  hook: WebhookSettings;
  onError: (message: string) => void;
  onChanged: (message: string) => void;
  onSecret: (secret: string) => void;
  onDeleted: () => void;
}) {
  const [name, setName] = useState(hook.name);
  const [url, setUrl] = useState(hook.url);
  const [active, setActive] = useState(hook.active);
  const [busy, setBusy] = useState("");
  const [rotateOpen, setRotateOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy("save");
    onError("");
    try {
      await api<EndpointResult>(`/v1/webhooks/${hook.id}`, {
        method: "PUT",
        body: { name, url, active },
      });
      onChanged("Webhook endpoint saved.");
    } catch (cause) {
      onError(cause instanceof Error ? cause.message : "Could not save the webhook.");
    } finally {
      setBusy("");
    }
  }

  async function rotate() {
    setBusy("rotate");
    onError("");
    try {
      const result = await api<{ secret: string }>(`/v1/webhooks/${hook.id}/rotate`, { method: "POST" });
      setRotateOpen(false);
      onSecret(result.secret);
      onChanged("The signing secret was rotated.");
    } catch (cause) {
      onError(cause instanceof Error ? cause.message : "Could not rotate the secret.");
    } finally {
      setBusy("");
    }
  }

  async function remove() {
    setBusy("delete");
    onError("");
    try {
      await api(`/v1/webhooks/${hook.id}`, { method: "DELETE" });
      setDeleteOpen(false);
      onDeleted();
      onChanged("Webhook endpoint removed.");
    } catch (cause) {
      onError(cause instanceof Error ? cause.message : "Could not remove the endpoint.");
      setBusy("");
    }
  }

  return (
    <Panel
      title={hook.name || "Webhook endpoint"}
      description="SwipPay sends a signed delivery to this URL when a payment is verified."
    >
      <form className="auth-form" onSubmit={save}>
        <label className="field-group">
          <span>Name</span>
          <input value={name} onChange={(event) => setName(event.target.value)} maxLength={80} required />
        </label>
        <label className="field-group">
          <span>Endpoint URL</span>
          <input
            type="url"
            value={url}
            onChange={(event) => setUrl(event.target.value)}
            placeholder="https://example.com/swippay"
            required
          />
          <span className="data-meta">
            HTTPS only. Private, loopback and link-local addresses are blocked, and redirects are not followed.
          </span>
        </label>

        <div className="checkbox-row">
          <input
            id={`webhook-active-${hook.id}`}
            type="checkbox"
            checked={active}
            onChange={(event) => setActive(event.target.checked)}
          />
          <label htmlFor={`webhook-active-${hook.id}`}>Send webhook deliveries</label>
        </div>

        <div className="actions-row">
          <button className="button button-quiet" type="submit" disabled={busy !== ""}>
            {busy === "save" ? "Saving..." : "Save endpoint"}
          </button>
          <button
            className="text-button"
            type="button"
            onClick={() => setRotateOpen(true)}
            disabled={busy !== ""}
          >
            Rotate signing secret
          </button>
          <button
            className="text-button danger"
            type="button"
            onClick={() => setDeleteOpen(true)}
            disabled={busy !== ""}
          >
            Delete endpoint
          </button>
        </div>
      </form>

      <Dialog
        open={rotateOpen}
        title="Rotate the signing secret?"
        onClose={() => setRotateOpen(false)}
        actions={
          <>
            <button type="button" className="button-secondary" onClick={() => setRotateOpen(false)}>
              Cancel
            </button>
            <button type="button" className="button" onClick={rotate} disabled={busy === "rotate"}>
              Rotate now
            </button>
          </>
        }
      >
        <p>
          The current secret stops working immediately for this endpoint. Update your endpoint with the new secret
          before your next verified payment, or deliveries will fail verification.
        </p>
      </Dialog>

      <Dialog
        open={deleteOpen}
        title="Delete this endpoint?"
        onClose={() => setDeleteOpen(false)}
        actions={
          <>
            <button type="button" className="button-secondary" onClick={() => setDeleteOpen(false)}>
              Keep it
            </button>
            <button type="button" className="button" onClick={remove} disabled={busy === "delete"}>
              Delete endpoint
            </button>
          </>
        }
      >
        <p>
          SwipPay stops sending events to <strong>{url}</strong>, and the delivery log for this endpoint is removed. This
          cannot be undone.
        </p>
      </Dialog>
    </Panel>
  );
}

function AddEndpoint({
  onError,
  onCreated,
}: {
  onError: (message: string) => void;
  onCreated: (result: EndpointResult) => void;
}) {
  const [name, setName] = useState("");
  const [url, setUrl] = useState("");
  const [active, setActive] = useState(true);
  const [busy, setBusy] = useState(false);

  async function add(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    onError("");
    try {
      const result = await api<EndpointResult>("/v1/webhooks", {
        method: "POST",
        body: { name: name || "Endpoint", url, active },
      });
      setName("");
      setUrl("");
      setActive(true);
      onCreated(result);
    } catch (cause) {
      onError(cause instanceof Error ? cause.message : "Could not add the webhook.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <Panel title="Add a webhook endpoint" description="Most shops need one. Add a second for a backup receiver or a second system.">
      <form className="auth-form" onSubmit={add}>
        <label className="field-group">
          <span>Name</span>
          <input
            value={name}
            onChange={(event) => setName(event.target.value)}
            placeholder="Shop fulfilment"
            maxLength={80}
          />
        </label>
        <label className="field-group">
          <span>Endpoint URL</span>
          <input
            type="url"
            value={url}
            onChange={(event) => setUrl(event.target.value)}
            placeholder="https://example.com/swippay"
            required
          />
        </label>
        <div className="checkbox-row">
          <input
            id="webhook-new-active"
            type="checkbox"
            checked={active}
            onChange={(event) => setActive(event.target.checked)}
          />
          <label htmlFor="webhook-new-active">Start sending deliveries</label>
        </div>
        <div className="actions-row">
          <button className="button button-quiet" type="submit" disabled={busy}>
            {busy ? "Adding..." : "Add endpoint"}
          </button>
        </div>
      </form>
    </Panel>
  );
}
