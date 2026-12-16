"use client";

import { useEffect, useMemo, useState } from "react";
import type { ReactNode } from "react";

import { api } from "@/lib/api";
import { formatSince } from "@/lib/format";
import type { MerchantProvider, ProviderInfo, TrustedSender } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import {
  Badge,
  Button,
  Drawer,
  EmptyState,
  ErrorLine,
  Field,
  Input,
  Loading,
  Notice,
  Panel,
  Table,
} from "@/components/ui/Primitives";
import { ProviderLogo } from "@/components/ui/ProviderLogo";

type ProviderListResponse = {
  providers: MerchantProvider[];
  available: ProviderInfo[];
  catalog: ProviderInfo[];
};

type ProviderDetailResponse = {
  provider: MerchantProvider;
  catalog: ProviderInfo;
  senders: TrustedSender[];
  transactions: Array<{
    id: string;
    trx_id: string;
    amount_paisa: number;
    state: string;
    created_at: string;
  }>;
};

type ActivityEntry = {
  id: string;
  actor_type: string;
  actor_id: string;
  action: string;
  subject_type: string;
  subject_id: string;
  detail?: Record<string, unknown> | null;
  created_at: string;
};

type TestResult = {
  status: "success" | "warning" | "failure";
  provider: MerchantProvider;
  warnings: string[];
  failures: string[];
  parsed?: Record<string, unknown>;
};

function statusTone(status: string) {
  switch (status) {
    case "active":
      return "verified";
    case "inactive":
      return "neutral";
    case "setup_required":
      return "pending";
    case "needs_attention":
      return "fraud";
    default:
      return "neutral";
  }
}

function statusLabel(status: string) {
  switch (status) {
    case "active":
      return "Active";
    case "inactive":
      return "Inactive";
    case "setup_required":
      return "Setup required";
    case "needs_attention":
      return "Needs attention";
    default:
      return status;
  }
}

