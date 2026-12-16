"use client";

import { useEffect, useMemo, useState } from "react";
import { Smartphone } from "lucide-react";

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
  Select,
  Table,
  Toast,
  Pagination,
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
      return "Active";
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

function statusTone(status: string) {
  switch (status) {
    case "active":
      return "verified";
    case "paused":
      return "review";
    case "offline":
      return "neutral";
    case "needs_attention":
      return "fraud";
    case "revoked":
      return "rejected";
    default:
      return "neutral";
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

function monitoringTone(status: string) {
  switch (status) {
    case "monitoring":
      return "verified";
    case "paused":
      return "review";
    case "permission_required":
      return "fraud";
    case "not_configured":
      return "neutral";
    default:
      return "neutral";
  }
}

function maskId(id: string) {
  if (id.length <= 8) return id;
  return `••••${id.slice(-6)}`;
}

export function ConnectedDevicesPanel() {
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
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

  useEffect(() => {
    const handle = window.setTimeout(() => setDebouncedSearch(search), 300);
    return () => window.clearTimeout(handle);
  }, [search]);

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

  const selectedDevice = useMemo(
    () => devicesState.data?.devices.find((device) => device.id === selectedId) ?? null,
    [devicesState.data?.devices, selectedId],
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
    for (const device of devicesState.data?.devices ?? []) {
      if (device.os_version) values.add(device.os_version);
    }
    return Array.from(values).sort();
  }, [devicesState.data?.devices]);

  const summary = devicesState.data?.summary ?? { total: 0, monitoring: 0, paused: 0, needs_attention: 0 };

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
    setStatusFilter("");
    setMonitoringFilter("");
    setAndroidFilter("");
    setSort("last_activity");
    setPage(1);
  }

  const devices = devicesState.data?.devices ?? [];
  const pagination = devicesState.data?.pagination;

  return (
    <div className="stack">
      <div className="page-heading">
        <div>
          <h1>Connected Devices</h1>
          <p>Manage your connected phones and monitor their payment message forwarding activity.</p>
        </div>
        <Button onClick={() => { window.location.hash = "#pair-phone"; }}>Pair a New Device</Button>
      </div>

      <div className="stat-row">
        <button type="button" className="stat-pill" onClick={() => { setStatusFilter(""); setMonitoringFilter(""); setPage(1); }}>
          <span>Total Devices</span>
          <strong>{summary.total}</strong>
        </button>
        <button type="button" className="stat-pill" onClick={() => { setStatusFilter(""); setMonitoringFilter("monitoring"); setPage(1); }}>
          <span>Monitoring</span>
          <strong>{summary.monitoring}</strong>
        </button>
        <button type="button" className="stat-pill" onClick={() => { setStatusFilter("paused"); setMonitoringFilter(""); setPage(1); }}>
          <span>Paused</span>
          <strong>{summary.paused}</strong>
        </button>
        <button type="button" className="stat-pill" onClick={() => { setStatusFilter("needs_attention"); setMonitoringFilter(""); setPage(1); }}>
          <span>Needs Attention</span>
          <strong>{summary.needs_attention}</strong>
        </button>
      </div>

      <ErrorLine message={error} />
      <ErrorLine message={devicesState.error} />

      <Panel title="Devices" description="All devices registered to this workspace.">
        <div className="toolbar">
          <Field label="Search">
            <Input
              value={search}
              onChange={(event) => { setSearch(event.target.value); setPage(1); }}
              placeholder="Search device name, model or device ID..."
            />
          </Field>
          <Field label="Status">
            <Select value={statusFilter} onChange={(event) => { setStatusFilter(event.target.value); setPage(1); }}>
              <option value="">All statuses</option>
              <option value="active">Active</option>
              <option value="paused">Paused</option>
              <option value="offline">Offline</option>
              <option value="needs_attention">Needs attention</option>
              <option value="revoked">Revoked</option>
            </Select>
          </Field>
          <Field label="Monitoring">
            <Select value={monitoringFilter} onChange={(event) => { setMonitoringFilter(event.target.value); setPage(1); }}>
              <option value="">All monitoring</option>
              <option value="monitoring">Monitoring</option>
              <option value="paused">Paused</option>
              <option value="permission_required">Permission required</option>
              <option value="not_configured">Not configured</option>
            </Select>
          </Field>
          <Field label="Android version">
            <Select value={androidFilter} onChange={(event) => { setAndroidFilter(event.target.value); setPage(1); }}>
              <option value="">All versions</option>
              {androidVersions.map((version) => (
                <option key={version} value={version}>{version}</option>
              ))}
            </Select>
          </Field>
          <Field label="Sort">
            <Select value={sort} onChange={(event) => { setSort(event.target.value); setPage(1); }}>
              <option value="last_activity">Last activity</option>
              <option value="name">Device name</option>
              <option value="registration">Registration date</option>
              <option value="status">Device status</option>
            </Select>
          </Field>
          <div className="toolbar-actions">
            <Button variant="secondary" size="sm" onClick={clearFilters}>Clear filters</Button>
          </div>
        </div>

        {!devicesState.data ? (
          <Loading label="Loading connected devices" />
        ) : devices.length === 0 ? (
          <EmptyState title="No devices connected yet.">
            Pair an Android phone with SwipPay to start securely forwarding payment messages.
            <div className="row-actions">
              <Button size="sm" onClick={() => { window.location.hash = "#pair-phone"; }}>Pair a Device</Button>
            </div>
          </EmptyState>
        ) : (
          <>
            <Table label="Connected devices">
              <thead>
                <tr>
                  <th scope="col">Device</th>
                  <th scope="col">Status</th>
                  <th scope="col">SMS Monitoring</th>
                  <th scope="col">Last Sync</th>
                  <th scope="col">Trusted Senders</th>
                  <th scope="col">Actions</th>
                </tr>
              </thead>
              <tbody>
                {devices.map((device) => {
                  const status = deviceStatus(device);
                  const monitoring = monitoringStatus(device);
                  return (
                    <tr key={device.id}>
                      <td>
                        <div className="provider-row">
                          <Smartphone size={18} />
                          <div>
                            <strong>{device.name}</strong>
                            <p className="data-meta">
                              {[device.model, device.os_version ? `Android ${device.os_version}` : null, device.app_version ? `App ${device.app_version}` : null]
                                .filter(Boolean)
                                .join(" · ")}
                            </p>
                            <p className="data-meta mono">{maskId(device.id)}</p>
                          </div>
                        </div>
                      </td>
                      <td>
                        <Badge tone={statusTone(status)}>{statusLabel(status)}</Badge>
                      </td>
                      <td>
                        <Badge tone={monitoringTone(monitoring)}>{monitoringLabel(monitoring)}</Badge>
                      </td>
                      <td>{formatSince(device.last_seen_at)}</td>
                      <td>
                        <Button size="sm" variant="quiet" onClick={() => { window.location.hash = "#trusted-senders"; }}>
                          {device.trusted_sender_count}
                        </Button>
                      </td>
                      <td>
                        <div className="row-actions">
                          <Button size="sm" variant="secondary" onClick={() => { setActivity([]); setActivityError(""); setSelectedId(device.id); }}>
                            View
                          </Button>
                          {!device.revoked_at ? (
                            <>
                              <Button size="sm" variant="quiet" onClick={() => { setRenameTarget(device); setRenameName(device.name); }}>
                                Rename
                              </Button>
                              {device.paused_at ? (
                                <Button size="sm" variant="quiet" onClick={() => setPauseTarget({ device, paused: false })} disabled={busy === device.id}>
                                  Resume
                                </Button>
                              ) : (
                                <Button size="sm" variant="quiet" onClick={() => setPauseTarget({ device, paused: true })} disabled={busy === device.id}>
                                  Pause
                                </Button>
                              )}
                              <Button size="sm" variant="danger" onClick={() => setRevokeTarget(device)}>
                                Revoke
                              </Button>
                            </>
                          ) : null}
                        </div>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </Table>
            <Pagination
              total={pagination?.total ?? 0}
              shown={devices.length}
              hasMore={pagination?.has_more ?? false}
              canPrevious={(pagination?.page ?? 1) > 1}
              onPrevious={() => setPage((value) => Math.max(1, value - 1))}
              onNext={() => setPage((value) => value + 1)}
            />
          </>
        )}
      </Panel>

      <Drawer open={selectedId !== null} title={selectedDevice?.name ?? "Device"} onClose={() => setSelectedId(null)}>
        {selectedDevice ? (
          <div className="stack">
            <div className="provider-detail-head">
              <Smartphone size={28} />
              <div>
                <h2>{selectedDevice.name}</h2>
                <p className="data-meta">{selectedDevice.model || selectedDevice.platform}</p>
              </div>
              <Badge tone={statusTone(deviceStatus(selectedDevice))}>{statusLabel(deviceStatus(selectedDevice))}</Badge>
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
        <Field label="Device name">
          <Input value={renameName} onChange={(event) => setRenameName(event.target.value)} />
        </Field>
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
        <p>
          {pauseTarget?.paused
            ? "This device will stop forwarding payment messages. Messages already received or queued will not be discarded."
            : "Monitoring will resume if the device is still authorized and required permissions are available."}
        </p>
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
        <p>
          {revokeTarget?.name} will be refused immediately and its credentials can never be used again. Historical
          records and transactions remain available. To monitor again you must pair a device from scratch.
        </p>
      </Dialog>

      {toast ? <Toast message={toast} tone="success" /> : null}
    </div>
  );
}
