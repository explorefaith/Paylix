"use client";

import { useEffect, useMemo, useState } from "react";
import {
  Activity,
  Check,
  ChevronRight,
  FlaskConical,
  Pencil,
  Plus,
  Power,
  RefreshCw,
  Search,
  Send,
  ShieldCheck,
  Trash2,
  TriangleAlert,
  WalletCards,
} from "lucide-react";

import { api } from "@/lib/api";
import { formatBDT, formatDate, formatSince } from "@/lib/format";
import type { MerchantProvider, ProviderInfo, TrustedSender } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import { Dialog, Drawer, ErrorLine, Loading, Toast } from "@/components/ui/Primitives";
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
  warnings?: string[];
  failures?: string[];
  parsed?: Record<string, unknown>;
};

type StatusTab = "all" | "active" | "attention" | "inactive";

function matchesTab(provider: MerchantProvider, tab: StatusTab) {
  switch (tab) {
    case "active":
      return provider.status === "active";
    case "attention":
      return provider.status === "needs_attention" || provider.status === "setup_required";
    case "inactive":
      return provider.status === "inactive";
    default:
      return true;
  }
}

function statusTone(status: string) {
  switch (status) {
    case "active":
      return "emerald";
    case "setup_required":
      return "amber";
    case "needs_attention":
      return "rose";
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

function confidenceLabel(confidence: string) {
  switch (confidence) {
    case "confirmed":
      return "Confirmed";
    case "catalog":
      return "Catalog match";
    default:
      return "Unconfirmed";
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
  const [addError, setAddError] = useState("");
  const [addBusy, setAddBusy] = useState(false);
  const [actionError, setActionError] = useState("");
  const [toggling, setToggling] = useState("");
  const [tab, setTab] = useState<StatusTab>("all");
  const [query, setQuery] = useState("");
  const [toast, setToast] = useState("");

  const providers = useMemo(() => listState.data?.providers ?? [], [listState.data?.providers]);
  const available = useMemo(() => listState.data?.available ?? [], [listState.data?.available]);

  const counts = useMemo(() => {
    const total = providers.length;
    const active = providers.filter((provider) => matchesTab(provider, "active")).length;
    const attention = providers.filter((provider) => matchesTab(provider, "attention")).length;
    const inactive = providers.filter((provider) => matchesTab(provider, "inactive")).length;
    const senders = providers.reduce((sum, provider) => sum + (provider.trusted_sender_active ?? 0), 0);
    return { total, active, attention, inactive, senders };
  }, [providers]);

  const filteredProviders = useMemo(() => {
    const needle = query.trim().toLowerCase();
    return providers.filter((provider) => {
      if (!matchesTab(provider, tab)) return false;
      if (!needle) return true;
      return (
        provider.display_name.toLowerCase().includes(needle) ||
        String(provider.provider).toLowerCase().includes(needle)
      );
    });
  }, [providers, tab, query]);

  const tabs: { id: StatusTab; label: string; count: number }[] = [
    { id: "all", label: "All", count: counts.total },
    { id: "active", label: "Active", count: counts.active },
    { id: "attention", label: "Needs attention", count: counts.attention },
    { id: "inactive", label: "Inactive", count: counts.inactive },
  ];

  const hasFilter = query.trim().length > 0 || tab !== "all";

  function notify(message: string) {
    setToast("");
    window.setTimeout(() => setToast(message), 10);
  }

  const availableFiltered = useMemo(() => {
    const needle = addSearch.trim().toLowerCase();
    return available.filter(
      (provider) =>
        provider.display_name.toLowerCase().includes(needle) ||
        String(provider.provider).toLowerCase().includes(needle),
    );
  }, [available, addSearch]);

  useEffect(() => {
    if (!selectedProvider) return;
    let active = true;
    void api<ProviderDetailResponse>(`/v1/payment-providers/${selectedProvider}`)
      .then((response) => {
        if (!active) return;
        setDetail(response);
        setDetailError("");
      })
      .catch((cause) => {
        if (!active) return;
        setDetailError(cause instanceof Error ? cause.message : "Could not load this provider.");
      });
    return () => {
      active = false;
    };
  }, [selectedProvider, detailRevision]);

  function openProvider(provider: MerchantProvider) {
    setActionError("");
    setDetail(null);
    setDetailError("");
    setSelectedProvider(String(provider.provider));
  }

  function closeProvider() {
    setSelectedProvider(null);
    setDetail(null);
    setDetailError("");
    setActionError("");
  }

  function openAdd() {
    setAddOpen(true);
    setAddSearch("");
    setAddChoice("");
    setAddName("");
    setAddError("");
  }

  function closeAdd() {
    if (addBusy) return;
    setAddOpen(false);
    setAddError("");
  }

  async function addProvider() {
    if (!addChoice || addBusy) return;
    setAddBusy(true);
    setAddError("");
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
      notify("Provider added.");
    } catch (error) {
      setAddError(error instanceof Error ? error.message : "Could not add the provider.");
    } finally {
      setAddBusy(false);
    }
  }

  async function updateProvider(
    provider: string,
    patch: { enabled?: boolean; display_name?: string },
  ): Promise<boolean> {
    setActionError("");
    try {
      await api(`/v1/payment-providers/${provider}`, { method: "PATCH", body: patch });
      listState.reload();
      if (selectedProvider === provider) setDetailRevision((value) => value + 1);
      notify(
        patch.display_name !== undefined
          ? "Display name saved."
          : patch.enabled
            ? "Provider enabled."
            : "Provider disabled.",
      );
      return true;
    } catch (error) {
      const message = error instanceof Error ? error.message : "Could not update the provider.";
      setActionError(message);
      notify(message);
      return false;
    }
  }

  async function toggleProvider(provider: MerchantProvider) {
    setToggling(String(provider.provider));
    await updateProvider(String(provider.provider), { enabled: !provider.enabled });
    setToggling("");
  }

  function clearFilters() {
    setQuery("");
    setTab("all");
  }

  return (
    <div className="pp-page">
      <header className="pp-header">
        <div className="pp-header-copy">
          <nav className="pp-breadcrumb" aria-label="Breadcrumb">
            <span>Payment Management</span>
            <ChevronRight size={13} aria-hidden="true" />
            <span aria-current="page">Payment providers</span>
          </nav>
          <h1>Payment Providers</h1>
          <p>Manage supported payment providers, trusted senders and payment message configurations.</p>
        </div>
        <div className="pp-header-actions">
          <button type="button" className="pp-btn pp-btn-primary" onClick={openAdd}>
            <Plus size={15} aria-hidden="true" />
            Add Provider
          </button>
        </div>
      </header>

      <ErrorLine message={listState.error || (!selectedProvider ? actionError : "")} />

      <section className="pp-kpi-grid" aria-label="Payment provider summary">
        <article className="pp-kpi">
          <div className="pp-kpi-body">
            <span className="pp-kpi-label">Total Providers</span>
            <span className="pp-kpi-value">{counts.total}</span>
            <span className="pp-kpi-note">Configured in this workspace</span>
          </div>
          <span className="pp-kpi-icon" data-tone="emerald" aria-hidden="true">
            <WalletCards size={17} />
          </span>
        </article>
        <article className="pp-kpi">
          <div className="pp-kpi-body">
            <span className="pp-kpi-label">Active Providers</span>
            <span className="pp-kpi-value">{counts.active}</span>
            <span className="pp-kpi-note">Enabled and ready to recognize payments</span>
          </div>
          <span className="pp-kpi-icon" data-tone="sky" aria-hidden="true">
            <ShieldCheck size={17} />
          </span>
        </article>
        <article className="pp-kpi">
          <div className="pp-kpi-body">
            <span className="pp-kpi-label">Connected Senders</span>
            <span className="pp-kpi-value">{counts.senders}</span>
            <span className="pp-kpi-note">Trusted senders marked active</span>
          </div>
          <span className="pp-kpi-icon" data-tone="violet" aria-hidden="true">
            <Send size={17} />
          </span>
        </article>
        <article className="pp-kpi">
          <div className="pp-kpi-body">
            <span className="pp-kpi-label">Providers Needing Attention</span>
            <span className="pp-kpi-value">{counts.attention}</span>
            <span className="pp-kpi-note">Setup required or failing checks</span>
          </div>
          <span className="pp-kpi-icon" data-tone="amber" aria-hidden="true">
            <TriangleAlert size={17} />
          </span>
        </article>
      </section>

      <section className="pp-card" aria-label="Configured providers">
        <div className="pp-card-head">
          <div>
            <h2>Configured providers</h2>
            <p>Each row shows the server configuration and trusted sender state.</p>
          </div>
          <div className="pp-tabs" role="tablist" aria-label="Provider status">
            {tabs.map((item) => (
              <button
                key={item.id}
                type="button"
                role="tab"
                aria-selected={tab === item.id}
                className="pp-tab"
                onClick={() => setTab(item.id)}
              >
                {item.label}
                <span className="pp-tab-count">{item.count}</span>
              </button>
            ))}
          </div>
        </div>

        <div className="pp-toolbar" role="search">
          <label className="pp-search">
            <span className="sr-only">Search providers</span>
            <Search size={15} aria-hidden="true" />
            <input
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder="Filter by provider name..."
            />
          </label>
          {hasFilter ? (
            <button type="button" className="pp-clear" onClick={clearFilters}>
              Clear filters
            </button>
          ) : null}
          <span className="pp-toolbar-note">
            <ShieldCheck size={14} aria-hidden="true" />
            Changes are recorded in the activity log
          </span>
        </div>

        {!listState.data && listState.error ? (
          <div className="pp-error-state" role="alert">
            <span className="pp-empty-icon" aria-hidden="true">
              <TriangleAlert size={19} />
            </span>
            <strong>Could not load payment providers</strong>
            <p>{listState.error}</p>
            <button type="button" className="pp-btn pp-btn-outline" onClick={() => listState.reload()}>
              <RefreshCw size={14} aria-hidden="true" />
              Try again
            </button>
          </div>
        ) : !listState.data ? (
          <div className="pp-loading">
            <Loading label="Loading payment providers" />
          </div>
        ) : providers.length === 0 ? (
          <div className="pp-empty">
            <span className="pp-empty-icon" aria-hidden="true">
              <WalletCards size={19} />
            </span>
            <strong>No payment providers configured yet</strong>
            <p>Add a provider to start recognizing payment messages from trusted senders.</p>
            <button type="button" className="pp-btn pp-btn-primary" onClick={openAdd}>
              <Plus size={15} aria-hidden="true" />
              Add Provider
            </button>
          </div>
        ) : filteredProviders.length === 0 ? (
          <div className="pp-empty">
            <span className="pp-empty-icon" aria-hidden="true">
              <Search size={19} />
            </span>
            <strong>No providers match your filters</strong>
            <p>Try a different name or status.</p>
            {hasFilter ? (
              <button type="button" className="pp-btn pp-btn-outline" onClick={clearFilters}>
                Clear filters
              </button>
            ) : null}
          </div>
        ) : (
          <>
            <div className="pp-table-wrap">
              <table className="pp-table" aria-label="Payment providers">
                <thead>
                  <tr>
                    <th scope="col">Provider</th>
                    <th scope="col">Status</th>
                    <th scope="col">Trusted senders</th>
                    <th scope="col">Transactions</th>
                    <th scope="col">Last activity</th>
                    <th scope="col" className="pp-col-actions">
                      Actions
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {filteredProviders.map((provider) => {
                    const key = String(provider.provider);
                    const busy = toggling === key;
                    return (
                      <tr key={provider.id}>
                        <td>
                          <div className="pp-provider-cell">
                            <span className="pp-provider-logo" aria-hidden="true">
                              <ProviderLogo provider={provider.provider} size={22} />
                            </span>
                            <div className="pp-provider-info">
                              <div className="pp-provider-name-row">
                                <span className="pp-provider-name">{provider.display_name}</span>
                                {!provider.enabled ? <span className="pp-pill pp-pill-neutral">Disabled</span> : null}
                              </div>
                              <span className="pp-provider-id">{key}</span>
                            </div>
                          </div>
                        </td>
                        <td>
                          <span className={`pp-pill pp-pill-${statusTone(provider.status)}`}>
                            {statusLabel(provider.status)}
                          </span>
                        </td>
                        <td className="pp-numeric">
                          {provider.trusted_sender_active} / {provider.trusted_sender_count}
                        </td>
                        <td className="pp-numeric">{provider.transaction_count}</td>
                        <td>
                          {provider.last_activity_at ? (
                            <span className="pp-time" title={formatDate(provider.last_activity_at)}>
                              {formatSince(provider.last_activity_at)}
                            </span>
                          ) : (
                            <span className="pp-time pp-muted">No activity</span>
                          )}
                        </td>
                        <td className="pp-col-actions">
                          <div className="pp-row-actions">
                            <button
                              type="button"
                              className="pp-action-btn"
                              onClick={() => openProvider(provider)}
                            >
                              Manage
                            </button>
                            <button
                              type="button"
                              className="pp-action-btn"
                              disabled={busy}
                              onClick={() => void toggleProvider(provider)}
                            >
                              {busy ? "Saving..." : provider.enabled ? "Disable" : "Enable"}
                            </button>
                          </div>
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
            <div className="pp-table-foot">
              <span>
                Showing {filteredProviders.length} of {counts.total} providers
              </span>
              <span className="pp-foot-note">
                <ShieldCheck size={13} aria-hidden="true" />
                Changes are recorded in the activity log
              </span>
            </div>
          </>
        )}
      </section>

      <Drawer open={addOpen} title="Add provider" onClose={closeAdd}>
        <div className="pp-add-form">
          <ErrorLine message={addError} />
          <label className="pp-search pp-drawer-search">
            <span className="sr-only">Search providers</span>
            <Search size={15} aria-hidden="true" />
            <input
              value={addSearch}
              onChange={(event) => setAddSearch(event.target.value)}
              placeholder="Search providers"
            />
          </label>
          {availableFiltered.length === 0 ? (
            <p className="pp-muted-note">
              {available.length === 0
                ? "All supported providers are already configured."
                : "No providers match your search."}
            </p>
          ) : (
            <div className="pp-choice-list" role="radiogroup" aria-label="Supported providers">
              {availableFiltered.map((provider) => {
                const selected = addChoice === String(provider.provider);
                return (
                  <button
                    key={provider.provider}
                    type="button"
                    role="radio"
                    aria-checked={selected}
                    className="pp-choice"
                    data-selected={selected ? "true" : "false"}
                    onClick={() => setAddChoice(String(provider.provider))}
                  >
                    <ProviderLogo provider={provider.provider} size={22} />
                    <span className="pp-choice-body">
                      <span className="pp-choice-name">{provider.display_name}</span>
                      <span className="pp-choice-meta">{String(provider.provider)}</span>
                    </span>
                    <span className="pp-choice-radio" aria-hidden="true">
                      {selected ? <Check size={13} /> : null}
                    </span>
                  </button>
                );
              })}
            </div>
          )}
          <label className="pp-field">
            <span className="pp-field-label">Display name (optional)</span>
            <input
              value={addName}
              onChange={(event) => setAddName(event.target.value)}
              placeholder="Custom display name"
              maxLength={60}
            />
          </label>
          <div className="pp-drawer-actions">
            <button
              type="button"
              className="pp-btn pp-btn-primary"
              onClick={() => void addProvider()}
              disabled={!addChoice || addBusy}
            >
              {addBusy ? "Adding..." : "Add Provider"}
            </button>
            <button type="button" className="pp-btn pp-btn-outline" onClick={closeAdd} disabled={addBusy}>
              Cancel
            </button>
          </div>
        </div>
      </Drawer>

      <ProviderDrawer
        key={selectedProvider ?? "closed"}
        providerKey={selectedProvider}
        detail={detail}
        loading={selectedProvider !== null && detail === null && !detailError}
        error={detailError || (selectedProvider ? actionError : "")}
        onClose={closeProvider}
        onReload={() => {
          setDetailError("");
          setActionError("");
          setDetailRevision((value) => value + 1);
        }}
        onUpdate={updateProvider}
        onListReload={listState.reload}
        onNotify={notify}
      />

      {toast ? <Toast message={toast} tone={toast.startsWith("Could not") ? "error" : "success"} /> : null}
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
  onNotify,
}: {
  providerKey: string | null;
  detail: ProviderDetailResponse | null;
  loading: boolean;
  error: string;
  onClose: () => void;
  onReload: () => void;
  onUpdate: (provider: string, patch: { enabled?: boolean; display_name?: string }) => Promise<boolean>;
  onListReload: () => void;
  onNotify: (message: string) => void;
}) {
  const [senderId, setSenderId] = useState("");
  const [senderNote, setSenderNote] = useState("");
  const [editingSender, setEditingSender] = useState<TrustedSender | null>(null);
  const [removeTarget, setRemoveTarget] = useState<TrustedSender | null>(null);
  const [senderError, setSenderError] = useState("");
  const [senderBusy, setSenderBusy] = useState(false);
  const [sampleMessage, setSampleMessage] = useState("");
  const [testResult, setTestResult] = useState<TestResult | null>(null);
  const [testError, setTestError] = useState("");
  const [testLoading, setTestLoading] = useState(false);
  const [activity, setActivity] = useState<ActivityEntry[]>([]);
  const [activityError, setActivityError] = useState("");
  const [nameDraft, setNameDraft] = useState<string | null>(null);
  const [savingName, setSavingName] = useState(false);
  const [togglingProvider, setTogglingProvider] = useState(false);
  const shownName = nameDraft ?? detail?.provider.display_name ?? "";

  useEffect(() => {
    if (!providerKey) return;
    let active = true;
    void api<{ activity: ActivityEntry[] }>(`/v1/payment-providers/${providerKey}/activity`)
      .then((response) => {
        if (!active) return;
        setActivity(response.activity ?? []);
        setActivityError("");
      })
      .catch((cause) => {
        if (active) setActivityError(cause instanceof Error ? cause.message : "Could not load activity.");
      });
    return () => {
      active = false;
    };
  }, [providerKey, detail]);

  function resetSenderForm() {
    setEditingSender(null);
    setSenderId("");
    setSenderNote("");
    setSenderError("");
  }

  async function addSender() {
    if (!providerKey) return;
    if (!senderId.trim()) {
      setSenderError("Enter a sender ID.");
      return;
    }
    setSenderBusy(true);
    setSenderError("");
    try {
      await api(`/v1/payment-providers/${providerKey}/senders`, {
        method: "POST",
        body: { sender_id: senderId.trim(), note: senderNote.trim() || undefined },
      });
      setSenderId("");
      setSenderNote("");
      onReload();
      onListReload();
      onNotify("Trusted sender added.");
    } catch (error) {
      setSenderError(error instanceof Error ? error.message : "Could not add the sender.");
    } finally {
      setSenderBusy(false);
    }
  }

  async function saveSender() {
    if (!providerKey || !editingSender) return;
    if (!senderId.trim()) {
      setSenderError("Enter a sender ID.");
      return;
    }
    setSenderBusy(true);
    setSenderError("");
    try {
      await api(`/v1/payment-providers/${providerKey}/senders/${editingSender.id}`, {
        method: "PATCH",
        body: { sender_id: senderId.trim(), note: senderNote.trim() || undefined },
      });
      resetSenderForm();
      onReload();
      onListReload();
      onNotify("Trusted sender updated.");
    } catch (error) {
      setSenderError(error instanceof Error ? error.message : "Could not update the sender.");
    } finally {
      setSenderBusy(false);
    }
  }

  async function setSenderStatus(sender: TrustedSender, status: "active" | "disabled") {
    if (!providerKey) return;
    setSenderBusy(true);
    setSenderError("");
    try {
      await api(`/v1/payment-providers/${providerKey}/senders/${sender.id}/status`, {
        method: "POST",
        body: { status },
      });
      onReload();
      onListReload();
      onNotify(status === "active" ? "Trusted sender activated." : "Trusted sender disabled.");
    } catch (error) {
      setSenderError(error instanceof Error ? error.message : "Could not update the sender.");
    } finally {
      setSenderBusy(false);
    }
  }

  async function removeSender() {
    if (!providerKey || !removeTarget) return;
    setSenderBusy(true);
    setSenderError("");
    try {
      await api(`/v1/payment-providers/${providerKey}/senders/${removeTarget.id}`, { method: "DELETE" });
      setRemoveTarget(null);
      onReload();
      onListReload();
      onNotify("Trusted sender removed.");
    } catch (error) {
      const message = error instanceof Error ? error.message : "Could not remove the sender.";
      setSenderError(message);
      setRemoveTarget(null);
    } finally {
      setSenderBusy(false);
    }
  }

  async function saveName() {
    if (!detail) return;
    const next = shownName.trim();
    if (!next) return;
    setSavingName(true);
    const ok = await onUpdate(String(detail.provider.provider), { display_name: next });
    if (ok) setNameDraft(null);
    setSavingName(false);
  }

  async function toggleEnabled() {
    if (!detail) return;
    setTogglingProvider(true);
    await onUpdate(String(detail.provider.provider), { enabled: !detail.provider.enabled });
    setTogglingProvider(false);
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
      onNotify("Configuration test finished.");
    } catch (error) {
      setTestError(error instanceof Error ? error.message : "Could not test the configuration.");
    } finally {
      setTestLoading(false);
    }
  }

  const parsedEntries = Object.entries(testResult?.parsed ?? {});
  const nameChanged = Boolean(detail && shownName.trim() && shownName.trim() !== detail.provider.display_name);

  return (
    <>
      <Drawer open={providerKey !== null} title={detail?.provider.display_name ?? "Provider"} onClose={onClose}>
        {loading ? <Loading label="Loading provider" /> : null}
        <ErrorLine message={error} />
        {!detail && !loading && error ? (
          <div className="pp-drawer-error">
            <button type="button" className="pp-btn pp-btn-outline" onClick={onReload}>
              <RefreshCw size={14} aria-hidden="true" />
              Try again
            </button>
          </div>
        ) : null}
        {detail ? (
          <div className="pp-detail">
            <div className="pp-detail-head">
              <span className="pp-provider-logo pp-detail-logo" aria-hidden="true">
                <ProviderLogo provider={detail.provider.provider} size={28} />
              </span>
              <div className="pp-detail-meta">
                <div className="pp-provider-name-row">
                  <h3>{detail.provider.display_name}</h3>
                  <span className={`pp-pill pp-pill-${statusTone(detail.provider.status)}`}>
                    {statusLabel(detail.provider.status)}
                  </span>
                </div>
                <span className="pp-provider-id">{String(detail.provider.provider)}</span>
              </div>
            </div>

            <div className="pp-section">
              <div className="pp-section-head">
                <h3>Provider settings</h3>
                <p>Rename the provider or turn it on and off.</p>
              </div>
              <div className="pp-detail-controls">
                <label className="pp-field pp-name-field">
                  <span className="pp-field-label">Display name</span>
                  <input
                    value={shownName}
                    onChange={(event) => setNameDraft(event.target.value)}
                    placeholder={detail.provider.display_name}
                    maxLength={60}
                  />
                </label>
                <div className="pp-detail-buttons">
                  <button
                    type="button"
                    className="pp-btn pp-btn-primary"
                    onClick={() => void saveName()}
                    disabled={!nameChanged || savingName}
                  >
                    {savingName ? "Saving..." : "Save name"}
                  </button>
                  <button
                    type="button"
                    className={`pp-btn ${detail.provider.enabled ? "pp-btn-outline" : "pp-btn-primary"}`}
                    onClick={() => void toggleEnabled()}
                    disabled={togglingProvider}
                  >
                    <Power size={14} aria-hidden="true" />
                    {togglingProvider ? "Saving..." : detail.provider.enabled ? "Disable provider" : "Enable provider"}
                  </button>
                </div>
              </div>
            </div>

            <div className="pp-section">
              <div className="pp-section-head">
                <h3>Configuration summary</h3>
                <p>What the server currently knows about this provider.</p>
              </div>
              <dl className="pp-kv-grid">
                <div className="pp-kv">
                  <dt>Status</dt>
                  <dd>{statusLabel(detail.provider.status)}</dd>
                </div>
                <div className="pp-kv">
                  <dt>Enabled</dt>
                  <dd>{detail.provider.enabled ? "Yes" : "No"}</dd>
                </div>
                <div className="pp-kv">
                  <dt>Parser version</dt>
                  <dd>{detail.provider.parser_version || "—"}</dd>
                </div>
                <div className="pp-kv">
                  <dt>Trusted senders</dt>
                  <dd>
                    {detail.provider.trusted_sender_active} active / {detail.provider.trusted_sender_count} total
                  </dd>
                </div>
                <div className="pp-kv">
                  <dt>Transactions</dt>
                  <dd>{detail.provider.transaction_count}</dd>
                </div>
                <div className="pp-kv">
                  <dt>Last tested</dt>
                  <dd>{detail.provider.last_tested_at ? formatSince(detail.provider.last_tested_at) : "Never"}</dd>
                </div>
                <div className="pp-kv">
                  <dt>Last test</dt>
                  <dd>{detail.provider.last_test_status || "Not tested"}</dd>
                </div>
                <div className="pp-kv">
                  <dt>Catalog confirmed</dt>
                  <dd>{detail.catalog?.confirmed ? "Yes" : "No (parser unconfirmed)"}</dd>
                </div>
              </dl>
              {detail.catalog?.notes ? <p className="pp-muted-note">{detail.catalog.notes}</p> : null}
            </div>

            <div className="pp-section">
              <div className="pp-section-head">
                <h3>Trusted senders</h3>
                <p>Trusted sender identities used for message recognition.</p>
              </div>
              <ErrorLine message={senderError} />
              {detail.senders.length === 0 ? (
                <div className="pp-inline-empty">
                  <strong>No trusted sender configured</strong>
                  <p>Add a trusted sender before this provider can recognize trusted messages.</p>
                </div>
              ) : (
                <div className="pp-table-wrap pp-table-wrap-inner">
                  <table className="pp-table pp-table-compact" aria-label="Trusted senders">
                    <thead>
                      <tr>
                        <th scope="col">Sender</th>
                        <th scope="col">Status</th>
                        <th scope="col">Confidence</th>
                        <th scope="col">Messages</th>
                        <th scope="col" className="pp-col-actions">
                          Actions
                        </th>
                      </tr>
                    </thead>
                    <tbody>
                      {detail.senders.map((sender) => (
                        <tr key={sender.id}>
                          <td>
                            <div className="pp-sender-cell">
                              <strong className="pp-mono">{sender.sender_id}</strong>
                              {sender.note ? <span className="pp-sender-note">{sender.note}</span> : null}
                            </div>
                          </td>
                          <td>
                            <span
                              className={`pp-pill ${sender.status === "active" ? "pp-pill-emerald" : "pp-pill-neutral"}`}
                            >
                              {sender.status === "active" ? "Active" : "Disabled"}
                            </span>
                          </td>
                          <td>{confidenceLabel(sender.provider_confidence)}</td>
                          <td className="pp-numeric">{sender.message_count}</td>
                          <td className="pp-col-actions">
                            <div className="pp-row-actions">
                              <button
                                type="button"
                                className="pp-icon-btn"
                                aria-label={`Edit ${sender.sender_id}`}
                                disabled={senderBusy}
                                onClick={() => {
                                  setEditingSender(sender);
                                  setSenderId(sender.sender_id);
                                  setSenderNote(sender.note ?? "");
                                  setSenderError("");
                                }}
                              >
                                <Pencil size={14} aria-hidden="true" />
                              </button>
                              <button
                                type="button"
                                className="pp-action-btn"
                                disabled={senderBusy}
                                onClick={() =>
                                  void setSenderStatus(sender, sender.status === "active" ? "disabled" : "active")
                                }
                              >
                                {sender.status === "active" ? "Disable" : "Activate"}
                              </button>
                              <button
                                type="button"
                                className="pp-icon-btn pp-icon-btn-danger"
                                aria-label={`Remove ${sender.sender_id}`}
                                disabled={senderBusy}
                                onClick={() => setRemoveTarget(sender)}
                              >
                                <Trash2 size={14} aria-hidden="true" />
                              </button>
                            </div>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}

              <div className="pp-inline-form">
                <label className="pp-field">
                  <span className="pp-field-label">Sender ID</span>
                  <input
                    value={senderId}
                    onChange={(event) => setSenderId(event.target.value)}
                    placeholder="bKash or phone sender"
                    maxLength={32}
                  />
                </label>
                <label className="pp-field">
                  <span className="pp-field-label">Note</span>
                  <input
                    value={senderNote}
                    onChange={(event) => setSenderNote(event.target.value)}
                    placeholder="Optional note"
                    maxLength={120}
                  />
                </label>
                <div className="pp-detail-buttons pp-inline-form-actions">
                  {editingSender ? (
                    <>
                      <button
                        type="button"
                        className="pp-btn pp-btn-primary"
                        onClick={() => void saveSender()}
                        disabled={senderBusy}
                      >
                        {senderBusy ? "Saving..." : "Save sender"}
                      </button>
                      <button type="button" className="pp-btn pp-btn-outline" onClick={resetSenderForm} disabled={senderBusy}>
                        Cancel
                      </button>
                    </>
                  ) : (
                    <button
                      type="button"
                      className="pp-btn pp-btn-primary"
                      onClick={() => void addSender()}
                      disabled={senderBusy}
                    >
                      <Plus size={14} aria-hidden="true" />
                      {senderBusy ? "Adding..." : "Add trusted sender"}
                    </button>
                  )}
                </div>
              </div>
            </div>

            <div className="pp-section">
              <div className="pp-section-head">
                <h3>Message recognition test</h3>
                <p>Test a sample message without creating a transaction.</p>
              </div>
              <ErrorLine message={testError} />
              <label className="pp-field">
                <span className="pp-field-label">Sample message</span>
                <textarea
                  rows={5}
                  value={sampleMessage}
                  onChange={(event) => setSampleMessage(event.target.value)}
                  placeholder="Paste a legitimate test message here"
                />
              </label>
              <div className="pp-detail-buttons">
                <button
                  type="button"
                  className="pp-btn pp-btn-primary"
                  onClick={() => void runTest()}
                  disabled={testLoading}
                >
                  <FlaskConical size={14} aria-hidden="true" />
                  {testLoading ? "Testing..." : "Test configuration"}
                </button>
              </div>
              {testResult ? (
                <div className="pp-test-result" data-status={testResult.status}>
                  <div className="pp-test-head">
                    <span
                      className={`pp-pill ${
                        testResult.status === "success"
                          ? "pp-pill-emerald"
                          : testResult.status === "warning"
                            ? "pp-pill-amber"
                            : "pp-pill-rose"
                      }`}
                    >
                      {testResult.status === "success"
                        ? "Test passed"
                        : testResult.status === "warning"
                          ? "Test passed with warnings"
                          : "Test failed"}
                    </span>
                  </div>
                  {(testResult.warnings ?? []).map((warning) => (
                    <p className="pp-test-line pp-test-warning" key={warning}>
                      <TriangleAlert size={14} aria-hidden="true" />
                      {warning}
                    </p>
                  ))}
                  {(testResult.failures ?? []).map((failure) => (
                    <p className="pp-test-line pp-test-failure" key={failure}>
                      <TriangleAlert size={14} aria-hidden="true" />
                      {failure}
                    </p>
                  ))}
                  {parsedEntries.length > 0 ? (
                    <dl className="pp-kv-grid pp-kv-grid-tight">
                      {parsedEntries.map(([key, value]) => (
                        <div className="pp-kv" key={key}>
                          <dt>{key.replaceAll("_", " ")}</dt>
                          <dd>{String(value ?? "—")}</dd>
                        </div>
                      ))}
                    </dl>
                  ) : null}
                </div>
              ) : null}
            </div>

            <div className="pp-section">
              <div className="pp-section-head">
                <h3>Recent transactions</h3>
                <p>The latest payments recognized for this provider.</p>
              </div>
              {(detail.transactions ?? []).length === 0 ? (
                <div className="pp-inline-empty">
                  <strong>No transactions yet</strong>
                  <p>Transactions for this provider will appear here.</p>
                </div>
              ) : (
                <ul className="pp-record-list">
                  {detail.transactions.map((transaction) => (
                    <li className="pp-record" key={transaction.id}>
                      <div className="pp-record-top">
                        <span className="pp-record-title pp-mono">{transaction.trx_id || "No TrxID"}</span>
                        <span className="pp-pill pp-pill-neutral">{transaction.state}</span>
                      </div>
                      <p className="pp-record-meta">
                        {transaction.amount_paisa ? formatBDT(transaction.amount_paisa) : "Amount not read"} ·{" "}
                        {formatSince(transaction.created_at)}
                      </p>
                    </li>
                  ))}
                </ul>
              )}
            </div>

            <div className="pp-section">
              <div className="pp-section-head">
                <h3>Activity history</h3>
                <p>Changes to this provider and its senders.</p>
              </div>
              <ErrorLine message={activityError} />
              {activity.length === 0 ? (
                <div className="pp-inline-empty">
                  <strong>No activity yet</strong>
                  <p>Provider changes will be recorded here.</p>
                </div>
              ) : (
                <ul className="pp-record-list">
                  {activity.map((entry) => (
                    <li className="pp-record" key={entry.id}>
                      <div className="pp-record-top">
                        <span className="pp-record-title">
                          <Activity size={13} aria-hidden="true" />
                          {entry.action.replaceAll(".", " ")}
                        </span>
                        <span className="pp-record-meta">{formatSince(entry.created_at)}</span>
                      </div>
                      <p className="pp-record-meta">
                        {entry.actor_type} {entry.actor_id}
                      </p>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          </div>
        ) : null}
      </Drawer>

      <Dialog
        open={removeTarget !== null}
        title="Remove this trusted sender?"
        onClose={() => {
          if (!senderBusy) setRemoveTarget(null);
        }}
        actions={
          <>
            <button
              type="button"
              className="pp-btn pp-btn-outline"
              onClick={() => setRemoveTarget(null)}
              disabled={senderBusy}
            >
              Keep it
            </button>
            <button
              type="button"
              className="pp-btn pp-btn-danger"
              onClick={() => void removeSender()}
              disabled={senderBusy}
            >
              {senderBusy ? "Removing..." : "Remove sender"}
            </button>
          </>
        }
      >
        <div className="pp-confirm">
          <div className="pp-confirm-target">
            <Send size={15} aria-hidden="true" />
            <strong className="pp-mono">{removeTarget?.sender_id}</strong>
          </div>
          <p>
            Messages from this sender will no longer be treated as trusted for this provider. You can add the sender
            again later.
          </p>
        </div>
      </Dialog>
    </>
  );
}
