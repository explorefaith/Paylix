"use client";

import Image from "next/image";
import { useCallback, useEffect, useState } from "react";
import QRCode from "qrcode";
import { api, ApiError } from "@/lib/api";
import { formatDate } from "@/lib/format";
import type { Device, Pairing } from "@/lib/types";

export function DevicesPanel() {
  const [devices, setDevices] = useState<Device[]>([]);
  const [pairing, setPairing] = useState<Pairing | null>(null);
  const [qr, setQr] = useState("");
  const [seconds, setSeconds] = useState(0);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    try {
      const data = await api<{ devices: Device[] }>("/v1/devices");
      setDevices(data.devices);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not load devices.");
    }
  }, []);

  useEffect(() => {
    let active = true;
    api<{ devices: Device[] }>("/v1/devices")
      .then((data) => {
        if (active) setDevices(data.devices);
      })
      .catch((cause) => {
        if (active) setError(cause instanceof Error ? cause.message : "Could not load devices.");
      });
    return () => {
      active = false;
    };
  }, []);

  useEffect(() => {
    if (!pairing) return;
    const timer = window.setInterval(() => {
      setSeconds(Math.max(0, Math.floor((new Date(pairing.expires_at).getTime() - Date.now()) / 1000)));
    }, 1000);
    return () => window.clearInterval(timer);
  }, [pairing]);

  async function createPairing() {
    setBusy(true);
    setError("");
    try {
      const data = await api<{ pairing: Pairing }>("/v1/devices/pairing", { method: "POST" });
      setPairing(data.pairing);
      setQr(await QRCode.toDataURL(data.pairing.uri, { width: 400, margin: 1, color: { dark: "#15213b", light: "#ffffff" } }));
      setSeconds(300);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not create a pairing code.");
    } finally {
      setBusy(false);
    }
  }

  async function revoke(id: string) {
    if (!window.confirm("Revoke this device? It will stop sending payment messages.")) return;
    try {
      await api(`/v1/devices/${id}`, { method: "DELETE" });
      await load();
    } catch (cause) {
      setError(cause instanceof ApiError ? cause.message : "Could not revoke the device.");
    }
  }

  return (
    <>
      <div className="dashboard-toolbar">
        <p className="data-meta">
          Pairing uses a one-time code and expires after five minutes. The phone secret is returned
          only to the device.
        </p>
        <button className="button button-quiet" type="button" onClick={createPairing} disabled={busy}>
          {busy ? "Creating..." : pairing ? "New pairing code" : "Pair a phone"}
        </button>
      </div>
      {error ? (
        <p className="form-error" role="alert">
          {error}
        </p>
      ) : null}
      {pairing ? (
        <div className="pairing">
          {qr ? (
            <Image
              src={qr}
              alt={`QR code to pair a Paylix device, code ${pairing.code}`}
              width={200}
              height={200}
              unoptimized
            />
          ) : null}
          <div>
            <p className="data-meta">Scan the code in the Paylix Android app, or type this code:</p>
            <p className="pairing-code">{pairing.code}</p>
            <p className="data-meta">
              {seconds > 0
                ? `Valid for ${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`
                : "This code has expired. Create a new one."}
            </p>
            <p className="form-hint" style={{ marginTop: 16 }}>
              After pairing, the app signs every request with its own secret. Run the app and turn on
              the SMS permission described in the app.
            </p>
          </div>
        </div>
      ) : null}
      <div className="data-list">
        {devices.length === 0 ? (
          <div className="empty-state">
            <strong>No phone paired yet.</strong>
            Pair the Android phone that receives payment SMS. Until then, Paylix cannot verify a
            payment.
          </div>
        ) : (
          devices.map((device) => (
            <div className="data-row" key={device.id}>
              <div>
                <strong>{device.name}</strong>
                <p className="data-meta">Paired {formatDate(device.created_at)}</p>
              </div>
              <p className="data-meta">
                {device.revoked_at ? "Revoked" : "Last seen"}: {formatDate(device.revoked_at ?? device.last_seen_at)}
              </p>
              <div className="data-actions">
                {!device.revoked_at ? (
                  <button className="text-button danger" type="button" onClick={() => revoke(device.id)}>
                    Revoke
                  </button>
                ) : (
                  <span className="status-tag">Revoked</span>
                )}
              </div>
            </div>
          ))
        )}
      </div>
    </>
  );
}
