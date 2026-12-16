"use client";

import { useEffect, useMemo, useState, type FormEvent } from "react";
import {
  ArrowDown,
  ArrowUp,
  ArrowUpDown,
  Download,
  RefreshCw,
  Search,
  X,
} from "lucide-react";
import { api } from "@/lib/api";
import { useApi } from "@/lib/useApi";
import {
  confidenceLabel,
  formatBDT,
  formatDateBD,
  formatSince,
  fraudKindLabel,
  fraudReason,
  providerName,
  riskLabel,
  stateLabel,
  stateTone,
  transactionStatusLabel,
  transactionStatusTone,
} from "@/lib/format";
import type {
  FraudEvent,
  ListPagination,
  PaymentOrder,
  PaymentTransaction,
  ProviderInfo,
  Refund,
  RiskFactor,
  RiskLevel,
  SmsEvidence,
  TransactionActivity,
} from "@/lib/types";
import { ProviderLabel } from "@/components/ui/ProviderLogo";
import {
  Badge,
  Button,
  CopyButton,
  Drawer,
  EmptyState,
  ErrorLine,
  Field,
  Input,
  KeyValueList,
  Loading,
  Notice,
  PageHeader,
  RiskMeter,
  Select,
  Skeleton,
  Toast,
} from "@/components/ui/Primitives";

const PAGE_SIZES = [10, 20, 50, 100];
const DEFAULT_PAGE_SIZE = 20;

const STATUS_OPTIONS = [
  { id: "", label: "All statuses" },
  { id: "RECEIVED", label: "Received" },
  { id: "UNDER_REVIEW", label: "Under Review" },
  { id: "VERIFIED", label: "Verified" },
  { id: "REJECTED", label: "Rejected" },
  { id: "DUPLICATE", label: "Duplicate" },
] as const;

const RISK_OPTIONS = [
  { id: "", label: "All risk levels" },
  { id: "none", label: "No risk" },
  { id: "low", label: "Low" },
  { id: "medium", label: "Medium" },
  { id: "elevated", label: "Elevated" },
  { id: "high", label: "High" },
  { id: "critical", label: "Critical" },
] as const;

const SORT_OPTIONS = [
  { value: "newest", label: "Newest first" },
  { value: "oldest", label: "Oldest first" },
  { value: "amount_desc", label: "Amount: high to low" },
  { value: "amount_asc", label: "Amount: low to high" },
  { value: "provider_asc", label: "Provider: A to Z" },
  { value: "provider_desc", label: "Provider: Z to A" },
  { value: "status_asc", label: "Status: A to Z" },
  { value: "status_desc", label: "Status: Z to A" },
  { value: "risk_desc", label: "Risk: high to low" },
  { value: "risk_asc", label: "Risk: low to high" },
] as const;

const FALLBACK_PROVIDERS = [
  { provider: "bkash", display_name: "bKash" },
  { provider: "nagad", display_name: "Nagad" },
  { provider: "rocket", display_name: "Rocket" },
];

type SortKey = (typeof SORT_OPTIONS)[number]["value"];
type ToastState = { message: string; tone: "info" | "success" | "error" };

type TransactionDetail = {
  transaction: PaymentTransaction;
  evidence: SmsEvidence[];
  orders: PaymentOrder[];
  fraud_events: FraudEvent[];
  refunds: Refund[];
  activity?: TransactionActivity[];
  original_message?: string | null;
};

function riskShortLabel(level: RiskLevel | string) {
  switch (level) {
    case "none":
      return "No risk";
    case "low":
      return "Low";
    case "medium":
      return "Medium";
    case "elevated":
      return "Elevated";
    case "high":
      return "High";
    case "critical":
      return "Critical";
    default:
      return level;
  }
}

function StatusBadge({ item }: { item: PaymentTransaction }) {
  const duplicate = Boolean(item.has_duplicate);
  return (
    <Badge tone={transactionStatusTone(item.state, duplicate)}>
      {transactionStatusLabel(item.state, duplicate)}
    </Badge>
  );
}

function RiskPercent({ score, level }: { score: number; level: RiskLevel }) {
  const value = Math.max(0, Math.min(100, Math.round(score)));
  return (
    <span className="tx-risk" data-level={level}>
      <span className="tx-risk-track" aria-hidden="true">
        <span className="tx-risk-fill" style={{ width: `${value}%` }} />
      </span>
      <span className="tx-risk-value">{value}%</span>
    </span>
  );
}

function SortIcon({ active, direction }: { active: boolean; direction?: "ascending" | "descending" }) {
  if (!active) return <ArrowUpDown size={12} aria-hidden="true" />;
  return direction === "ascending" ? (
    <ArrowUp size={12} aria-hidden="true" />
  ) : (
    <ArrowDown size={12} aria-hidden="true" />
  );
}

