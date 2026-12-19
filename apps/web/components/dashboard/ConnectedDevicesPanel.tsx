"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import {
  ArrowUpDown,
  Ban,
  ChevronDown,
  ChevronRight,
  Copy,
  Eye,
  MoreHorizontal,
  PauseCircle,
  Pencil,
  Play,
  Plus,
  Radio,
  RefreshCw,
  Search,
  Smartphone,
  TriangleAlert,
  Trash2,
  Wifi,
  WifiOff,
  type LucideIcon,
} from "lucide-react";

import { api } from "@/lib/api";
import { formatDate, formatSince } from "@/lib/format";
import type { Device } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import {
  Badge,
  Button,
  Dialog,
  Drawer,
  EmptyState,
  ErrorLine,
  Field,
  Input,
  KeyValueList,
  Loading,
  Notice,
  Panel,
  Toast,
  CopyButton,
} from "@/components/ui/Primitives";

type DevicesResponse = {
  devices: Device[];
  pagination: {
    total: number;
    page: number;
    page_size: number;
    total_pages: number;
    has_more: boolean;
  };
  summary: {
    total: number;
    monitoring: number;
    paused: number;
    needs_attention: number;
  };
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

type TabId = "all" | "active" | "paused" | "revoked";
type PillTone = "emerald" | "amber" | "slate" | "rose";

const TABS: { id: TabId; label: string }[] = [
  { id: "all", label: "All" },
  { id: "active", label: "Active" },
  { id: "paused", label: "Paused" },
  { id: "revoked", label: "Revoked" },
];

function deviceStatus(device: Device): "active" | "paused" | "offline" | "needs_attention" | "revoked" {
  if (device.revoked_at) return "revoked";
  if (device.paused_at) return "paused";
  const lastSeen = device.last_seen_at ? new Date(device.last_seen_at).getTime() : 0;
  if (!lastSeen || Date.now() - lastSeen > 45 * 60 * 1000) return "offline";
  if (!device.monitoring_enabled) return "needs_attention";
  return "active";
}

function monitoringStatus(device: Device): "monitoring" | "paused" | "permission_required" | "not_configured" {
  if (device.revoked_at) return "not_configured";
  if (device.paused_at) return "paused";
  if (!device.monitoring_enabled) return "permission_required";
  return "monitoring";
}

function statusLabel(status: string) {
  switch (status) {
    case "active":
      return "Online";
    case "paused":
      return "Paused";
    case "offline":
      return "Offline";
    case "needs_attention":
      return "Needs attention";
    case "revoked":
      return "Revoked";
    default:
      return status;
  }
}

function statusTone(status: string): PillTone {
  switch (status) {
    case "active":
      return "emerald";
    case "paused":
      return "slate";
    case "offline":
    case "needs_attention":
      return "amber";
    case "revoked":
      return "rose";
    default:
      return "slate";
  }
}

function statusIcon(status: string): LucideIcon {
  switch (status) {
    case "active":
      return Wifi;
    case "paused":
      return PauseCircle;
    case "needs_attention":
      return TriangleAlert;
    case "offline":
      return WifiOff;
    case "revoked":
      return Ban;
    default:
      return WifiOff;
  }
}

function monitoringLabel(status: string) {
  switch (status) {
    case "monitoring":
      return "Monitoring";
    case "paused":
      return "Paused";
    case "permission_required":
      return "Permission required";
    case "not_configured":
      return "Not configured";
    default:
      return status;
  }
}

function monitoringTone(status: string): PillTone {
  switch (status) {
    case "monitoring":
      return "emerald";
    case "paused":
      return "slate";
    case "permission_required":
      return "amber";
    case "not_configured":
      return "slate";
    default:
      return "slate";
  }
}

function monitoringIcon(status: string): LucideIcon {
  switch (status) {
    case "monitoring":
      return Radio;
    case "paused":
      return PauseCircle;
    case "permission_required":
      return TriangleAlert;
    default:
      return Ban;
  }
}

function maskId(id: string) {
  if (id.length <= 8) return id;
  return `••••${id.slice(-6)}`;
}

function tabMatches(device: Device, tab: TabId) {
  if (tab === "active") return !device.revoked_at && !device.paused_at;
  if (tab === "paused") return !device.revoked_at && Boolean(device.paused_at);
  if (tab === "revoked") return Boolean(device.revoked_at);
  return true;
}

export function ConnectedDevicesPanel() {
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [tab, setTab] = useState<TabId>("all");
  const [statusFilter, setStatusFilter] = useState("");
  const [monitoringFilter, setMonitoringFilter] = useState("");
  const [androidFilter, setAndroidFilter] = useState("");
  const [sort, setSort] = useState("last_activity");
  const [page, setPage] = useState(1);

  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [detailRevision, setDetailRevision] = useState(0);
  const [activity, setActivity] = useState<ActivityEntry[]>([]);
  const [activityError, setActivityError] = useState("");

  const [renameTarget, setRenameTarget] = useState<Device | null>(null);
  const [renameName, setRenameName] = useState("");
  const [pauseTarget, setPauseTarget] = useState<{ device: Device; paused: boolean } | null>(null);
  const [revokeTarget, setRevokeTarget] = useState<Device | null>(null);

  const [busy, setBusy] = useState("");
  const [error, setError] = useState("");
  const [toast, setToast] = useState("");
  const [openMenuId, setOpenMenuId] = useState<string | null>(null);
  const [refreshing, setRefreshing] = useState(false);
  const menuWrapRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    const handle = window.setTimeout(() => setDebouncedSearch(search), 300);
    return () => window.clearTimeout(handle);
  }, [search]);

  useEffect(() => {
    if (!openMenuId) return;
    function onPointerDown(event: MouseEvent) {
      if (menuWrapRef.current && !menuWrapRef.current.contains(event.target as Node)) {
        setOpenMenuId(null);
      }
    }
    function onKey(event: KeyboardEvent) {
      if (event.key === "Escape") setOpenMenuId(null);
    }
    document.addEventListener("mousedown", onPointerDown);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("mousedown", onPointerDown);
      document.removeEventListener("keydown", onKey);
    };
  }, [openMenuId]);

  const path = useMemo(() => {
    const params = new URLSearchParams();
    if (debouncedSearch) params.set("search", debouncedSearch);
    if (statusFilter) params.set("status", statusFilter);
    if (monitoringFilter) params.set("monitoring", monitoringFilter);
    if (androidFilter) params.set("android_version", androidFilter);
    if (sort) params.set("sort", sort);
    params.set("page", String(page));
    params.set("limit", "20");
    return `/v1/devices?${params.toString()}`;
  }, [debouncedSearch, statusFilter, monitoringFilter, androidFilter, sort, page]);

  const devicesState = useApi<DevicesResponse>(path, "Could not load connected devices.");

  const devicesData = devicesState.data;
  const devices = useMemo(() => devicesData?.devices ?? [], [devicesData]);
  const pagination = devicesData?.pagination;

  const selectedDevice = useMemo(
    () => devices.find((device) => device.id === selectedId) ?? null,
    [devices, selectedId],
  );

  useEffect(() => {
    if (!selectedId) return;
    let active = true;
    void api<{ activity: ActivityEntry[] }>(`/v1/devices/${selectedId}/activity`)
      .then((response) => {
        if (active) setActivity(response.activity ?? []);
      })
      .catch((cause) => {
        if (active) setActivityError(cause instanceof Error ? cause.message : "Could not load activity.");
      });
    return () => {
      active = false;
    };
  }, [selectedId, detailRevision]);

  const androidVersions = useMemo(() => {
    const values = new Set<string>();
    for (const device of devices) {
      if (device.os_version) values.add(device.os_version);
    }
    return Array.from(values).sort();
  }, [devices]);

  // Counts come from the loaded device list so the cards always match the table.
  const counts = useMemo(() => {
    const total = Math.max(pagination?.total ?? 0, devices.length);
    let monitoring = 0;
    let paused = 0;
    let needsAttention = 0;
    let lifecycleActive = 0;
    let lifecyclePaused = 0;
    let lifecycleRevoked = 0;
    for (const device of devices) {
      const status = deviceStatus(device);
      if (status === "active") monitoring += 1;
      if (status === "paused") paused += 1;
      if (status === "offline" || status === "needs_attention") needsAttention += 1;
      if (device.revoked_at) lifecycleRevoked += 1;
      else if (device.paused_at) lifecyclePaused += 1;
      else lifecycleActive += 1;
    }
    return {
      total,
      monitoring,
      paused,
      needsAttention,
      tabs: {
        all: total,
        active: lifecycleActive,
        paused: lifecyclePaused,
        revoked: lifecycleRevoked,
      } as Record<TabId, number>,
    };
  }, [devices, pagination?.total]);

  const visibleDevices = useMemo(
    () => devices.filter((device) => tabMatches(device, tab)),
    [devices, tab],
  );

  const neverSynced = useMemo(
    () => devices.find((device) => !device.revoked_at && !device.paused_at && !device.last_seen_at) ?? null,
    [devices],
  );

  const hasActiveFilters = Boolean(search.trim() || statusFilter || monitoringFilter || androidFilter || tab !== "all");

  function refreshAll() {
    setRefreshing(true);
    devicesState.reload();
    if (selectedId) setDetailRevision((value) => value + 1);
    window.setTimeout(() => setRefreshing(false), 800);
  }

  function copyId(id: string) {
    void navigator.clipboard
      .writeText(id)
      .then(() => {
        setToast("");
        window.setTimeout(() => setToast("Device ID copied."), 10);
      })
      .catch(() => {
        setToast("Could not copy the device ID.");
      });
  }

  function openDetails(device: Device) {
    setOpenMenuId(null);
    setActivity([]);
    setActivityError("");
    setSelectedId(device.id);
  }

  async function setPaused(device: Device, paused: boolean) {
    setBusy(device.id);
    setError("");
    try {
      await api(`/v1/devices/${device.id}/status`, { method: "POST", body: { paused } });
      setToast(paused ? `${device.name} is paused.` : `${device.name} is running again.`);
      devicesState.reload();
      if (selectedId === device.id) setDetailRevision((value) => value + 1);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not change the device state.");
    } finally {
      setBusy("");
      setPauseTarget(null);
    }
  }

  async function rename() {
    if (!renameTarget) return;
    setBusy(renameTarget.id);
    setError("");
    try {
      await api(`/v1/devices/${renameTarget.id}`, { method: "PATCH", body: { name: renameName.trim() } });
      setToast(`${renameTarget.name} was renamed.`);
      setRenameTarget(null);
      devicesState.reload();
      if (selectedId === renameTarget.id) setDetailRevision((value) => value + 1);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not rename the device.");
    } finally {
      setBusy("");
    }
  }

  async function revoke() {
    if (!revokeTarget) return;
    setBusy(revokeTarget.id);
    setError("");
    try {
      await api(`/v1/devices/${revokeTarget.id}`, { method: "DELETE" });
      setToast(`${revokeTarget.name} was revoked.`);
      setRevokeTarget(null);
      if (selectedId === revokeTarget.id) setSelectedId(null);
      devicesState.reload();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not revoke the device.");
    } finally {
      setBusy("");
    }
  }

  function clearFilters() {
    setSearch("");
    setDebouncedSearch("");
    setTab("all");
    setStatusFilter("");
    setMonitoringFilter("");
    setAndroidFilter("");
    setSort("last_activity");
    setPage(1);
  }

  const totalCount = counts.total;
  const totalPages = pagination?.total_pages ?? 1;

  return (
    <div className="cd-page">
      <header className="cd-header">
        <div className="cd-header-copy">
          <nav className="cd-breadcrumb" aria-label="Breadcrumb">
            <span>Devices &amp; Accounts</span>
            <ChevronRight size={13} aria-hidden="true" />
            <span aria-current="page">Connected devices</span>
          </nav>
          <h1>Connected devices</h1>
          <p>Manage the phones paired with your workspace and watch their payment message sync health.</p>
        </div>
        <div className="cd-header-actions">
          <button type="button" className="cd-btn cd-btn-outline" onClick={refreshAll}>
            <RefreshCw size={15} aria-hidden="true" className={refreshing ? "cd-spin" : undefined} />
            Refresh
          </button>
          <button
            type="button"
            className="cd-btn cd-btn-primary"
            onClick={() => {
              window.location.hash = "#pair-phone";
            }}
          >
            <Plus size={16} aria-hidden="true" />
            Pair a new device
          </button>
        </div>
      </header>

      <ErrorLine message={error} />
      <ErrorLine message={devicesState.error} />

      <section className="cd-kpi-grid" aria-label="Device summary">
        <article className="cd-kpi">
          <div className="cd-kpi-body">
            <span className="cd-kpi-label">Total devices</span>
            <span className="cd-kpi-value">{counts.total}</span>
            <span className="cd-kpi-note">All devices paired to this workspace</span>
          </div>
          <span className="cd-kpi-icon" data-tone="emerald" aria-hidden="true">
            <Smartphone size={17} />
          </span>
        </article>
        <article className="cd-kpi">
          <div className="cd-kpi-body">
            <span className="cd-kpi-label">Monitoring</span>
            <span className="cd-kpi-value">{counts.monitoring}</span>
            <span className="cd-kpi-note">Online and forwarding messages</span>
          </div>
          <span className="cd-kpi-icon" data-tone="sky" aria-hidden="true">
            <Radio size={17} />
          </span>
        </article>
        <article className="cd-kpi">
          <div className="cd-kpi-body">
            <span className="cd-kpi-label">Paused</span>
            <span className="cd-kpi-value">{counts.paused}</span>
            <span className="cd-kpi-note">Temporarily stopped, pairing kept</span>
          </div>
          <span className="cd-kpi-icon" data-tone="slate" aria-hidden="true">
            <PauseCircle size={17} />
          </span>
        </article>
        <article className="cd-kpi">
          <div className="cd-kpi-body">
            <span className="cd-kpi-label">Needs attention</span>
            <span className="cd-kpi-value">{counts.needsAttention}</span>
            <span className="cd-kpi-note">Offline or missing SMS permission</span>
          </div>
          <span className="cd-kpi-icon" data-tone="amber" aria-hidden="true">
            <TriangleAlert size={17} />
          </span>
        </article>
      </section>

      <section className="cd-card" aria-label="Devices">
        <div className="cd-card-head">
          <div>
            <h2>Devices</h2>
            <p>All devices registered to this workspace.</p>
          </div>
          <div className="cd-tabs" role="tablist" aria-label="Device lifecycle">
            {TABS.map((item) => (
              <button
                key={item.id}
                type="button"
                role="tab"
                aria-selected={tab === item.id}
                className="cd-tab"
                onClick={() => setTab(item.id)}
              >
                {item.label}
                <span className="cd-tab-count">{counts.tabs[item.id]}</span>
              </button>
            ))}
          </div>
        </div>

        <div className="cd-toolbar" role="search">
          <label className="cd-search">
            <span className="sr-only">Search devices</span>
            <Search size={15} aria-hidden="true" />
            <input
              value={search}
              onChange={(event) => {
                setSearch(event.target.value);
                setPage(1);
              }}
              placeholder="Search device name, model, or ID..."
            />
          </label>

          <label className="cd-select cd-select-status">
            <span className="sr-only">Status</span>
            <select
              value={statusFilter}
              onChange={(event) => {
                setStatusFilter(event.target.value);
                setPage(1);
              }}
            >
              <option value="">Status</option>
              <option value="active">Online</option>
              <option value="offline">Offline</option>
              <option value="needs_attention">Needs attention</option>
              <option value="paused">Paused</option>
              <option value="revoked">Revoked</option>
            </select>
            <ChevronDown size={14} aria-hidden="true" />
          </label>

          <label className="cd-select cd-select-monitoring">
            <span className="sr-only">Monitoring</span>
            <select
              value={monitoringFilter}
              onChange={(event) => {
                setMonitoringFilter(event.target.value);
                setPage(1);
              }}
            >
              <option value="">Monitoring</option>
              <option value="monitoring">Monitoring</option>
              <option value="paused">Paused</option>
              <option value="permission_required">Permission required</option>
              <option value="not_configured">Not configured</option>
            </select>
            <ChevronDown size={14} aria-hidden="true" />
          </label>

          <label className="cd-select cd-select-android">
            <span className="sr-only">Android version</span>
            <select
              value={androidFilter}
              onChange={(event) => {
                setAndroidFilter(event.target.value);
                setPage(1);
              }}
            >
              <option value="">Android version</option>
              {androidVersions.map((version) => (
                <option key={version} value={version}>
                  Android {version}
                </option>
              ))}
            </select>
            <ChevronDown size={14} aria-hidden="true" />
          </label>

          <label className="cd-select cd-select-sort">
            <span className="sr-only">Sort</span>
            <ArrowUpDown size={13} aria-hidden="true" className="cd-select-leading" />
            <select
              value={sort}
              onChange={(event) => {
                setSort(event.target.value);
                setPage(1);
              }}
            >
              <option value="last_activity">Sort: Last activity</option>
              <option value="name">Sort: Device name</option>
              <option value="registration">Sort: Registration date</option>
              <option value="status">Sort: Device status</option>
            </select>
            <ChevronDown size={14} aria-hidden="true" />
          </label>

          {hasActiveFilters ? (
            <button type="button" className="cd-clear" onClick={clearFilters}>
              Clear filters
            </button>
          ) : null}
        </div>

        {!devicesState.data ? (
          <div className="cd-loading">
            <Loading label="Loading connected devices" />
          </div>
        ) : devices.length === 0 ? (
          hasActiveFilters ? (
            <div className="cd-empty">
              <span className="cd-empty-icon" aria-hidden="true">
                <Search size={19} />
              </span>
              <strong>No devices match your filters</strong>
              <p>Try a different search term or clear the filters to see every device.</p>
              <button type="button" className="cd-btn cd-btn-outline" onClick={clearFilters}>
                Clear filters
              </button>
            </div>
          ) : (
            <div className="cd-empty">
              <span className="cd-empty-icon" aria-hidden="true">
                <Smartphone size={19} />
              </span>
              <strong>No devices connected yet</strong>
              <p>Pair an Android phone with SwipPay to start securely forwarding payment messages.</p>
              <button
                type="button"
                className="cd-btn cd-btn-primary"
                onClick={() => {
                  window.location.hash = "#pair-phone";
                }}
              >
                <Plus size={16} aria-hidden="true" />
                Pair a device
              </button>
            </div>
          )
        ) : visibleDevices.length === 0 ? (
          <div className="cd-empty">
            <span className="cd-empty-icon" aria-hidden="true">
              <Search size={19} />
            </span>
            <strong>No {tab} devices</strong>
            <p>There are no devices in this view. Switch to All to see every device.</p>
            <button type="button" className="cd-btn cd-btn-outline" onClick={clearFilters}>
              Clear filters
            </button>
          </div>
        ) : (
          <>
            <div className="cd-table-wrap">
              <table className="cd-table" aria-label="Connected devices">
                <thead>
                  <tr>
                    <th scope="col">Device</th>
                    <th scope="col">Status</th>
                    <th scope="col">SMS monitoring</th>
                    <th scope="col">Last sync</th>
                    <th scope="col">Trusted senders</th>
                    <th scope="col" className="cd-col-actions">
                      Actions
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {visibleDevices.map((device) => {
                    const status = deviceStatus(device);
                    const monitoring = monitoringStatus(device);
                    const StatusIcon = statusIcon(status);
                    const MonitoringIcon = monitoringIcon(monitoring);
                    const subParts = [device.model, device.app_version ? `App ${device.app_version}` : null].filter(Boolean);
                    const menuOpen = openMenuId === device.id;
                    const tooltipLabel = device.last_seen_at ? formatDate(device.last_seen_at) : "Never synced";
                    return (
                      <tr key={device.id}>
                        <td>
                          <div className="cd-device-cell">
                            <span className="cd-device-icon" aria-hidden="true">
                              <Smartphone size={18} />
                            </span>
                            <div className="cd-device-info">
                              <div className="cd-device-title">
                                <span className="cd-device-name">{device.name}</span>
                                {device.os_version ? (
                                  <span className="cd-os-pill">Android {device.os_version}</span>
                                ) : null}
                              </div>
                              {subParts.length > 0 ? <span className="cd-device-sub">{subParts.join(" · ")}</span> : null}
                              <span className="cd-device-id">
                                <span title={device.id}>{maskId(device.id)}</span>
                                <button
                                  type="button"
                                  className="cd-copy-btn"
                                  aria-label={`Copy device ID for ${device.name}`}
                                  onClick={() => copyId(device.id)}
                                >
                                  <Copy size={13} aria-hidden="true" />
                                </button>
                              </span>
                            </div>
                          </div>
                        </td>
                        <td>
                          <span className="cd-pill" data-tone={statusTone(status)}>
                            <StatusIcon size={12} aria-hidden="true" />
                            {statusLabel(status)}
                          </span>
                        </td>
                        <td>
                          <span className="cd-pill" data-tone={monitoringTone(monitoring)}>
                            <MonitoringIcon size={12} aria-hidden="true" />
                            {monitoringLabel(monitoring)}
                          </span>
                        </td>
                        <td>
                          {device.last_seen_at ? (
                            <span className="cd-sync" title={tooltipLabel}>
                              {formatSince(device.last_seen_at)}
                            </span>
                          ) : (
                            <span className="cd-sync cd-muted">Never</span>
                          )}
                        </td>
                        <td>
                          <button
                            type="button"
                            className="cd-sender-pill"
                            onClick={() => openDetails(device)}
                            aria-label={`Trusted senders for ${device.name}`}
                          >
                            {device.trusted_sender_count} {device.trusted_sender_count === 1 ? "sender" : "senders"}
                          </button>
                        </td>
                        <td className="cd-col-actions">
                          <div className="cd-row-actions">
                            <button type="button" className="cd-btn cd-btn-outline cd-btn-sm" onClick={() => openDetails(device)}>
                              View
                            </button>
                            <div className="cd-menu-wrap" ref={menuOpen ? menuWrapRef : undefined}>
                              <button
                                type="button"
                                className="cd-icon-btn"
                                aria-label={`More actions for ${device.name}`}
                                aria-haspopup="menu"
                                aria-expanded={menuOpen}
                                onClick={() => setOpenMenuId(menuOpen ? null : device.id)}
                              >
                                <MoreHorizontal size={16} aria-hidden="true" />
                              </button>
                              {menuOpen ? (
                                <div className="cd-menu" role="menu" aria-label={`Actions for ${device.name}`}>
                                  <button type="button" role="menuitem" onClick={() => openDetails(device)}>
                                    <Eye size={14} aria-hidden="true" />
                                    View details
                                  </button>
                                  {!device.revoked_at ? (
                                    <>
                                      <button
                                        type="button"
                                        role="menuitem"
                                        disabled={busy === device.id}
                                        onClick={() => {
                                          setOpenMenuId(null);
                                          setRenameTarget(device);
                                          setRenameName(device.name);
                                        }}
                                      >
                                        <Pencil size={14} aria-hidden="true" />
                                        Rename
                                      </button>
                                      <button
                                        type="button"
                                        role="menuitem"
                                        disabled={busy === device.id}
                                        onClick={() => {
                                          const paused = !device.paused_at;
                                          setOpenMenuId(null);
                                          setPauseTarget({ device, paused });
                                        }}
                                      >
                                        {device.paused_at ? (
                                          <Play size={14} aria-hidden="true" />
                                        ) : (
                                          <PauseCircle size={14} aria-hidden="true" />
                                        )}
                                        {device.paused_at ? "Resume device" : "Pause device"}
                                      </button>
                                      <div className="cd-menu-divider" role="separator" />
                                      <button
                                        type="button"
                                        role="menuitem"
                                        className="cd-menu-danger"
                                        disabled={busy === device.id}
                                        onClick={() => {
                                          setOpenMenuId(null);
                                          setRevokeTarget(device);
                                        }}
                                      >
                                        <Trash2 size={14} aria-hidden="true" />
                                        Revoke access
                                      </button>
                                    </>
                                  ) : null}
                                </div>
                              ) : null}
                            </div>
                          </div>
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
            <div className="cd-table-foot">
              <span className="cd-foot-count">
                Showing {visibleDevices.length} of {totalCount} devices
              </span>
              {totalPages > 1 ? (
                <div className="cd-foot-nav">
                  <button
                    type="button"
                    className="cd-btn cd-btn-outline cd-btn-sm"
                    onClick={() => setPage((value) => Math.max(1, value - 1))}
                    disabled={(pagination?.page ?? 1) <= 1}
                  >
                    Previous
                  </button>
                  <span className="cd-foot-page">
                    Page {pagination?.page ?? 1} of {totalPages}
                  </span>
                  <button
                    type="button"
                    className="cd-btn cd-btn-outline cd-btn-sm"
                    onClick={() => setPage((value) => value + 1)}
                    disabled={!pagination?.has_more}
                  >
                    Next
                  </button>
                </div>
              ) : null}
            </div>
          </>
        )}
      </section>

      {neverSynced ? (
        <div className="cd-callout" role="status">
          <span className="cd-callout-icon" aria-hidden="true">
            <TriangleAlert size={16} />
          </span>
          <div className="cd-callout-text">
            <strong>{neverSynced.name} hasn&apos;t synced yet</strong>
            <span>Open the SwipPay app on the phone, finish setup, and wait for its first sync.</span>
          </div>
          <button type="button" className="cd-btn cd-btn-outline" onClick={() => openDetails(neverSynced)}>
            View setup steps
          </button>
        </div>
      ) : null}

      <Drawer open={selectedId !== null} title={selectedDevice?.name ?? "Device"} onClose={() => setSelectedId(null)}>
        {selectedDevice ? (
          <div className="stack">
            <div className="provider-detail-head">
              <Smartphone size={28} />
              <div>
                <h2>{selectedDevice.name}</h2>
                <p className="data-meta">{selectedDevice.model || selectedDevice.platform}</p>
              </div>
              <Badge
                tone={
                  deviceStatus(selectedDevice) === "active"
                    ? "verified"
                    : deviceStatus(selectedDevice) === "paused"
                      ? "review"
                      : deviceStatus(selectedDevice) === "revoked"
                        ? "rejected"
                        : deviceStatus(selectedDevice) === "needs_attention"
                          ? "fraud"
                          : "neutral"
                }
              >
                {statusLabel(deviceStatus(selectedDevice))}
              </Badge>
            </div>

            <Panel title="Device information">
              <KeyValueList
                items={[
                  { label: "Device name", value: selectedDevice.name },
                  { label: "Device model", value: selectedDevice.model || "—" },
                  { label: "Android version", value: selectedDevice.os_version ? `Android ${selectedDevice.os_version}` : "—" },
                  { label: "Application version", value: selectedDevice.app_version || "—" },
                  { label: "Device ID", value: <span className="mono">{maskId(selectedDevice.id)} <CopyButton value={selectedDevice.id} label="Copy" /></span> },
                  { label: "Registration date", value: formatDate(selectedDevice.created_at) },
                  { label: "Last successful sync", value: formatSince(selectedDevice.last_seen_at) },
                  { label: "Last known connection", value: statusLabel(deviceStatus(selectedDevice)) },
                  { label: "Workspace", value: "Current workspace" },
                ]}
              />
            </Panel>

            <Panel title="Connection status">
              <KeyValueList
                items={[
                  { label: "Connection state", value: statusLabel(deviceStatus(selectedDevice)) },
                  { label: "Last heartbeat", value: formatSince(selectedDevice.last_heartbeat_at) },
                  { label: "Last successful API communication", value: formatSince(selectedDevice.last_seen_at) },
                  { label: "Last successful message forwarding", value: formatSince(selectedDevice.last_forwarded_at ?? null) },
                  { label: "Configuration version", value: selectedDevice.config_version },
                  { label: "Last configuration synchronization", value: formatSince(selectedDevice.last_seen_at) },
                ]}
              />
              {deviceStatus(selectedDevice) === "offline" ? (
                <Notice tone="warn">This device has not communicated recently. Last contact: {formatDate(selectedDevice.last_seen_at)}.</Notice>
              ) : null}
            </Panel>

            <Panel title="SMS monitoring status">
              <KeyValueList
                items={[
                  { label: "Monitoring", value: monitoringLabel(monitoringStatus(selectedDevice)) },
                  { label: "Relevant permissions", value: monitoringStatus(selectedDevice) === "permission_required" ? "Permission unavailable" : "Reported by device" },
                  { label: "Receiver / monitor service", value: selectedDevice.monitoring_enabled ? "Active" : "Inactive" },
                  { label: "Last successful message received", value: formatSince(selectedDevice.last_forwarded_at ?? null) },
                  { label: "Last forwarded payment message", value: formatSince(selectedDevice.last_forwarded_at ?? null) },
                  { label: "Forwarding errors", value: "None reported" },
                  { label: "Configuration version", value: selectedDevice.config_version },
                ]}
              />
              {monitoringStatus(selectedDevice) === "permission_required" ? (
                <Notice tone="warn">
                  Android permissions or monitoring configuration need attention. Open the SwipPay app on the phone and grant SMS access.
                </Notice>
              ) : null}
            </Panel>

            <Panel title="Device activity">
              <ErrorLine message={activityError} />
              {activity.length === 0 ? (
                <EmptyState title="No activity recorded yet">Device events will appear here.</EmptyState>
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

            <div className="row-actions">
              <Button size="sm" variant="secondary" onClick={() => { setRenameTarget(selectedDevice); setRenameName(selectedDevice.name); }}>
                Rename
              </Button>
              {selectedDevice.paused_at ? (
                <Button size="sm" variant="secondary" onClick={() => setPauseTarget({ device: selectedDevice, paused: false })} disabled={busy === selectedDevice.id}>
                  Resume
                </Button>
              ) : (
                <Button size="sm" variant="quiet" onClick={() => setPauseTarget({ device: selectedDevice, paused: true })} disabled={busy === selectedDevice.id}>
                  Pause
                </Button>
              )}
              {!selectedDevice.revoked_at ? (
                <Button size="sm" variant="danger" onClick={() => setRevokeTarget(selectedDevice)}>
                  Revoke
                </Button>
              ) : null}
            </div>
          </div>
        ) : (
          <Loading label="Loading device" />
        )}
      </Drawer>

      <Dialog
        open={renameTarget !== null}
        title="Rename device"
        onClose={() => setRenameTarget(null)}
        actions={
          <>
            <Button variant="secondary" onClick={() => setRenameTarget(null)} disabled={busy !== ""}>
              Cancel
            </Button>
            <Button onClick={rename} disabled={busy !== "" || !renameName.trim()}>
              {busy ? "Saving…" : "Save name"}
            </Button>
          </>
        }
      >
        <div className="stack">
          <ErrorLine message={error} />
          <Field label="Device name">
            <Input value={renameName} onChange={(event) => setRenameName(event.target.value)} />
          </Field>
        </div>
      </Dialog>

      <Dialog
        open={pauseTarget !== null}
        title={pauseTarget?.paused ? "Pause monitoring?" : "Resume monitoring?"}
        onClose={() => setPauseTarget(null)}
        actions={
          <>
            <Button variant="secondary" onClick={() => setPauseTarget(null)} disabled={busy !== ""}>
              Cancel
            </Button>
            <Button
              variant={pauseTarget?.paused ? "danger" : "primary"}
              onClick={() => pauseTarget && setPaused(pauseTarget.device, pauseTarget.paused)}
              disabled={busy !== ""}
            >
              {busy ? "Working…" : pauseTarget?.paused ? "Pause" : "Resume"}
            </Button>
          </>
        }
      >
        <div className="stack">
          <ErrorLine message={error} />
          <p>
            {pauseTarget?.paused
              ? "This device will stop forwarding payment messages. Messages already received or queued will not be discarded."
              : "Monitoring will resume if the device is still authorized and required permissions are available."}
          </p>
        </div>
      </Dialog>

      <Dialog
        open={revokeTarget !== null}
        title="Revoke this device permanently?"
        onClose={() => setRevokeTarget(null)}
        actions={
          <>
            <Button variant="secondary" onClick={() => setRevokeTarget(null)} disabled={busy !== ""}>
              Keep it
            </Button>
            <Button variant="danger" onClick={revoke} disabled={busy !== ""}>
              {busy ? "Revoking…" : "Revoke permanently"}
            </Button>
          </>
        }
      >
        <div className="stack">
          <ErrorLine message={error} />
          <p>
            {revokeTarget?.name} will be refused immediately and its credentials can never be used again. Historical
            records and transactions remain available. To monitor again you must pair a device from scratch.
          </p>
        </div>
      </Dialog>

      {toast ? <Toast message={toast} tone={toast.startsWith("Could not") ? "error" : "success"} /> : null}
    </div>
  );
}
