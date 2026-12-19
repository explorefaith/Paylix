"use client";

import { FormEvent, useMemo, useState } from "react";
import {
  Check,
  ChevronRight,
  Code2,
  Copy,
  Globe,
  KeyRound,
  Lock,
  Search,
  ShieldCheck,
  Trash2,
  TriangleAlert,
} from "lucide-react";

import { api } from "@/lib/api";
import { formatDate } from "@/lib/format";
import type { APIKeySummary } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { Button, Dialog, ErrorLine, Loading, Toast } from "@/components/ui/Primitives";

type KeyKind = "secret" | "publishable";
type KeyTab = "active" | "revoked" | "all";
type KeyRow = APIKeySummary & { revoked_at?: string | null };

const KEY_TABS: { id: KeyTab; label: string }[] = [
  { id: "active", label: "Active" },
  { id: "revoked", label: "Revoked" },
  { id: "all", label: "All" },
];

const QUICKSTART_VERIFY = `curl -X POST https://swippay.vercel.app/backend/v1/verify \\
  -H "Authorization: Bearer plx_YOUR_SECRET_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "provider": "bkash",
    "trx_id": "BKS10SI01",
    "amount": 125000,
    "order_id": "ORDER-1042"
  }'`;

const QUICKSTART_CHECKOUT = `<script src="https://swippay.vercel.app/swippay.js"></script>
<button id="pay">Pay ৳1,250.00</button>
<script>
  document.getElementById("pay").addEventListener("click", function () {
    SwipPayCheckout.open({
      key: "pk_YOUR_PUBLISHABLE_KEY",
      amount: 125000, // paisa: Tk 1,250.00 is 125000
      orderId: "ORDER-1042",
      onResult: function (result) {
        if (result.status === "verified") location.href = "/thank-you";
      },
    });
  });
</script>`;

function isPublishable(key: Pick<APIKeySummary, "scopes" | "prefix">) {
  return key.prefix.startsWith("pk_") || key.scopes.includes("checkout");
}

function keyKindMeta(key: Pick<APIKeySummary, "scopes" | "prefix">) {
  const publishable = isPublishable(key);
  return publishable
    ? { kind: "publishable" as const, label: "Publishable", scope: "Hosted checkout only" }
    : { kind: "secret" as const, label: "Secret", scope: "POST /v1/verify (server only)" };
}

function usageSnippet(kind: KeyKind, key: string) {
  if (kind === "publishable") {
    return `<script src="https://swippay.vercel.app/swippay.js"></script>
<script>
  SwipPayCheckout.open({
    key: "${key}",
    amount: 125000, // paisa: Tk 1,250.00 is 125000
    orderId: "ORDER-1042",
    onResult: function (result) {
      if (result.status === "verified") location.href = "/thank-you";
    },
  });
</script>`;
  }
  return `curl -X POST https://swippay.vercel.app/backend/v1/verify \\
  -H "Authorization: Bearer ${key}" \\
  -H "Content-Type: application/json" \\
  -d '{
    "provider": "bkash",
    "trx_id": "BKS10SI01",
    "amount": 125000,
    "order_id": "ORDER-1042"
  }'`;
}

