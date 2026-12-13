"use client";

import { useState } from "react";

import { api } from "@/lib/api";
import { formatDate, formatSince } from "@/lib/format";
import type { Device } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import {
  Badge,
  Button,
  Dialog,
  EmptyState,
  ErrorLine,
  FilterBar,
  FilterChip,
  KeyValueList,
  Loading,
  Notice,
  Panel,
  Toast,
} from "@/components/ui/Primitives";

type View = "running" | "paused" | "revoked";

/**
 * The phones, and what can be done to each one.
 *
 * Two different refusals live here. Pausing is reversible: the phone keeps its
 * pairing and its key and comes back exactly as it was. Revoking is permanent:
 * the key can never be used again and the phone must be paired afresh. The
 * distinction matters at 2am, so it is spelled out on the card rather than
 * implied by a button label.
 */
export function ConnectedPhonePanel() {
  const devices = useApi<{ devices: Device[] }>("/v1/devices", "Could not load your phones.");
  const [view, setView] = useState<View>("running");
  const [busy, setBusy] = useState("");
  const [error, setError] = useState("");
  const [toast, setToast] = useState("");
  const [revokeTarget, setRevokeTarget] = useState<Device | null>(null);

  const all = devices.data?.devices ?? [];
  const running = all.filter((device) => !device.revoked_at && !device.paused_at);
  const paused = all.filter((device) => !device.revoked_at && device.paused_at);
  const revoked = all.filter((device) => device.revoked_at);
  const shown = view === "running" ? running : view === "paused" ? paused : revoked;

  async function setPaused(device: Device, paused: boolean) {
    setBusy(device.id);
    setError("");
    try {
      await api(`/v1/devices/${device.id}/status`, { method: "POST", body: { paused } });
      setToast(paused ? `${device.name} is paused.` : `${device.name} is running again.`);
      devices.reload();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not change the phone's state.");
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
      devices.reload();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not revoke the phone.");
    } finally {
      setBusy("");
    }
  }

  return (
    <div className="stack">
      <ErrorLine message={error} />
      <ErrorLine message={devices.error} />

      <Panel
        title="Connected phones"
        description="Every phone that has ever been paired with this account. Paused phones keep their pairing; revoked ones do not."
        actions={
          <FilterBar>
            <FilterChip active={view === "running"} onClick={() => setView("running")}>
              Running {running.length}
            </FilterChip>
            <FilterChip active={view === "paused"} onClick={() => setView("paused")}>
              Paused {paused.length}
            </FilterChip>
            <FilterChip active={view === "revoked"} onClick={() => setView("revoked")}>
              Revoked {revoked.length}
            </FilterChip>
          </FilterBar>
        }
      >
        {!devices.data ? (
          <Loading label="Loading your phones" />
        ) : shown.length === 0 ? (
          <EmptyState
            title={
              view === "running"
                ? "No phone is running."
                : view === "paused"
                  ? "No phone is paused."
                  : "No phone has been revoked."
            }
          >
            {view === "running"
              ? "Pair a phone and turn monitoring on so payment messages can be read and verified."
              : view === "revoked"
                ? "Revoking is permanent, so this list is the record of phones you have retired."
                : "Pausing is for a phone you mean to bring back."}
          </EmptyState>
        ) : (
          <div className="record-list">
            {shown.map((device) => (
              <article className="record" key={device.id}>
                <div className="record-top">
                  <div>
                    <p className="record-title">{device.name}</p>
                    <p className="record-meta">
                      <span>{device.platform === "android" ? "Android" : device.platform}</span>
                      {device.app_version ? <span>App {device.app_version}</span> : null}
                      <span>Paired {formatDate(device.created_at)}</span>
                    </p>
                  </div>
                  <div className="record-actions">
                    <Badge
                      tone={device.revoked_at ? "rejected" : device.paused_at ? "review" : device.monitoring_enabled ? "verified" : "neutral"}
                    >
                      {device.revoked_at
                        ? "Revoked"
                        : device.paused_at
                          ? "Paused"
                          : device.monitoring_enabled
                            ? "Monitoring"
                            : "Monitoring off"}
                    </Badge>
                    {device.revoked_at ? null : device.paused_at ? (
                      <Button variant="secondary" size="sm" onClick={() => setPaused(device, false)} disabled={busy === device.id}>
                        {busy === device.id ? "Working…" : "Resume"}
                      </Button>
                    ) : (
                      <Button variant="quiet" size="sm" onClick={() => setPaused(device, true)} disabled={busy === device.id}>
                        {busy === device.id ? "Working…" : "Pause"}
                      </Button>
                    )}
                    {device.revoked_at ? null : (
                      <Button variant="danger" size="sm" onClick={() => setRevokeTarget(device)}>
                        Revoke
                      </Button>
                    )}
                  </div>
                </div>
                <KeyValueList
                  items={[
                    { label: "Last synchronization", value: formatSince(device.last_seen_at) },
                    { label: "Last heartbeat", value: formatSince(device.last_heartbeat_at) },
                    { label: "Configuration version", value: device.config_version },
                    {
                      label: "Paused",
                      value: device.paused_at ? formatDate(device.paused_at) : "—",
                    },
                    {
                      label: "Revoked",
                      value: device.revoked_at ? formatDate(device.revoked_at) : "—",
                    },
                  ]}
                />
                {device.paused_at ? (
                  <Notice>
                    This phone is paused, so its uploads are refused and nothing it sends will be verified until you
                    resume it. Its pairing and trusted senders are untouched.
                  </Notice>
                ) : null}
              </article>
            ))}
          </div>
        )}
      </Panel>

      <Dialog
        open={revokeTarget !== null}
        title="Revoke this phone permanently?"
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
          {revokeTarget?.name} will be refused immediately and its key can never be used again. This cannot be undone —
          to monitor again you must pair a phone from scratch. If you only want to stop it for now, pause it instead.
        </p>
      </Dialog>

      {toast ? <Toast message={toast} tone="success" /> : null}
    </div>
  );
}
