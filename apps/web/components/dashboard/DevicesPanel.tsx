"use client";

import { useEffect, useState } from "react";
import Image from "next/image";
import QRCode from "qrcode";

import { ApiError, api } from "@/lib/api";
import { useApi } from "@/lib/useApi";
import { formatDate, formatSince, providerName, trustedSourceLabel } from "@/lib/format";
import type { AuditLog, Device, Pairing, TrustedSender } from "@/lib/types";
import { Badge, Dialog, EmptyState, ErrorLine, KeyValueList, Loading, Notice, Panel } from "@/components/ui/Primitives";

/**
 * Device management.
 *
 * The merchant can see the paired phone and revoke it. The trusted sender list is
 * shown so the merchant knows what the phone is watching, but it is read only
 * here: SMS configuration lives in the Android app and nowhere else.
 */
export function DevicesPanel() {
  const devices = useApi<{ devices: Device[] }>("/v1/devices", "Could not load devices.");
  const senders = useApi<{ trusted_senders: TrustedSender[] }>(
    "/v1/allowed-senders",
    "Could not load trusted senders.",
  );
  const history = useApi<{ audit_logs: AuditLog[] }>(
    "/v1/audit-logs?subject_type=trusted_sender&limit=20",
    "Could not load the configuration history.",
  );

  const [pairing, setPairing] = useState<Pairing | null>(null);
  const [qr, setQr] = useState("");
  const [seconds, setSeconds] = useState(0);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [revokeTarget, setRevokeTarget] = useState<Device | null>(null);

  useEffect(() => {
    if (!pairing) return;
    const timer = setInterval(() => {
      const left = Math.max(0, Math.round((new Date(pairing.expires_at).getTime() - Date.now()) / 1000));
      setSeconds(left);
      if (left === 0) setPairing(null);
    }, 1000);
    return () => clearInterval(timer);
  }, [pairing]);

  async function createPairing() {
    setBusy(true);
    setError("");
    try {
      const result = await api<{ pairing: Pairing }>("/v1/devices/pairing", { method: "POST" });
      setPairing(result.pairing);
      setQr(
        await QRCode.toDataURL(result.pairing.uri, {
          width: 400,
          margin: 1,
          color: { dark: "#23211d", light: "#fffefc" },
        }),
      );
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not create a pairing code.");
    } finally {
      setBusy(false);
    }
  }

  async function revoke() {
    if (!revokeTarget) return;
    setBusy(true);
    setError("");
    try {
      await api(`/v1/devices/${revokeTarget.id}`, { method: "DELETE" });
      setRevokeTarget(null);
      devices.reload();
    } catch (cause) {
      setError(cause instanceof ApiError ? cause.message : "Could not revoke the device.");
    } finally {
      setBusy(false);
    }
  }

  const deviceList = devices.data?.devices ?? [];
  const senderList = senders.data?.trusted_senders ?? [];
  const historyList = history.data?.audit_logs ?? [];

  return (
    <div className="stack">
      <Panel
        title="Connected phones"
        description="Each phone has its own key. A phone can be revoked at any time, and a revoked phone is refused straight away."
        actions={
          <button type="button" className="button button-small" onClick={createPairing} disabled={busy}>
            {busy ? "Working..." : deviceList.length === 0 ? "Pair a phone" : "New pairing code"}
          </button>
        }
      >
        {error ? <ErrorLine message={error} /> : null}
        {devices.error ? <ErrorLine message={devices.error} /> : null}
        {!devices.data ? (
          <Loading label="Loading devices" />
        ) : deviceList.length === 0 ? (
          <EmptyState title="No phone paired yet.">
            Create a pairing code and scan it in the Paylix Android app so a phone can read your payment messages.
          </EmptyState>
        ) : (
          <div className="record-list">
            {deviceList.map((device) => (
              <article className="record" key={device.id}>
                <div className="record-top">
                  <div>
                    <p className="record-title">{device.name}</p>
                    <p className="record-meta">
                      <span>{device.platform === "android" ? "Android" : device.platform}</span>
                      {device.app_version ? <span>App {device.app_version}</span> : null}
                      <span>Registered {formatDate(device.created_at)}</span>
                    </p>
                  </div>
                  <div className="record-actions">
                    <Badge tone={device.revoked_at ? "rejected" : device.monitoring_enabled ? "verified" : "review"}>
                      {device.revoked_at ? "Revoked" : device.monitoring_enabled ? "Monitoring" : "Monitoring off"}
                    </Badge>
                    {device.revoked_at ? null : (
                      <button type="button" className="text-button danger" onClick={() => setRevokeTarget(device)}>
                        Revoke
                      </button>
                    )}
                  </div>
                </div>
                <KeyValueList
                  items={[
                    { label: "Last synchronization", value: formatSince(device.last_seen_at) },
                    { label: "Last heartbeat", value: formatSince(device.last_heartbeat_at) },
                    { label: "Trusted senders on this account", value: device.trusted_sender_count },
                    { label: "Configuration version", value: device.config_version },
                  ]}
                />
              </article>
            ))}
          </div>
        )}
      </Panel>

      {pairing ? (
        <Panel title="Pairing code" description="Enter or scan this in the app within five minutes.">
          <div className="pairing">
            {qr ? <Image src={qr} alt="Pairing QR code" unoptimized width={200} height={200} /> : <div />}
            <div>
              <p className="data-meta">Pairing code</p>
              <p className="pairing-code mono">{pairing.code}</p>
              <p className="data-meta">
                {seconds > 0
                  ? `Expires in ${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`
                  : "Expired"}
              </p>
            </div>
          </div>
        </Panel>
      ) : null}

      <Panel
        title="Trusted senders"
        description="Read only here. The phone decides which senders to trust, and the server rechecks every message against this list."
      >
        <Notice>
          <strong>SMS configuration is managed in the Paylix Android app.</strong> This page shows what the phone is
          watching and cannot change it.
        </Notice>
        {!senders.data ? (
          <Loading label="Loading trusted senders" />
        ) : senderList.length === 0 ? (
          <EmptyState title="No sender is trusted yet.">
            Open the app, choose SMS Configuration and add the payment senders from the message inbox.
          </EmptyState>
        ) : (
          <div className="data-list">
            {senderList.map((sender) => (
              <div className="data-row" key={sender.id}>
                <div>
                  <strong className="mono">{sender.sender_id}</strong>
                  <p className="data-meta">
                    {providerName(sender.provider)} · {trustedSourceLabel(sender.source)}
                  </p>
                </div>
                <div className="data-meta">
                  <p>Last message: {formatSince(sender.last_seen_at)}</p>
                  <p>{sender.message_count} message(s) matched</p>
                </div>
                <div className="data-actions">
                  <Badge tone={sender.status === "active" ? "verified" : "neutral"}>
                    {sender.status === "active" ? "Active" : "Paused"}
                  </Badge>
                  {sender.provider_confidence === "unconfirmed" ? (
                    <span className="badge-plain">Provider not confirmed</span>
                  ) : null}
                </div>
              </div>
            ))}
          </div>
        )}
      </Panel>

      <Panel title="Configuration history" description="Every change to the trusted sender list, newest first.">
        {history.error ? <ErrorLine message={history.error} /> : null}
        {!history.data ? (
          <Loading label="Loading history" />
        ) : historyList.length === 0 ? (
          <EmptyState title="No configuration change yet." />
        ) : (
          <div className="data-list">
            {historyList.map((entry) => (
              <div className="data-row" key={entry.id}>
                <div>
                  <strong>{configurationActionLabel(entry.action)}</strong>
                  <p className="data-meta">
                    {typeof entry.detail?.sender_id === "string" ? entry.detail.sender_id : ""}
                    {typeof entry.detail?.provider === "string" ? ` · ${providerName(String(entry.detail.provider))}` : ""}
                  </p>
                </div>
                <div className="data-meta">
                  {entry.actor_type === "device" ? "From the phone" : "From the dashboard"}
                </div>
                <div className="data-meta">{formatDate(entry.created_at)}</div>
              </div>
            ))}
          </div>
        )}
      </Panel>

      <Dialog
        open={revokeTarget !== null}
        title="Revoke this phone?"
        onClose={() => setRevokeTarget(null)}
        actions={
          <>
            <button type="button" className="button-secondary" onClick={() => setRevokeTarget(null)} disabled={busy}>
              Keep it
            </button>
            <button type="button" className="button" onClick={revoke} disabled={busy}>
              {busy ? "Revoking..." : "Revoke the phone"}
            </button>
          </>
        }
      >
        <p>
          {revokeTarget?.name} will stop being accepted immediately and its key cannot be used again. To start
          monitoring again you must pair a phone afresh.
        </p>
      </Dialog>
    </div>
  );
}

function configurationActionLabel(action: string) {
  switch (action) {
    case "trusted_sender.added":
      return "Sender added";
    case "trusted_sender.updated":
      return "Sender updated";
    case "trusted_sender.removed":
      return "Sender removed";
    case "trusted_sender.enabled":
      return "Sender resumed";
    case "trusted_sender.disabled":
      return "Sender paused";
    case "trusted_sender.disabled_unlisted":
      return "Unlisted senders paused";
    default:
      return action;
  }
}