export function PaymentProvidersPanel() {
  const listState = useApi<ProviderListResponse>("/v1/payment-providers", "Could not load payment providers.");
  const [selectedProvider, setSelectedProvider] = useState<string | null>(null);
  const [detailRevision, setDetailRevision] = useState(0);
  const [detail, setDetail] = useState<ProviderDetailResponse | null>(null);
  const [detailError, setDetailError] = useState("");
  const [addOpen, setAddOpen] = useState(false);
  const [addSearch, setAddSearch] = useState("");
  const [addChoice, setAddChoice] = useState("");
  const [addName, setAddName] = useState("");
  const [actionError, setActionError] = useState("");
  const [statusFilter, setStatusFilter] = useState("all");

  const providers = useMemo(() => listState.data?.providers ?? [], [listState.data?.providers]);
  const available = useMemo(() => listState.data?.available ?? [], [listState.data?.available]);

  const filteredProviders = useMemo(() => {
    if (statusFilter === "all") return providers;
    return providers.filter((provider) => provider.status === statusFilter);
  }, [providers, statusFilter]);

  const stats = useMemo(() => {
    const total = providers.length;
    const active = providers.filter((provider) => provider.status === "active").length;
    const senders = providers.reduce((sum, provider) => sum + provider.trusted_sender_active, 0);
    const attention = providers.filter((provider) => provider.status === "needs_attention" || provider.status === "setup_required").length;
    return { total, active, senders, attention };
  }, [providers]);

  useEffect(() => {
    if (!selectedProvider) return;
    let active = true;
    void api<ProviderDetailResponse>(`/v1/payment-providers/${selectedProvider}`)
      .then((response) => {
        if (active) setDetail(response);
      })
      .catch((cause) => {
        if (active) setDetailError(cause instanceof Error ? cause.message : "Could not load this provider.");
      });
    return () => {
      active = false;
    };
  }, [selectedProvider, detailRevision]);

  async function addProvider() {
    if (!addChoice) return;
    setActionError("");
    try {
      await api("/v1/payment-providers", {
        method: "POST",
        body: { provider: addChoice, display_name: addName.trim() || undefined },
      });
      setAddOpen(false);
      setAddChoice("");
      setAddName("");
      setAddSearch("");
      listState.reload();
    } catch (error) {
      setActionError(error instanceof Error ? error.message : "Could not add provider.");
    }
  }

  async function updateProvider(provider: string, patch: { enabled?: boolean; display_name?: string }) {
    setActionError("");
    try {
      await api(`/v1/payment-providers/${provider}`, { method: "PATCH", body: patch });
      listState.reload();
      if (selectedProvider === provider) setDetailRevision((value) => value + 1);
    } catch (error) {
      setActionError(error instanceof Error ? error.message : "Could not update provider.");
    }
  }

  const availableFiltered = available.filter((provider) =>
    provider.display_name.toLowerCase().includes(addSearch.toLowerCase()) ||
    provider.provider.toLowerCase().includes(addSearch.toLowerCase()),
  );

  return (
    <div className="stack">
      <div className="page-heading">
        <div>
          <h1>Payment Providers</h1>
          <p>Manage supported payment providers, trusted senders and payment message configurations.</p>
        </div>
        <Button onClick={() => setAddOpen(true)}>Add Provider</Button>
      </div>

      <div className="stat-row">
        <button type="button" className="stat-pill" onClick={() => setStatusFilter("all")}>
          <span>Total Providers</span>
          <strong>{stats.total}</strong>
        </button>
        <button type="button" className="stat-pill" onClick={() => setStatusFilter("active")}>
          <span>Active Providers</span>
          <strong>{stats.active}</strong>
        </button>
        <button type="button" className="stat-pill" onClick={() => setStatusFilter("all")}>
          <span>Connected Senders</span>
          <strong>{stats.senders}</strong>
        </button>
        <button type="button" className="stat-pill" onClick={() => setStatusFilter("needs_attention")}>
          <span>Providers Needing Attention</span>
          <strong>{stats.attention}</strong>
        </button>
      </div>

      <ErrorLine message={listState.error || actionError} />

      {!listState.data ? (
        <Loading label="Loading payment providers" />
      ) : filteredProviders.length === 0 ? (
        <EmptyState title="No payment providers configured yet">
          Add a provider to start recognizing payment messages.
        </EmptyState>
      ) : (
        <Panel title="Configured providers" description="Each provider row reflects backend configuration and trusted sender state.">
          <Table label="Payment providers">
            <thead>
              <tr>
                <th scope="col">Provider</th>
                <th scope="col">Status</th>
                <th scope="col">Trusted senders</th>
                <th scope="col">Transactions</th>
                <th scope="col">Last activity</th>
                <th scope="col">Actions</th>
              </tr>
            </thead>
            <tbody>
              {filteredProviders.map((provider) => (
                <tr key={provider.id}>
                  <td>
                    <div className="provider-row">
                      <ProviderLogo provider={provider.provider} size={24} />
                      <div>
                        <strong>{provider.display_name}</strong>
                        <p className="data-meta">{provider.provider}</p>
                      </div>
                    </div>
                  </td>
                  <td>
                    <Badge tone={statusTone(provider.status)}>{statusLabel(provider.status)}</Badge>
                  </td>
                  <td className="numeric">
                    {provider.trusted_sender_active} / {provider.trusted_sender_count}
                  </td>
                  <td className="numeric">{provider.transaction_count}</td>
                  <td>{provider.last_activity_at ? formatSince(provider.last_activity_at) : "No activity"}</td>
                  <td>
                    <div className="row-actions">
                      <Button size="sm" variant="secondary" onClick={() => { setDetailError(""); setSelectedProvider(provider.provider); }}>
                        Open
                      </Button>
                      <Button
                        size="sm"
                        variant="quiet"
                        onClick={() => updateProvider(provider.provider, { enabled: !provider.enabled })}
                      >
                        {provider.enabled ? "Disable" : "Enable"}
                      </Button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </Table>
        </Panel>
      )}

      <Drawer open={addOpen} title="Add provider" onClose={() => setAddOpen(false)}>
        <div className="stack">
          <Field label="Search providers">
            <Input value={addSearch} onChange={(event) => setAddSearch(event.target.value)} placeholder="Search providers" />
          </Field>
          <div className="provider-choice-list">
            {availableFiltered.map((provider) => (
              <button
                key={provider.provider}
                type="button"
                className={addChoice === provider.provider ? "provider-choice is-selected" : "provider-choice"}
                onClick={() => setAddChoice(provider.provider)}
              >
                <ProviderLogo provider={provider.provider} size={22} />
                <span>{provider.display_name}</span>
              </button>
            ))}
            {availableFiltered.length === 0 ? <p className="data-meta">No providers available to add.</p> : null}
          </div>
          <Field label="Display name (optional)">
            <Input value={addName} onChange={(event) => setAddName(event.target.value)} placeholder="Custom display name" />
          </Field>
          <div className="row-actions">
            <Button onClick={addProvider} disabled={!addChoice}>
              Add Provider
            </Button>
            <Button variant="secondary" onClick={() => setAddOpen(false)}>
              Cancel
            </Button>
          </div>
        </div>
      </Drawer>

      <ProviderDrawer
        key={selectedProvider ?? "closed"}
        providerKey={selectedProvider}
        detail={detail}
        loading={selectedProvider !== null && detail === null && !detailError}
        error={detailError}
        onClose={() => { setSelectedProvider(null); setDetail(null); setDetailError(""); }}
        onReload={() => setDetailRevision((value) => value + 1)}
        onUpdate={updateProvider}
        onListReload={listState.reload}
      />
    </div>
  );
}

function ProviderDrawer({
  providerKey,
  detail,
  loading,
  error,
  onClose,
  onReload,
  onUpdate,
  onListReload,
}: {
  providerKey: string | null;
  detail: ProviderDetailResponse | null;
  loading: boolean;
  error: string;
  onClose: () => void;
  onReload: () => void;
  onUpdate: (provider: string, patch: { enabled?: boolean; display_name?: string }) => Promise<void>;
  onListReload: () => void;
}) {
  const [senderId, setSenderId] = useState("");
  const [senderNote, setSenderNote] = useState("");
  const [editingSender, setEditingSender] = useState<TrustedSender | null>(null);
  const [sampleMessage, setSampleMessage] = useState("");
  const [testResult, setTestResult] = useState<TestResult | null>(null);
  const [testError, setTestError] = useState("");
  const [testLoading, setTestLoading] = useState(false);
  const [activity, setActivity] = useState<ActivityEntry[]>([]);
  const [activityError, setActivityError] = useState("");

  useEffect(() => {
    if (!providerKey) return;
    void (async () => {
      try {
        const response = await api<{ activity: ActivityEntry[] }>(`/v1/payment-providers/${providerKey}/activity`);
        setActivity(response.activity ?? []);
      } catch (cause) {
        setActivityError(cause instanceof Error ? cause.message : "Could not load activity.");
      }
    })();
  }, [providerKey, detail]);

  async function addSender() {
    if (!providerKey || !senderId.trim()) return;
    try {
      await api(`/v1/payment-providers/${providerKey}/senders`, {
        method: "POST",
        body: { sender_id: senderId.trim(), note: senderNote.trim() || undefined },
      });
      setSenderId("");
      setSenderNote("");
      onReload();
      onListReload();
    } catch (error) {
      setTestError(error instanceof Error ? error.message : "Could not add sender.");
    }
  }

  async function saveSender() {
    if (!providerKey || !editingSender) return;
    try {
      await api(`/v1/payment-providers/${providerKey}/senders/${editingSender.id}`, {
        method: "PATCH",
        body: { sender_id: senderId.trim() || undefined, note: senderNote.trim() || undefined },
      });
      setEditingSender(null);
      setSenderId("");
      setSenderNote("");
      onReload();
      onListReload();
    } catch (error) {
      setTestError(error instanceof Error ? error.message : "Could not update sender.");
    }
  }

  async function setSenderStatus(sender: TrustedSender, status: "active" | "disabled") {
    if (!providerKey) return;
    try {
      await api(`/v1/payment-providers/${providerKey}/senders/${sender.id}/status`, {
        method: "POST",
        body: { status },
      });
      onReload();
      onListReload();
    } catch (error) {
      setTestError(error instanceof Error ? error.message : "Could not update sender.");
    }
  }

  async function removeSender(sender: TrustedSender) {
    if (!providerKey) return;
    if (!window.confirm(`Remove trusted sender ${sender.sender_id}?`)) return;
    try {
      await api(`/v1/payment-providers/${providerKey}/senders/${sender.id}`, { method: "DELETE" });
      onReload();
      onListReload();
    } catch (error) {
      setTestError(error instanceof Error ? error.message : "Could not remove sender.");
    }
  }

  async function runTest() {
    if (!providerKey) return;
    setTestLoading(true);
    setTestError("");
    try {
      const response = await api<TestResult>(`/v1/payment-providers/${providerKey}/test`, {
        method: "POST",
        body: { sample_message: sampleMessage.trim() || undefined },
      });
      setTestResult(response);
      onReload();
      onListReload();
    } catch (error) {
      setTestError(error instanceof Error ? error.message : "Could not test configuration.");
    } finally {
      setTestLoading(false);
    }
  }

  return (
    <Drawer open={providerKey !== null} title={detail?.provider.display_name ?? "Provider"} onClose={onClose}>
      {loading ? <Loading label="Loading provider" /> : null}
      <ErrorLine message={error || testError} />
      {detail ? (
        <div className="stack">
          <div className="provider-detail-head">
            <ProviderLogo provider={detail.provider.provider} size={34} />
            <div>
              <h2>{detail.provider.display_name}</h2>
              <p className="data-meta">{detail.provider.provider}</p>
            </div>
            <Badge tone={statusTone(detail.provider.status)}>{statusLabel(detail.provider.status)}</Badge>
          </div>

          <div className="row-actions">
            <Button
              size="sm"
              variant="secondary"
              onClick={() => onUpdate(detail.provider.provider, { enabled: !detail.provider.enabled })}
            >
              {detail.provider.enabled ? "Disable" : "Enable"}
            </Button>
            <Button size="sm" variant="secondary" onClick={() => onUpdate(detail.provider.provider, { display_name: detail.provider.display_name })}>
              Save name
            </Button>
          </div>

          <Panel title="Configuration summary">
            <KeyValueBlock
              items={[
                { label: "Status", value: statusLabel(detail.provider.status) },
                { label: "Enabled", value: detail.provider.enabled ? "Yes" : "No" },
                { label: "Parser version", value: detail.provider.parser_version },
                { label: "Trusted senders", value: `${detail.provider.trusted_sender_active} active / ${detail.provider.trusted_sender_count} total` },
                { label: "Transactions", value: String(detail.provider.transaction_count) },
                { label: "Last tested", value: detail.provider.last_tested_at ? formatSince(detail.provider.last_tested_at) : "Never" },
                { label: "Last test", value: detail.provider.last_test_status || "Not tested" },
                { label: "Catalog confirmed", value: detail.catalog.confirmed ? "Yes" : "No (parser unconfirmed)" },
              ]}
            />
            {detail.catalog.notes ? <p className="data-meta">{detail.catalog.notes}</p> : null}
          </Panel>

          <Panel title="Trusted Senders" description="Trusted sender identities used for message recognition.">
            {detail.senders.length === 0 ? (
              <EmptyState title="No trusted sender configured">
                Add a trusted sender before this provider can recognize trusted messages.
              </EmptyState>
            ) : (
              <Table label="Trusted senders">
                <thead>
                  <tr>
                    <th scope="col">Sender</th>
                    <th scope="col">Status</th>
                    <th scope="col">Confidence</th>
                    <th scope="col">Messages</th>
                    <th scope="col">Actions</th>
                  </tr>
                </thead>
                <tbody>
                  {detail.senders.map((sender) => (
                    <tr key={sender.id}>
                      <td>
                        <strong className="mono">{sender.sender_id}</strong>
                        {sender.note ? <p className="data-meta">{sender.note}</p> : null}
                      </td>
                      <td>
                        <Badge tone={sender.status === "active" ? "verified" : "neutral"}>
                          {sender.status === "active" ? "Active" : "Disabled"}
                        </Badge>
                      </td>
                      <td>{sender.provider_confidence}</td>
                      <td className="numeric">{sender.message_count}</td>
                      <td>
                        <div className="row-actions">
                          <Button
                            size="sm"
                            variant="quiet"
                            onClick={() => {
                              setEditingSender(sender);
                              setSenderId(sender.sender_id);
                              setSenderNote(sender.note ?? "");
                            }}
                          >
                            Edit
                          </Button>
                          <Button
                            size="sm"
                            variant="quiet"
                            onClick={() => setSenderStatus(sender, sender.status === "active" ? "disabled" : "active")}
                          >
                            {sender.status === "active" ? "Disable" : "Activate"}
                          </Button>
                          <Button size="sm" variant="quiet" onClick={() => removeSender(sender)}>
                            Remove
                          </Button>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </Table>
            )}

            <div className="tx-review-form">
              <Field label="Sender ID">
                <Input value={senderId} onChange={(event) => setSenderId(event.target.value)} placeholder="bKash or phone sender" />
              </Field>
              <Field label="Note">
                <Input value={senderNote} onChange={(event) => setSenderNote(event.target.value)} placeholder="Optional note" />
              </Field>
              <div className="row-actions">
                {editingSender ? (
                  <>
                    <Button size="sm" onClick={saveSender}>Save sender</Button>
                    <Button size="sm" variant="secondary" onClick={() => { setEditingSender(null); setSenderId(""); setSenderNote(""); }}>
                      Cancel
                    </Button>
                  </>
                ) : (
                  <Button size="sm" onClick={addSender}>Add trusted sender</Button>
                )}
              </div>
            </div>
          </Panel>

          <Panel title="Message recognition test" description="Test a sample message without creating a transaction.">
            <Field label="Sample message">
              <textarea
                className="input"
                rows={5}
                value={sampleMessage}
                onChange={(event) => setSampleMessage(event.target.value)}
                placeholder="Paste a legitimate test message here"
              />
            </Field>
            <Button onClick={runTest} disabled={testLoading}>
              {testLoading ? "Testing..." : "Test configuration"}
            </Button>
            {testResult ? (
              <div className="stack">
                <Badge tone={testResult.status === "success" ? "verified" : testResult.status === "warning" ? "pending" : "fraud"}>
                  {testResult.status}
                </Badge>
                {testResult.warnings.map((warning) => (
                  <Notice key={warning}>{warning}</Notice>
                ))}
                {testResult.failures.map((failure) => (
                  <Notice key={failure}>{failure}</Notice>
                ))}
                {testResult.parsed ? (
                  <KeyValueBlock
                    items={Object.entries(testResult.parsed).map(([key, value]) => ({
                      label: key,
                      value: String(value),
                    }))}
                  />
                ) : null}
              </div>
            ) : null}
          </Panel>

          <Panel title="Recent transactions">
            {(detail.transactions ?? []).length === 0 ? (
              <EmptyState title="No transactions yet">Transactions for this provider will appear here.</EmptyState>
            ) : (
              <ul className="record-list">
                {detail.transactions.map((transaction) => (
                  <li className="record" key={transaction.id}>
                    <div className="record-top">
                      <span className="record-title mono">{transaction.trx_id || "no TrxID"}</span>
                      <Badge tone="neutral">{transaction.state}</Badge>
                    </div>
                    <p className="record-meta">
                      {transaction.amount_paisa ? `${transaction.amount_paisa} paisa` : "amount not read"} · {formatSince(transaction.created_at)}
                    </p>
                  </li>
                ))}
              </ul>
            )}
          </Panel>

          <Panel title="Activity history">
            <ErrorLine message={activityError} />
            {activity.length === 0 ? (
              <EmptyState title="No activity yet">Provider changes will be recorded here.</EmptyState>
            ) : (
              <ul className="record-list">
                {activity.map((entry) => (
                  <li className="record" key={entry.id}>
                    <div className="record-top">
                      <span className="record-title">{entry.action}</span>
                      <span className="data-meta">{formatSince(entry.created_at)}</span>
                    </div>
                    <p className="record-meta">{entry.actor_type} {entry.actor_id}</p>
                  </li>
                ))}
              </ul>
            )}
          </Panel>
        </div>
      ) : null}
    </Drawer>
  );
}

function KeyValueBlock({ items }: { items: { label: string; value: ReactNode }[] }) {
  return (
    <dl className="kv-list">
      {items.map((item) => (
        <div className="kv-row" key={item.label}>
          <dt>{item.label}</dt>
          <dd>{item.value}</dd>
        </div>
      ))}
    </dl>
  );
}