export function PaymentsPanel({ role }: { role: string }) {
  const [search, setSearch] = useState("");
  const [queryText, setQueryText] = useState("");
  const [stateFilter, setStateFilter] = useState("");
  const [provider, setProvider] = useState("");
  const [risk, setRisk] = useState("");
  const [from, setFrom] = useState("");
  const [to, setTo] = useState("");
  const [sort, setSort] = useState<SortKey>("newest");
  const [pageSize, setPageSize] = useState(DEFAULT_PAGE_SIZE);
  const [page, setPage] = useState(1);
  const [selected, setSelected] = useState<string | null>(null);
  const [toast, setToast] = useState<ToastState | null>(null);
  const [exporting, setExporting] = useState(false);

  
  useEffect(() => {
    const id = window.setTimeout(() => {
      setQueryText(search.trim());
      setPage(1);
    }, 300);
    return () => window.clearTimeout(id);
  }, [search]);

  const providerCatalog = useApi<{ providers: ProviderInfo[] }>("/v1/providers", "Could not load providers.");
  const providerOptions = useMemo(() => {
    const rows = (providerCatalog.data?.providers ?? [])
      .filter((item) => item.enabled !== false)
      .map((item) => ({ provider: item.provider as string, display_name: item.display_name || providerName(item.provider) }));
    return rows.length > 0 ? rows : FALLBACK_PROVIDERS;
  }, [providerCatalog.data]);

  const listParams = useMemo(() => {
    const params = new URLSearchParams({
      page: String(page),
      limit: String(pageSize),
      sort,
    });
    if (queryText) params.set("q", queryText);
    if (stateFilter) params.set("state", stateFilter);
    if (provider) params.set("provider", provider);
    if (risk) params.set("risk", risk);
    if (from) params.set("from", from);
    if (to) params.set("to", to);
    return params.toString();
  }, [page, pageSize, sort, queryText, stateFilter, provider, risk, from, to]);

  const list = useApi<{ transactions: PaymentTransaction[]; pagination: ListPagination }>(
    `/v1/transactions?${listParams}`,
    "Could not load transactions.",
  );

  const exportParams = useMemo(() => {
    const params = new URLSearchParams();
    if (queryText) params.set("q", queryText);
    if (stateFilter) params.set("state", stateFilter);
    if (provider) params.set("provider", provider);
    if (risk) params.set("risk", risk);
    if (from) params.set("from", from);
    if (to) params.set("to", to);
    if (sort) params.set("sort", sort);
    return params.toString();
  }, [queryText, stateFilter, provider, risk, from, to, sort]);

  const rows = list.data?.transactions ?? [];
  const meta = list.data?.pagination;
  const total = meta?.total ?? 0;
  const totalPages = meta?.total_pages ?? Math.max(1, Math.ceil(total / pageSize));
  const currentPage = meta?.page ?? page;
  const hasFilters = Boolean(queryText || stateFilter || provider || risk || from || to);

  function showToast(next: ToastState) {
    setToast(null);
    window.setTimeout(() => setToast(next), 20);
  }

  function clearFilters() {
    setSearch("");
    setQueryText("");
    setStateFilter("");
    setProvider("");
    setRisk("");
    setFrom("");
    setTo("");
    setSort("newest");
    setPage(1);
  }

  const activeFilters = useMemo(() => {
    const items: { key: string; label: string; remove: () => void }[] = [];
    if (queryText) {
      items.push({
        key: "search",
        label: `Search: ${queryText}`,
        remove: () => {
          setSearch("");
          setQueryText("");
          setPage(1);
        },
      });
    }
    if (provider) {
      const label = providerOptions.find((item) => item.provider === provider)?.display_name ?? providerName(provider);
      items.push({ key: "provider", label: `Provider: ${label}`, remove: () => { setProvider(""); setPage(1); } });
    }
    if (stateFilter) {
      const label = STATUS_OPTIONS.find((item) => item.id === stateFilter)?.label ?? stateFilter;
      items.push({ key: "state", label: `Status: ${label}`, remove: () => { setStateFilter(""); setPage(1); } });
    }
    if (risk) {
      const label = RISK_OPTIONS.find((item) => item.id === risk)?.label ?? risk;
      items.push({ key: "risk", label: `Risk: ${label}`, remove: () => { setRisk(""); setPage(1); } });
    }
    if (from || to) {
      items.push({
        key: "dates",
        label: `Date: ${from || "…"} to ${to || "…"}`,
        remove: () => { setFrom(""); setTo(""); setPage(1); },
      });
    }
    return items;
  }, [queryText, provider, stateFilter, risk, from, to, providerOptions]);

  async function handleExport() {
    if (exporting) return;
    setExporting(true);
    try {
      const response = await fetch(`/backend/v1/transactions/export.csv?${exportParams}`, {
        credentials: "same-origin",
        cache: "no-store",
      });
      if (!response.ok) {
        let message = "";
        try {
          const body = (await response.json()) as { error?: string };
          if (body?.error) message = body.error;
        } catch {
          
        }
        if (response.status === 401) {
          window.dispatchEvent(new CustomEvent("swippay:unauthorized"));
        }
        throw new Error(message || "Could not export transactions. Try again.");
      }
      const blob = await response.blob();
      const disposition = response.headers.get("Content-Disposition") ?? "";
      const match = disposition.match(/filename="?([^";]+)"?/i);
      const filename = match?.[1] || "swippay-transactions.csv";
      const url = URL.createObjectURL(blob);
      const link = document.createElement("a");
      link.href = url;
      link.download = filename;
      document.body.appendChild(link);
      link.click();
      link.remove();
      window.setTimeout(() => URL.revokeObjectURL(url), 1000);
      const exported = Math.min(total, 10000);
      showToast({
        message:
          exported > 0
            ? `Exported ${exported} matching transaction${exported === 1 ? "" : "s"} as CSV.`
            : "Export complete. No transactions matched the filters.",
        tone: "success",
      });
    } catch (cause) {
      showToast({
        message: cause instanceof Error ? cause.message : "Could not export transactions.",
        tone: "error",
      });
    } finally {
      setExporting(false);
    }
  }

  function ariaSort(active: boolean, direction?: "ascending" | "descending") {
    if (!active) return "none" as const;
    return direction ?? "none";
  }

  function sortDirection(column: "provider" | "date" | "status" | "amount" | "risk") {
    switch (column) {
      case "provider":
        return sort === "provider_asc" ? "ascending" : sort === "provider_desc" ? "descending" : undefined;
      case "date":
        return sort === "oldest" ? "ascending" : sort === "newest" ? "descending" : undefined;
      case "status":
        return sort === "status_asc" ? "ascending" : sort === "status_desc" ? "descending" : undefined;
      case "amount":
        return sort === "amount_asc" ? "ascending" : sort === "amount_desc" ? "descending" : undefined;
      case "risk":
        return sort === "risk_asc" ? "ascending" : sort === "risk_desc" ? "descending" : undefined;
    }
  }

  function cycleSort(column: "provider" | "date" | "status" | "amount" | "risk") {
    switch (column) {
      case "provider":
        setSort(sort === "provider_asc" ? "provider_desc" : "provider_asc");
        break;
      case "date":
        setSort(sort === "oldest" ? "newest" : "oldest");
        break;
      case "status":
        setSort(sort === "status_asc" ? "status_desc" : "status_asc");
        break;
      case "amount":
        setSort(sort === "amount_desc" ? "amount_asc" : "amount_desc");
        break;
      case "risk":
        setSort(sort === "risk_desc" ? "risk_asc" : "risk_desc");
        break;
    }
    setPage(1);
  }

  const startRow = total === 0 ? 0 : (currentPage - 1) * pageSize + 1;
  const endRow = total === 0 ? 0 : Math.min(total, (currentPage - 1) * pageSize + rows.length);

  return (
    <div className="tx-workspace">
      <PageHeader
        title="Transactions"
        description="Review and manage all payment transactions received by your store."
        actions={
          <Button
            variant="secondary"
            size="sm"
            className="tx-export-btn"
            onClick={() => void handleExport()}
            disabled={exporting}
            aria-label="Export filtered transactions as CSV"
          >
            <Download size={15} aria-hidden="true" />
            {exporting ? "Exporting..." : "Export"}
          </Button>
        }
      />

      {toast ? <Toast message={toast.message} tone={toast.tone} /> : null}

      <section className="tx-toolbar" aria-label="Transaction filters">
        <label className="tx-search-field">
          <span className="sr-only">Search transactions</span>
          <Search size={16} aria-hidden="true" />
          <input
            value={search}
            onChange={(event) => setSearch(event.target.value)}
            placeholder="Search transaction ID, order ID or amount"
            aria-label="Search transactions"
            maxLength={100}
            autoComplete="off"
          />
          {search ? (
            <button
              type="button"
              className="tx-search-clear"
              aria-label="Clear search"
              onClick={() => {
                setSearch("");
                setQueryText("");
                setPage(1);
              }}
            >
              <X size={14} aria-hidden="true" />
            </button>
          ) : null}
        </label>

        <div className="tx-filter-grid">
          <Field label="Provider">
            <Select
              value={provider}
              onChange={(event) => {
                setProvider(event.target.value);
                setPage(1);
              }}
              aria-label="Filter by provider"
            >
              <option value="">All providers</option>
              {providerOptions.map((item) => (
                <option key={item.provider} value={item.provider}>
                  {item.display_name}
                </option>
              ))}
            </Select>
          </Field>
          <Field label="Status">
            <Select
              value={stateFilter}
              onChange={(event) => {
                setStateFilter(event.target.value);
                setPage(1);
              }}
              aria-label="Filter by status"
            >
              {STATUS_OPTIONS.map((option) => (
                <option key={option.id} value={option.id}>
                  {option.label}
                </option>
              ))}
            </Select>
          </Field>
          <Field label="Risk level">
            <Select
              value={risk}
              onChange={(event) => {
                setRisk(event.target.value);
                setPage(1);
              }}
              aria-label="Filter by risk level"
            >
              {RISK_OPTIONS.map((option) => (
                <option key={option.id} value={option.id}>
                  {option.label}
                </option>
              ))}
            </Select>
          </Field>
          <Field label="From">
            <Input
              type="date"
              value={from}
              max={to || undefined}
              onChange={(event) => {
                setFrom(event.target.value);
                setPage(1);
              }}
              aria-label="From date"
            />
          </Field>
          <Field label="To">
            <Input
              type="date"
              value={to}
              min={from || undefined}
              onChange={(event) => {
                setTo(event.target.value);
                setPage(1);
              }}
              aria-label="To date"
            />
          </Field>
          <Field label="Sort">
            <Select
              value={sort}
              onChange={(event) => {
                setSort(event.target.value as SortKey);
                setPage(1);
              }}
              aria-label="Sort transactions"
            >
              {SORT_OPTIONS.map((option) => (
                <option key={option.value} value={option.value}>
                  {option.label}
                </option>
              ))}
            </Select>
          </Field>
          <Field label="Rows per page">
            <Select
              value={String(pageSize)}
              onChange={(event) => {
                setPageSize(Number(event.target.value));
                setPage(1);
              }}
              aria-label="Rows per page"
            >
              {PAGE_SIZES.map((size) => (
                <option key={size} value={size}>
                  {size}
                </option>
              ))}
            </Select>
          </Field>
          <div className="tx-toolbar-reset">
            <Button
              variant="secondary"
              size="sm"
              onClick={clearFilters}
              disabled={!hasFilters && sort === "newest"}
            >
              Clear filters
            </Button>
          </div>
        </div>
      </section>

      {activeFilters.length > 0 ? (
        <div className="tx-active-filters" aria-label="Active filters">
          <span className="tx-active-label">Active filters</span>
          <div className="tx-active-list">
            {activeFilters.map((filter) => (
              <button
                key={filter.key}
                type="button"
                className="tx-active-chip"
                onClick={filter.remove}
                aria-label={`Remove ${filter.label}`}
              >
                <span>{filter.label}</span>
                <X size={12} aria-hidden="true" />
              </button>
            ))}
            <button type="button" className="text-button tx-clear-all" onClick={clearFilters}>
              Clear all
            </button>
          </div>
        </div>
      ) : null}

      {list.error && !list.data ? (
        <div className="tx-state tx-error-state" role="alert">
          <strong>Could not load transactions</strong>
          <p>{list.error}</p>
          <Button variant="secondary" size="sm" onClick={list.reload}>
            <RefreshCw size={14} aria-hidden="true" />
            Try again
          </Button>
        </div>
      ) : !list.data ? (
        <TableSkeleton />
      ) : rows.length === 0 ? (
        hasFilters ? (
          <div className="tx-state">
            <EmptyState title="No transactions match the selected filters.">
              Try a different search or clear one or more filters.
            </EmptyState>
            <Button variant="secondary" size="sm" onClick={clearFilters}>
              Clear filters
            </Button>
          </div>
        ) : (
          <div className="tx-state">
            <EmptyState title="No transactions yet.">
              Payment transactions will appear here when connected devices forward payment messages.
            </EmptyState>
          </div>
        )
      ) : (
        <>
          {list.error ? (
            <div className="tx-inline-error" role="alert">
              <span>{list.error}</span>
              <button type="button" className="text-button" onClick={list.reload}>
                Try again
              </button>
            </div>
          ) : null}

          <div className="tx-table-wrap" aria-busy={list.loading ? "true" : undefined}>
            <table className="tx-table tx-workspace-table" aria-label="Transactions">
              <thead>
                <tr>
                  <th aria-sort={ariaSort(Boolean(sortDirection("provider")), sortDirection("provider"))}>
                    <button type="button" className="tx-sort-btn" onClick={() => cycleSort("provider")} aria-label="Sort by provider">
                      Provider
                      <SortIcon active={Boolean(sortDirection("provider"))} direction={sortDirection("provider")} />
                    </button>
                  </th>
                  <th aria-sort={ariaSort(Boolean(sortDirection("date")), sortDirection("date"))}>
                    <button type="button" className="tx-sort-btn" onClick={() => cycleSort("date")} aria-label="Sort by date">
                      Date
                      <SortIcon active={Boolean(sortDirection("date"))} direction={sortDirection("date")} />
                    </button>
                  </th>
                  <th aria-sort={ariaSort(Boolean(sortDirection("status")), sortDirection("status"))}>
                    <button type="button" className="tx-sort-btn" onClick={() => cycleSort("status")} aria-label="Sort by status">
                      Status
                      <SortIcon active={Boolean(sortDirection("status"))} direction={sortDirection("status")} />
                    </button>
                  </th>
                  <th>Trnx ID</th>
                  <th className="num" aria-sort={ariaSort(Boolean(sortDirection("amount")), sortDirection("amount"))}>
                    <button type="button" className="tx-sort-btn tx-sort-btn-num" onClick={() => cycleSort("amount")} aria-label="Sort by amount">
                      Amount
                      <SortIcon active={Boolean(sortDirection("amount"))} direction={sortDirection("amount")} />
                    </button>
                  </th>
                  <th aria-sort={ariaSort(Boolean(sortDirection("risk")), sortDirection("risk"))}>
                    <button type="button" className="tx-sort-btn" onClick={() => cycleSort("risk")} aria-label="Sort by risk score">
                      Risk %
                      <SortIcon active={Boolean(sortDirection("risk"))} direction={sortDirection("risk")} />
                    </button>
                  </th>
                </tr>
              </thead>
              <tbody>
                {rows.map((item) => (
                  <tr
                    key={item.id}
                    tabIndex={0}
                    className="tx-row"
                    onClick={() => setSelected(item.id)}
                    onKeyDown={(event) => {
                      if (event.key === "Enter" || event.key === " ") {
                        event.preventDefault();
                        setSelected(item.id);
                      }
                    }}
                    aria-label={`Open details for transaction ${item.trx_id}`}
                  >
                    <td data-label="Provider">
                      <ProviderLabel provider={item.provider} />
                    </td>
                    <td data-label="Date" className="tx-date">
                      {formatDateBD(item.occurred_at)}
                    </td>
                    <td data-label="Status">
                      <StatusBadge item={item} />
                      {item.refunded_paisa > 0 ? <span className="tx-refund-note">Refunded</span> : null}
                    </td>
                    <td data-label="Trnx ID">
                      <span className="mono tx-id" title={item.trx_id}>
                        {item.trx_id}
                      </span>
                    </td>
                    <td data-label="Amount" className="num tx-amount">
                      {formatBDT(item.amount_paisa)}
                    </td>
                    <td data-label="Risk %">
                      <span className="tx-risk-cell">
                        <RiskPercent score={item.risk_score} level={item.risk_level} />
                        <span className="tx-risk-name">{riskShortLabel(item.risk_level)}</span>
                      </span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {meta ? (
            <div className="tx-pagination">
              <span className="pagination-count">
                Showing {startRow}–{endRow} of {total}
              </span>
              <div className="tx-pagination-controls">
                <span className="tx-page-label">
                  Page {currentPage} of {Math.max(1, totalPages)}
                </span>
                <Button
                  variant="secondary"
                  size="sm"
                  onClick={() => setPage((value) => Math.max(1, value - 1))}
                  disabled={currentPage <= 1 || list.loading}
                >
                  Previous
                </Button>
                <Button
                  variant="secondary"
                  size="sm"
                  onClick={() => setPage((value) => value + 1)}
                  disabled={!meta.has_more || list.loading}
                >
                  Next
                </Button>
              </div>
            </div>
          ) : null}
        </>
      )}

      <TransactionDrawer
        key={selected ?? "closed"}
        id={selected}
        role={role}
        onClose={() => setSelected(null)}
        onChanged={() => list.reload()}
        onToast={showToast}
      />
    </div>
  );
}

function TableSkeleton() {
  return (
    <div className="tx-table-wrap tx-skeleton-wrap" aria-busy="true" aria-label="Loading transactions">
      <table className="tx-table tx-workspace-table tx-skeleton-table">
        <thead>
          <tr>
            <th>Provider</th>
            <th>Date</th>
            <th>Status</th>
            <th>Trnx ID</th>
            <th className="num">Amount</th>
            <th>Risk %</th>
          </tr>
        </thead>
        <tbody>
          {Array.from({ length: 7 }).map((_, index) => (
            <tr key={index}>
              <td><Skeleton width="80px" /></td>
              <td><Skeleton width="120px" /></td>
              <td><Skeleton width="82px" /></td>
              <td><Skeleton width="105px" /></td>
              <td><Skeleton width="92px" /></td>
              <td><Skeleton width="72px" /></td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function TransactionDrawer({
  id,
  role,
  onClose,
  onChanged,
  onToast,
}: {
  id: string | null;
  role: string;
  onClose: () => void;
  onChanged: () => void;
  onToast: (toast: ToastState) => void;
}) {
  const detail = useApi<TransactionDetail>(id ? `/v1/transactions/${id}` : "", "Could not load this transaction.");
  const transaction = detail.data?.transaction;
  const evidence = detail.data?.evidence ?? [];
  const orders = detail.data?.orders ?? [];
  const events = detail.data?.fraud_events ?? [];
  const refunds = detail.data?.refunds ?? [];
  const activity = detail.data?.activity ?? [];
  const primary = evidence[0];

  return (
    <Drawer open={Boolean(id)} title="Transaction detail" onClose={onClose} className="tx-drawer">
      <ErrorLine message={detail.error} />
      {!id ? null : !transaction ? (
        <Loading label="Loading the transaction" />
      ) : (
        <TransactionDetailBody
          transaction={transaction}
          evidence={evidence}
          orders={orders}
          events={events}
          refunds={refunds}
          activity={activity}
          originalMessage={detail.data?.original_message ?? null}
          primary={primary}
          role={role}
          onChanged={() => {
            detail.reload();
            onChanged();
          }}
          onToast={onToast}
        />
      )}
    </Drawer>
  );
}

function TransactionDetailBody({
  transaction,
  evidence,
  orders,
  events,
  refunds,
  activity,
  originalMessage,
  primary,
  role,
  onChanged,
  onToast,
}: {
  transaction: PaymentTransaction;
  evidence: SmsEvidence[];
  orders: PaymentOrder[];
  events: FraudEvent[];
  refunds: Refund[];
  activity: TransactionActivity[];
  originalMessage: string | null;
  primary?: SmsEvidence;
  role: string;
  onChanged: () => void;
  onToast: (toast: ToastState) => void;
}) {
  const duplicate = Boolean(transaction.has_duplicate);
  const storedFactors = transaction.risk_factors ?? [];
  const factors: RiskFactor[] =
    storedFactors.length > 0
      ? storedFactors
      : events.map((event) => ({
          kind: event.kind,
          severity: event.severity,
          score: event.risk_score,
          confidence: event.confidence,
          reason: fraudReason(event.detail) || fraudKindLabel(event.kind),
        }));

  const orderID = transaction.claimed_order_id || orders[0]?.order_id || "";
  const canReview = role === "owner" || role === "admin" || role === "operator";
  const canStartReview = ["PENDING", "SMS_RECEIVED", "VALIDATION_PENDING", "PROVISIONAL_MATCH", "FRAUD_SUSPECTED"].includes(
    transaction.state,
  );
  const canDecide = transaction.state === "UNDER_REVIEW";
  const canApprove = canDecide && !duplicate;

  const [action, setAction] = useState<"" | "start_review" | "approve" | "reject" | "note">("");
  const [note, setNote] = useState("");
  const [verificationRef, setVerificationRef] = useState("");
  const [busy, setBusy] = useState(false);
  const [actionError, setActionError] = useState("");
  const [actionDone, setActionDone] = useState("");

  function begin(next: "start_review" | "approve" | "reject" | "note") {
    setAction(next);
    setNote("");
    setVerificationRef("");
    setActionError("");
    setActionDone("");
  }

  function cancel() {
    setAction("");
    setNote("");
    setVerificationRef("");
    setActionError("");
  }

  async function submitAction(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!action) return;
    const trimmed = note.trim();
    const ref = verificationRef.trim();
    if ((action === "approve" || action === "start_review") && trimmed.length > 0 && trimmed.length < 2) {
      setActionError("Enter at least 2 characters.");
      return;
    }
    if ((action === "approve" || action === "reject") && trimmed.length < 2) {
      setActionError(action === "reject" ? "A rejection needs an explanation." : "An approval needs a review reason.");
      return;
    }
    if (action === "note" && trimmed.length < 2) {
      setActionError("Enter at least 2 characters for the note.");
      return;
    }
    if (action === "approve" && ref.length < 4) {
      setActionError("Enter the independent reference you checked (at least 4 characters).");
      return;
    }
    setBusy(true);
    setActionError("");
    try {
      await api(`/v1/transactions/${transaction.id}/review`, {
        method: "POST",
        body: { decision: action, note: trimmed, verification_reference: ref },
      });
      const message =
        action === "approve"
          ? "Payment approved and recorded in the activity log."
          : action === "reject"
            ? "Payment rejected and recorded in the activity log."
            : action === "start_review"
              ? "Transaction moved to Under Review."
              : "Internal note saved.";
      setActionDone(message);
      setAction("");
      setNote("");
      setVerificationRef("");
      onToast({ message, tone: "success" });
      onChanged();
    } catch (cause) {
      setActionError(cause instanceof Error ? cause.message : "Could not save the review action.");
    } finally {
      setBusy(false);
    }
  }

  const actionTitle =
    action === "approve"
      ? "Confirm approval"
      : action === "reject"
        ? "Confirm rejection"
        : action === "start_review"
          ? "Move to review"
          : action === "note"
            ? "Add internal note"
            : "";
  const confirmLabel =
    action === "approve"
      ? "Confirm approval"
      : action === "reject"
        ? "Confirm rejection"
        : action === "start_review"
          ? "Move to Under Review"
          : action === "note"
            ? "Save note"
            : "";

  return (
    <>
      <div className="detail-header tx-detail-header">
        <div>
          <span className="tx-detail-kicker">Amount</span>
          <span className="detail-amount">{formatBDT(transaction.amount_paisa)}</span>
        </div>
        <div className="tx-detail-badges">
          <StatusBadge item={transaction} />
          {transaction.refunded_paisa > 0 ? <Badge tone="neutral">Refunded</Badge> : null}
        </div>
      </div>

      <section className="tx-detail-section" aria-label="Transaction summary">
        <div className="tx-detail-risk">
          <RiskMeter
            level={transaction.risk_level}
            score={transaction.risk_score}
            label={riskLabel(transaction.risk_level)}
          />
        </div>
        <KeyValueList
          items={[
            { label: "Provider", value: <ProviderLabel provider={transaction.provider} /> },
            {
              label: "Transaction ID",
              value: (
                <span className="inline-copy">
                  <span className="mono">{transaction.trx_id}</span>
                  <CopyButton value={transaction.trx_id} label="Copy" />
                </span>
              ),
            },
            { label: "Transaction date", value: formatDateBD(transaction.occurred_at) },
            { label: "Status", value: <StatusBadge item={transaction} /> },
            {
              label: "Risk",
              value: (
                <span className="tx-risk-detail-value">
                  {Math.max(0, Math.min(100, Math.round(transaction.risk_score)))}% · {riskLabel(transaction.risk_level)}
                </span>
              ),
            },
            {
              label: "Associated order",
              value: orderID ? (
                <span className="inline-copy">
                  <span className="mono">{orderID}</span>
                  <CopyButton value={orderID} label="Copy" />
                </span>
              ) : (
                "—"
              ),
            },
            { label: "Sender", value: <span className="mono">{transaction.sender_masked || "—"}</span> },
            {
              label: "Reference",
              value: transaction.reference ? (
                <span className="inline-copy">
                  <span className="mono">{transaction.reference}</span>
                  <CopyButton value={transaction.reference} label="Copy" />
                </span>
              ) : (
                "—"
              ),
            },
            { label: "Receiving device", value: primary?.device_name || "Unknown device" },
            { label: "SMS sender identity", value: <span className="mono">{primary?.sender_address || "—"}</span> },
            {
              label: "Message received",
              value: formatDateBD(primary?.received_at || transaction.created_at),
            },
            { label: "Confidence", value: confidenceLabel(transaction.confidence) },
            { label: "Risk rule", value: transaction.risk_rule_version || "—" },
            {
              label: "Verified by",
              value: transaction.verified_by ? <span className="mono">{transaction.verified_by}</span> : "—",
            },
            { label: "Reviewed at", value: transaction.reviewed_at ? formatDateBD(transaction.reviewed_at) : "—" },
            {
              label: "Verification reference",
              value: transaction.review_verification_ref ? (
                <span className="inline-copy">
                  <span className="mono">{transaction.review_verification_ref}</span>
                  <CopyButton value={transaction.review_verification_ref} label="Copy" />
                </span>
              ) : (
                "—"
              ),
            },
            { label: "Review note", value: transaction.review_note || "—" },
          ]}
        />
      </section>

      <section className="tx-detail-section" aria-label="Risk assessment">
        <div className="tx-section-head">
          <h3>Why this score</h3>
          <span className="tx-rule-pill">Rule {transaction.risk_rule_version || "—"}</span>
        </div>
        <p className="tx-rule-note">
          SwipPay&apos;s risk engine evaluated the received payment message. This is SwipPay&apos;s own risk
          assessment, not official confirmation from {providerName(transaction.provider)}.
        </p>
        {factors.length > 0 ? (
          <ul className="tx-factor-list">
            {factors.map((factor, index) => (
              <li key={`${factor.kind}-${index}`} className="tx-factor" data-severity={factor.severity}>
                <div className="tx-factor-top">
                  <strong>{fraudKindLabel(factor.kind)}</strong>
                  <span className="tx-factor-score">
                    +{factor.score} · {riskLabel(factor.severity)}
                  </span>
                </div>
                <p>{factor.reason}</p>
                <span className="tx-factor-meta">{confidenceLabel(factor.confidence)}</span>
              </li>
            ))}
          </ul>
        ) : (
          <p className="muted-line">No risk factors were recorded for this transaction.</p>
        )}
      </section>

      <section className="tx-detail-section" aria-label="Original payment message">
        <h3>Original message</h3>
        {originalMessage ? (
          <pre className="tx-message">{originalMessage}</pre>
        ) : (
          <p className="muted-line">
            The original message is not available. It may not have been stored or may have passed its retention window.
          </p>
        )}
        <p className="tx-rule-note">
          Phone numbers and email addresses are masked. A received SMS is not official confirmation from the payment
          provider.
        </p>
      </section>

      <VerificationChecks transaction={transaction} evidence={evidence} orders={orders} events={events} />

      <section className="tx-detail-section tx-review-section" aria-label="Review actions">
        <h3>Review actions</h3>
        {actionDone ? (
          <p className="tx-action-done" role="status">
            {actionDone}
          </p>
        ) : null}
        {!canReview ? (
          <p className="muted-line">Your role is read-only. You can view the transaction but cannot review it.</p>
        ) : action === "" ? (
          <>
            <div className="tx-review-buttons">
              {canStartReview ? (
                <Button variant="secondary" size="sm" onClick={() => begin("start_review")}>
                  Start review
                </Button>
              ) : null}
              {canApprove ? (
                <Button variant="primary" size="sm" onClick={() => begin("approve")}>
                  Approve review
                </Button>
              ) : null}
              {canDecide ? (
                <Button variant="danger" size="sm" onClick={() => begin("reject")}>
                  Reject
                </Button>
              ) : null}
              <Button variant="quiet" size="sm" onClick={() => begin("note")}>
                Add note
              </Button>
            </div>
            {transaction.state === "VERIFIED" ? (
              <p className="muted-line">This payment is already verified. You can still add an internal note.</p>
            ) : null}
            {transaction.state === "REJECTED" || transaction.state === "SENDER_REJECTED" ? (
              <p className="muted-line">This payment is rejected. You can still add an internal note.</p>
            ) : null}
            {duplicate && canDecide ? (
              <Notice tone="warn">
                A duplicate transaction cannot be approved. Reject it with an explanation, or add a note for the record.
              </Notice>
            ) : null}
            {!canStartReview && !canDecide && transaction.state !== "VERIFIED" && transaction.state !== "REJECTED" && transaction.state !== "SENDER_REJECTED" ? (
              <p className="muted-line">No review state change is available for this transaction.</p>
            ) : null}
          </>
        ) : (
          <form className="tx-review-form" onSubmit={submitAction}>
            <div className="tx-review-form-head">
              <strong>{actionTitle}</strong>
              <button type="button" className="text-button" onClick={cancel} disabled={busy}>
                Cancel
              </button>
            </div>

            {action === "approve" ? (
              <Notice tone="warn">
                Approving verifies this payment under SwipPay&apos;s own review rules. It does not claim official
                confirmation from {providerName(transaction.provider)}. This change is recorded and cannot be undone
                from this screen.
              </Notice>
            ) : null}
            {action === "reject" ? (
              <Notice tone="warn">
                Rejecting is a final decision for this payment. The explanation is stored in the activity log.
              </Notice>
            ) : null}
            {action === "start_review" ? (
              <p className="muted-line">
                This moves the transaction to Under Review. The SMS is not treated as confirmed payment.
              </p>
            ) : null}

            {action === "approve" ? (
              <Field label="Verification reference" hint="An independent reference you checked, such as the provider statement.">
                <Input
                  value={verificationRef}
                  onChange={(event) => setVerificationRef(event.target.value)}
                  placeholder="Provider statement or receipt reference"
                  maxLength={120}
                  required
                  autoComplete="off"
                />
              </Field>
            ) : null}

            <label className="field-group">
              <span className="field-label">
                {action === "reject"
                  ? "Rejection explanation"
                  : action === "approve"
                    ? "Review reason"
                    : action === "note"
                      ? "Internal note"
                      : "Review note (optional)"}
              </span>
              <textarea
                className="tx-textarea"
                value={note}
                onChange={(event) => setNote(event.target.value)}
                placeholder={
                  action === "reject"
                    ? "Why is this payment being rejected?"
                    : action === "approve"
                      ? "What did you check before approving?"
                      : action === "note"
                        ? "Add a note for your team"
                        : "Optional note for the review queue"
                }
                maxLength={500}
                rows={3}
                required={action === "approve" || action === "reject" || action === "note"}
              />
              <span className="field-hint">{note.trim().length}/500 characters</span>
            </label>

            <ErrorLine message={actionError} />
            <div className="actions-row">
              <Button
                type="submit"
                variant={action === "reject" ? "danger" : "primary"}
                size="sm"
                disabled={busy}
              >
                {busy ? "Saving..." : confirmLabel}
              </Button>
              <Button variant="secondary" size="sm" onClick={cancel} disabled={busy}>
                Cancel
              </Button>
            </div>
          </form>
        )}
      </section>

      <section className="tx-detail-section" aria-label="Activity timeline">
        <h3>Activity timeline</h3>
        {activity.length === 0 ? (
          <p className="muted-line">No activity is recorded for this transaction yet.</p>
        ) : (
          <ol className="timeline tx-activity">
            {activity.map((item, index) => (
              <li key={`${item.kind}-${item.at}-${index}`} data-active={item.kind === "verified" || item.kind === "rejected" ? "true" : undefined}>
                <div className="timeline-body">
                  <div className="record-top">
                    <span className="record-title">{item.title}</span>
                    <span className="record-meta">{formatDateBD(item.at)}</span>
                  </div>
                  {item.detail ? <p className="record-reason">{item.detail}</p> : null}
                  <p className="record-meta">By {item.actor}</p>
                </div>
              </li>
            ))}
          </ol>
        )}
      </section>

      {orders.length > 0 ? (
        <section className="tx-detail-section" aria-label="Associated orders">
          <h3>Orders</h3>
          <ul className="record-list">
            {orders.map((order) => (
              <li className="record" key={order.id}>
                <div className="record-top">
                  <span className="record-title mono">{order.order_id}</span>
                  <Badge tone={stateTone(order.state)}>{stateLabel(order.state)}</Badge>
                </div>
                <p className="record-meta">
                  Expected {order.expected_amount_paisa === null ? "—" : formatBDT(order.expected_amount_paisa)}
                  {order.review_verification_ref ? ` · verified by ${order.review_verification_ref}` : ""}
                </p>
              </li>
            ))}
          </ul>
        </section>
      ) : null}

      <details className="tx-detail-section tx-refund-details">
        <summary>Refunds</summary>
        <RefundSection
          transactionId={transaction.id}
          amountPaisa={transaction.amount_paisa}
          refundedPaisa={transaction.refunded_paisa}
          state={transaction.state}
          role={role}
          refunds={refunds}
          onChanged={onChanged}
        />
      </details>
    </>
  );
}

function VerificationChecks({
  transaction,
  evidence,
  orders,
  events,
}: {
  transaction: PaymentTransaction;
  evidence: SmsEvidence[];
  orders: PaymentOrder[];
  events: FraudEvent[];
}) {
  const primary = evidence[0];
  const smsReceived = evidence.length > 0;
  const senderMatched = evidence.some((item) => item.sender_trusted && item.address_provider_match);
  const providerMatched = smsReceived && primary?.provider === transaction.provider && Boolean(primary?.address_provider_match);
  const amountMatched = smsReceived && evidence.some((item) => item.amount_paisa === transaction.amount_paisa);
  const trxChecked = smsReceived && evidence.some((item) => item.trx_id === transaction.trx_id);
  const duplicateFlag = Boolean(transaction.has_duplicate) || events.some((event) => String(event.kind).toLowerCase().includes("duplicate"));
  const duplicateOk = transaction.state !== "FRAUD_SUSPECTED" && !duplicateFlag;
  const referenceMatched = Boolean(transaction.reference) && orders.some((order) => order.reference === transaction.reference);
  const checks: { label: string; ok: boolean }[] = [
    { label: "SMS received", ok: smsReceived },
    { label: "Sender matched", ok: senderMatched },
    { label: "Provider matched", ok: providerMatched },
    { label: "Amount matched", ok: amountMatched },
    { label: "Transaction ID checked", ok: trxChecked },
    { label: "Duplicate check", ok: duplicateOk },
    { label: "Reference matched", ok: referenceMatched },
  ];
  const label = transactionStatusLabel(transaction.state, duplicateFlag);
  const done = transaction.state === "VERIFIED" || transaction.state === "REJECTED";

  return (
    <section className="tx-detail-section" aria-label="Verification metadata">
      <h3>SwipPay verification checks</h3>
      <ul className="check-list tx-check-list">
        {checks.map((check) => (
          <li key={check.label} data-ok={check.ok ? "true" : "false"}>
            <span className="tx-check-dot" aria-hidden="true" />
            <span>{check.label}</span>
          </li>
        ))}
        <li data-ok={done ? "true" : "false"}>
          <span className="tx-check-dot" aria-hidden="true" />
          <span>
            Current decision: <strong>{label}</strong>
          </span>
        </li>
      </ul>
      <p className="tx-rule-note">
        These are SwipPay&apos;s own checks. SMS detection alone does not mark a payment verified, and SwipPay does not
        currently receive official confirmation from bKash, Nagad or Rocket.
      </p>
    </section>
  );
}

function RefundSection({
  transactionId,
  amountPaisa,
  refundedPaisa,
  state,
  role,
  refunds,
  onChanged,
}: {
  transactionId: string;
  amountPaisa: number;
  refundedPaisa: number;
  state: string;
  role: string;
  refunds: Refund[];
  onChanged: () => void;
}) {
  const remaining = Math.max(amountPaisa - refundedPaisa, 0);
  const canManageRefunds = role === "owner" || role === "admin";
  const canRefund = canManageRefunds && state === "VERIFIED" && remaining > 0;
  const remainingTaka = (remaining / 100).toFixed(2);
  const [taka, setTaka] = useState<string | null>(null);
  const amountText = taka ?? remainingTaka;
  const [reason, setReason] = useState("");
  const [reference, setReference] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [done, setDone] = useState("");

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const amountPaisa = Math.round(Number(amountText) * 100);
    if (!Number.isFinite(amountPaisa) || amountPaisa <= 0) {
      setError("Enter an amount in Taka.");
      return;
    }
    setBusy(true);
    setError("");
    setDone("");
    try {
      await api(`/v1/transactions/${transactionId}/refunds`, {
        method: "POST",
        body: { amount_paisa: amountPaisa, reason, reference },
      });
      setTaka(null);
      setReason("");
      setReference("");
      setDone("Refund recorded. The payment state did not change.");
      onChanged();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not record the refund.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="tx-refund-section">
      {refunds.length > 0 ? (
        <ul className="record-list">
          {refunds.map((refund) => (
            <li className="record" key={refund.id}>
              <div className="record-top">
                <span className="record-title">{formatBDT(refund.amount_paisa)}</span>
                <Badge tone="neutral">Recorded</Badge>
              </div>
              <p className="record-meta">
                Ref {refund.reference} · {refund.reason}
              </p>
              <p className="record-meta">Recorded {formatSince(refund.created_at)}</p>
            </li>
          ))}
        </ul>
      ) : (
        <p className="muted-line">No refund is recorded for this payment.</p>
      )}

      {refundedPaisa > 0 ? (
        <p className="record-meta">
          {formatBDT(refundedPaisa)} of {formatBDT(amountPaisa)} is marked refunded
          {refundedPaisa >= amountPaisa ? ". A fully refunded TrxID cannot settle another order." : "."}
        </p>
      ) : null}

      {canRefund ? (
        <form className="auth-form" onSubmit={submit}>
          <Notice>
            Recording a refund does not move money. Pay the customer yourself, then record the amount and reference
            here.
          </Notice>
          <Field label="Refund amount (BDT)">
            <Input
              type="number"
              min="0.01"
              step="0.01"
              value={amountText}
              onChange={(event) => setTaka(event.target.value)}
              required
            />
          </Field>
          <Field label="Reason">
            <Input
              value={reason}
              onChange={(event) => setReason(event.target.value)}
              placeholder="Customer returned the item"
              maxLength={500}
              required
            />
          </Field>
          <Field label="Reference">
            <Input
              value={reference}
              onChange={(event) => setReference(event.target.value)}
              placeholder="bKash refund TrxID or receipt number"
              maxLength={120}
              required
            />
          </Field>
          <ErrorLine message={error} />
          <div className="actions-row">
            <Button type="submit" disabled={busy}>
              {busy ? "Recording..." : "Record refund"}
            </Button>
          </div>
        </form>
      ) : state !== "VERIFIED" ? (
        <p className="muted-line">Only a verified payment can be recorded as refunded.</p>
      ) : !canManageRefunds ? (
        <p className="muted-line">Only an owner or admin can record refunds.</p>
      ) : null}
      {done ? <p className="record-meta">{done}</p> : null}
    </div>
  );
}