export function KeysPanel() {
  const { data, error, setError, reload } = useApi<{ api_keys: KeyRow[] }>(
    "/v1/api-keys",
    "Could not load API keys.",
  );

  const [name, setName] = useState("");
  const [kind, setKind] = useState<KeyKind>("secret");
  const [secret, setSecret] = useState("");
  const [revealedKind, setRevealedKind] = useState<KeyKind>("secret");
  const [copied, setCopied] = useState(false);
  const [busy, setBusy] = useState(false);
  const [revokeTarget, setRevokeTarget] = useState<KeyRow | null>(null);
  const [locallyRevoked, setLocallyRevoked] = useState<KeyRow[]>([]);
  const [tab, setTab] = useState<KeyTab>("active");
  const [query, setQuery] = useState("");
  const [quickstartOpen, setQuickstartOpen] = useState(false);
  const [toast, setToast] = useState("");

  function notify(message: string) {
    setToast("");
    window.setTimeout(() => setToast(message), 10);
  }

  const allKeys = useMemo(() => {
    const revokedIds = new Set(locallyRevoked.map((key) => key.id));
    const active = (data?.api_keys ?? []).filter((key) => !revokedIds.has(key.id));
    return [...locallyRevoked, ...active].sort(
      (a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime(),
    );
  }, [data?.api_keys, locallyRevoked]);

  const activeKeys = useMemo(() => allKeys.filter((key) => !key.revoked_at), [allKeys]);

  const counts = useMemo(() => {
    let secretKeys = 0;
    let publishableKeys = 0;
    for (const key of activeKeys) {
      if (isPublishable(key)) publishableKeys += 1;
      else secretKeys += 1;
    }
    return {
      active: activeKeys.length,
      revoked: allKeys.length - activeKeys.length,
      all: allKeys.length,
      secret: secretKeys,
      publishable: publishableKeys,
    };
  }, [activeKeys, allKeys.length]);

  const visibleKeys = useMemo(() => {
    const needle = query.trim().toLowerCase();
    return allKeys.filter((key) => {
      if (tab === "active" && key.revoked_at) return false;
      if (tab === "revoked" && !key.revoked_at) return false;
      if (!needle) return true;
      return key.name.toLowerCase().includes(needle) || key.prefix.toLowerCase().includes(needle);
    });
  }, [allKeys, tab, query]);

  const hasFilter = query.trim().length > 0 || tab !== "active";

  async function create(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!name.trim()) return;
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
      setTab("active");
      reload();
      notify(kind === "publishable" ? "Publishable key created." : "Secret key created.");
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
      setLocallyRevoked((previous) =>
        previous.some((key) => key.id === revokeTarget.id)
          ? previous
          : [{ ...revokeTarget, revoked_at: new Date().toISOString() }, ...previous],
      );
      notify(`${revokeTarget.name} was revoked.`);
      setRevokeTarget(null);
      reload();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not revoke the key.");
    } finally {
      setBusy(false);
    }
  }

  async function copyText(value: string, message: string, fallback: string) {
    try {
      await navigator.clipboard.writeText(value);
      notify(message);
      return true;
    } catch {
      setError(fallback);
      return false;
    }
  }

  async function copySecret() {
    const ok = await copyText(secret, "Key copied to clipboard.", "Copy failed. Select the key and copy it manually.");
    if (ok) setCopied(true);
  }

  async function copySnippet(value: string, label: string) {
    await copyText(value, `${label} copied.`, "Copy failed. Select the text and copy it manually.");
  }

  function closeSecret() {
    setSecret("");
    setCopied(false);
  }

  function clearFilters() {
    setQuery("");
    setTab("active");
  }

  return (
    <div className="kp-page">
      <header className="kp-header">
        <div className="kp-header-copy">
          <nav className="kp-breadcrumb" aria-label="Breadcrumb">
            <span>Developer Integrations</span>
            <ChevronRight size={13} aria-hidden="true" />
            <span aria-current="page">API keys</span>
          </nav>
          <h1>API keys</h1>
          <p>Keys are shown once, stored only as hashes, and can be revoked at any time.</p>
        </div>
        <div className="kp-header-actions">
          <button type="button" className="kp-btn kp-btn-outline" onClick={() => setQuickstartOpen(true)}>
            <Code2 size={15} aria-hidden="true" />
            API quickstart
          </button>
        </div>
      </header>

      <ErrorLine message={error} />

      <section className="kp-kpi-grid" aria-label="API key summary">
        <article className="kp-kpi">
          <div className="kp-kpi-body">
            <span className="kp-kpi-label">Active keys</span>
            <span className="kp-kpi-value">{counts.active}</span>
            <span className="kp-kpi-note">Ready to use in this workspace</span>
          </div>
          <span className="kp-kpi-icon" data-tone="emerald" aria-hidden="true">
            <KeyRound size={17} />
          </span>
        </article>
        <article className="kp-kpi">
          <div className="kp-kpi-body">
            <span className="kp-kpi-label">Secret keys</span>
            <span className="kp-kpi-value">{counts.secret}</span>
            <span className="kp-kpi-note">Server-side, prefix plx_</span>
          </div>
          <span className="kp-kpi-icon" data-tone="sky" aria-hidden="true">
            <Lock size={17} />
          </span>
        </article>
        <article className="kp-kpi">
          <div className="kp-kpi-body">
            <span className="kp-kpi-label">Publishable keys</span>
            <span className="kp-kpi-value">{counts.publishable}</span>
            <span className="kp-kpi-note">Hosted checkout, prefix pk_</span>
          </div>
          <span className="kp-kpi-icon" data-tone="violet" aria-hidden="true">
            <Globe size={17} />
          </span>
        </article>
      </section>

      <section className="kp-card" aria-label="Create a key">
        <div className="kp-card-head">
          <div>
            <h2>Create a key</h2>
            <p>Pick where the key will live, then give it a name you will recognise.</p>
          </div>
        </div>
        <form className="kp-form" onSubmit={create}>
          <fieldset className="kp-kind-fieldset">
            <legend className="kp-kind-legend">Key type</legend>
            <div className="kp-kind-grid">
              <label className="kp-kind-card" data-selected={kind === "secret" ? "true" : "false"}>
                <input
                  type="radio"
                  name="key-kind"
                  checked={kind === "secret"}
                  onChange={() => setKind("secret")}
                />
                <span className="kp-kind-icon" aria-hidden="true">
                  <Lock size={17} />
                </span>
                <span className="kp-kind-body">
                  <span className="kp-kind-title">
                    Secret key
                    <span className="kp-prefix-chip kp-prefix-emerald">plx_</span>
                  </span>
                  <span className="kp-kind-text">
                    Calls <code>POST /v1/verify</code> from your server. Never expose it in browser code.
                  </span>
                </span>
                <span className="kp-kind-radio" aria-hidden="true">
                  {kind === "secret" ? <Check size={13} /> : null}
                </span>
              </label>

              <label className="kp-kind-card" data-selected={kind === "publishable" ? "true" : "false"}>
                <input
                  type="radio"
                  name="key-kind"
                  checked={kind === "publishable"}
                  onChange={() => setKind("publishable")}
                />
                <span className="kp-kind-icon" aria-hidden="true">
                  <Globe size={17} />
                </span>
                <span className="kp-kind-body">
                  <span className="kp-kind-title">
                    Publishable key
                    <span className="kp-prefix-chip kp-prefix-sky">pk_</span>
                  </span>
                  <span className="kp-kind-text">
                    Safe for frontend checkout snippets. It can only open a hosted checkout window.
                  </span>
                </span>
                <span className="kp-kind-radio" aria-hidden="true">
                  {kind === "publishable" ? <Check size={13} /> : null}
                </span>
              </label>
            </div>
          </fieldset>

          <div className="kp-create-row">
            <label className="kp-name-field">
              <span className="kp-field-label">Key name</span>
              <input
                value={name}
                onChange={(event) => setName(event.target.value)}
                placeholder="Main store"
                minLength={1}
                maxLength={60}
                required
              />
            </label>
            <button type="submit" className="kp-btn kp-btn-primary kp-create-btn" disabled={busy || !name.trim()}>
              <KeyRound size={15} aria-hidden="true" />
              {busy ? "Creating…" : kind === "publishable" ? "Create publishable key" : "Create secret key"}
            </button>
          </div>

          <div className="kp-info">
            <ShieldCheck size={15} aria-hidden="true" />
            <p>
              Send a secret key to <code>POST /v1/verify</code> as{" "}
              <code>Authorization: Bearer plx_...</code>. A publishable key starts with <code>pk_</code> and goes in
              your page for the checkout snippet. Each key is refused at the other one&apos;s endpoint, so a leaked
              page key cannot verify a payment.
            </p>
          </div>
        </form>
      </section>

      <section className="kp-card" aria-label="API keys">
        <div className="kp-card-head">
          <div>
            <h2>Keys</h2>
            <p>Only a hash of each key is stored, so a lost key must be replaced.</p>
          </div>
          <div className="kp-tabs" role="tablist" aria-label="Key lifecycle">
            {KEY_TABS.map((item) => (
              <button
                key={item.id}
                type="button"
                role="tab"
                aria-selected={tab === item.id}
                className="kp-tab"
                onClick={() => setTab(item.id)}
              >
                {item.label}
                <span className="kp-tab-count">{counts[item.id]}</span>
              </button>
            ))}
          </div>
        </div>

        <div className="kp-toolbar" role="search">
          <label className="kp-search">
            <span className="sr-only">Search keys</span>
            <Search size={15} aria-hidden="true" />
            <input
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder="Filter by name or prefix..."
            />
          </label>
          {hasFilter ? (
            <button type="button" className="kp-clear" onClick={clearFilters}>
              Clear filters
            </button>
          ) : null}
          <span className="kp-hash-note">
            <ShieldCheck size={14} aria-hidden="true" />
            Stored as SHA-256 hashes
          </span>
        </div>

        {!data ? (
          <div className="kp-loading">
            <Loading label="Loading API keys" />
          </div>
        ) : allKeys.length === 0 ? (
          <div className="kp-empty">
            <span className="kp-empty-icon" aria-hidden="true">
              <KeyRound size={19} />
            </span>
            <strong>No API keys yet</strong>
            <p>Create a key above for your store. SwipPay stores only a hash, so a lost key must be replaced.</p>
          </div>
        ) : visibleKeys.length === 0 ? (
          <div className="kp-empty">
            <span className="kp-empty-icon" aria-hidden="true">
              <Search size={19} />
            </span>
            <strong>
              {query.trim()
                ? "No keys match your search"
                : tab === "active"
                  ? "No active keys"
                  : "No revoked keys"}
            </strong>
            <p>
              {query.trim()
                ? "Try a different name or prefix."
                : tab === "revoked"
                  ? "Keys you revoke will be listed here."
                  : "Create a new key above, or check the All tab."}
            </p>
            {hasFilter ? (
              <button type="button" className="kp-btn kp-btn-outline" onClick={clearFilters}>
                Clear filters
              </button>
            ) : null}
          </div>
        ) : (
          <>
            <div className="kp-table-wrap">
              <table className="kp-table" aria-label="API keys">
                <thead>
                  <tr>
                    <th scope="col">Key</th>
                    <th scope="col">Type &amp; scope</th>
                    <th scope="col">Last used</th>
                    <th scope="col">Created</th>
                    <th scope="col" className="kp-col-actions">
                      Actions
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {visibleKeys.map((key) => {
                    const meta = keyKindMeta(key);
                    const revoked = Boolean(key.revoked_at);
                    return (
                      <tr key={key.id}>
                        <td>
                          <div className="kp-key-cell">
                            <span className="kp-key-icon" data-kind={meta.kind} aria-hidden="true">
                              {meta.kind === "publishable" ? <Globe size={17} /> : <Lock size={17} />}
                            </span>
                            <div className="kp-key-info">
                              <div className="kp-key-name-row">
                                <span className="kp-key-name">{key.name}</span>
                                {revoked ? (
                                  <span className="kp-pill kp-pill-rose">Revoked</span>
                                ) : null}
                              </div>
                              <span className="kp-key-prefix">
                                <span className="kp-prefix-chip kp-prefix-mono">{key.prefix}…</span>
                                <button
                                  type="button"
                                  className="kp-copy-btn"
                                  aria-label={`Copy prefix for ${key.name}`}
                                  onClick={() =>
                                    void copyText(key.prefix, "Prefix copied.", "Could not copy the prefix.")
                                  }
                                >
                                  <Copy size={13} aria-hidden="true" />
                                </button>
                              </span>
                            </div>
                          </div>
                        </td>
                        <td>
                          <div className="kp-type-cell">
                            <span className={`kp-pill ${meta.kind === "publishable" ? "kp-pill-sky" : "kp-pill-emerald"}`}>
                              {meta.label}
                            </span>
                            <span className="kp-scope-caption">{meta.scope}</span>
                          </div>
                        </td>
                        <td>
                          {key.last_used_at ? (
                            <span className="kp-time">{formatDate(key.last_used_at)}</span>
                          ) : (
                            <span className="kp-time kp-muted">Never</span>
                          )}
                        </td>
                        <td>
                          <span className="kp-time">{formatDate(key.created_at)}</span>
                        </td>
                        <td className="kp-col-actions">
                          {revoked ? (
                            <span className="kp-revoked-note">No longer works</span>
                          ) : (
                            <button
                              type="button"
                              className="kp-revoke-btn"
                              onClick={() => setRevokeTarget(key)}
                              aria-label={`Revoke ${key.name}`}
                            >
                              <Trash2 size={13} aria-hidden="true" />
                              Revoke
                            </button>
                          )}
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
            <div className="kp-table-foot">
              <span>
                Showing {visibleKeys.length} of {allKeys.length} keys
              </span>
              <span className="kp-foot-note">
                <ShieldCheck size={13} aria-hidden="true" />
                Stored as SHA-256 hashes
              </span>
            </div>
          </>
        )}
      </section>

      <Dialog
        open={Boolean(secret)}
        title="Your new API key"
        onClose={closeSecret}
        actions={
          <>
            <Button variant="secondary" onClick={closeSecret}>
              I&apos;ve saved it
            </Button>
            <Button onClick={() => void copySecret()}>
              {copied ? "Copied" : "Copy key"}
            </Button>
          </>
        }
      >
        <div className="kp-reveal">
          <p className="kp-reveal-warning" role="alert">
            <TriangleAlert size={15} aria-hidden="true" />
            Copy this key now — shown once. SwipPay stores only its SHA-256 hash and cannot show it again.
          </p>
          <div className="kp-key-box">
            <code>{secret}</code>
            <button
              type="button"
              className="kp-key-box-copy"
              onClick={() => void copySecret()}
              aria-label="Copy API key"
            >
              {copied ? <Check size={15} /> : <Copy size={15} />}
              {copied ? "Copied" : "Copy"}
            </button>
          </div>
          <p className="kp-reveal-hint">
            {revealedKind === "publishable"
              ? "This key is meant to be visible in your page — it can only open a hosted checkout window."
              : "Keep this key on your server only. Never put it in browser code."}
          </p>
          <div className="kp-snippet">
            <div className="kp-snippet-head">
              <span>{revealedKind === "publishable" ? "Hosted checkout snippet" : "Verify request"}</span>
              <button
                type="button"
                className="kp-snippet-copy"
                onClick={() =>
                  void copySnippet(
                    usageSnippet(revealedKind, secret),
                    revealedKind === "publishable" ? "Checkout snippet" : "cURL snippet",
                  )
                }
              >
                <Copy size={13} aria-hidden="true" />
                Copy snippet
              </button>
            </div>
            <pre>{usageSnippet(revealedKind, secret)}</pre>
          </div>
        </div>
      </Dialog>

      <Dialog
        open={quickstartOpen}
        title="API quickstart"
        onClose={() => setQuickstartOpen(false)}
        actions={
          <Button variant="secondary" onClick={() => setQuickstartOpen(false)}>
            Close
          </Button>
        }
      >
        <div className="kp-reveal">
          <p className="kp-reveal-hint">
            Two ways to take a payment. Use a secret key (<code>plx_</code>) from your server to verify a TrxID, or a
            publishable key (<code>pk_</code>) in your page to open hosted checkout.
          </p>
          <div className="kp-snippet">
            <div className="kp-snippet-head">
              <span>POST /v1/verify — secret key (cURL)</span>
              <button
                type="button"
                className="kp-snippet-copy"
                onClick={() => void copySnippet(QUICKSTART_VERIFY, "cURL snippet")}
              >
                <Copy size={13} aria-hidden="true" />
                Copy
              </button>
            </div>
            <pre>{QUICKSTART_VERIFY}</pre>
          </div>
          <div className="kp-snippet">
            <div className="kp-snippet-head">
              <span>Hosted checkout — publishable key</span>
              <button
                type="button"
                className="kp-snippet-copy"
                onClick={() => void copySnippet(QUICKSTART_CHECKOUT, "Checkout snippet")}
              >
                <Copy size={13} aria-hidden="true" />
                Copy
              </button>
            </div>
            <pre>{QUICKSTART_CHECKOUT}</pre>
          </div>
        </div>
      </Dialog>

      <Dialog
        open={revokeTarget !== null}
        title="Revoke this API key?"
        onClose={() => setRevokeTarget(null)}
        actions={
          <>
            <Button variant="secondary" onClick={() => setRevokeTarget(null)} disabled={busy}>
              Keep it
            </Button>
            <Button variant="danger" onClick={revoke} disabled={busy}>
              {busy ? "Revoking…" : "Revoke the key"}
            </Button>
          </>
        }
      >
        <div className="kp-revoke-confirm">
          <div className="kp-revoke-target">
            <span className="kp-key-icon" data-kind={revokeTarget ? keyKindMeta(revokeTarget).kind : "secret"} aria-hidden="true">
              <KeyRound size={16} />
            </span>
            <div>
              <strong>{revokeTarget?.name}</strong>
              <span className="kp-prefix-chip kp-prefix-mono">{revokeTarget?.prefix}…</span>
            </div>
          </div>
          <p>
            {revokeTarget?.name} will stop working straight away: a server calling the verify API with it, or a shop
            page opening a checkout window with it, will start receiving 401 responses. This cannot be undone.
          </p>
        </div>
      </Dialog>

      {toast ? <Toast message={toast} tone={toast.startsWith("Could not") ? "error" : "success"} /> : null}
    </div>
  );
}
