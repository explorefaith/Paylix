"use client";

import { useEffect, useState } from "react";
import Image from "next/image";
import QRCode from "qrcode";

import { api } from "@/lib/api";
import type { Pairing } from "@/lib/types";
import { Button, ErrorLine, FilterBar, FilterChip, Notice, Panel } from "@/components/ui/Primitives";

type Step = "start" | "connect" | "verify" | "complete";

const STEPS: { id: Step; label: string }[] = [
  { id: "start", label: "Start Pairing" },
  { id: "connect", label: "Connect Your Phone" },
  { id: "verify", label: "Verify Device" },
  { id: "complete", label: "Complete Setup" },
];

export function PairPhonePanel() {
  const [pairing, setPairing] = useState<Pairing | null>(null);
  const [qr, setQr] = useState("");
  const [seconds, setSeconds] = useState(0);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [copied, setCopied] = useState(false);

  const step: Step = pairing ? (seconds > 0 ? "connect" : "start") : "start";

  useEffect(() => {
    if (!pairing) return;
    const tick = () => {
      const left = Math.max(0, Math.round((new Date(pairing.expires_at).getTime() - Date.now()) / 1000));
      setSeconds(left);
      if (left === 0) {
        setPairing(null);
        setQr("");
      }
    };
    tick();
    const timer = setInterval(tick, 1000);
    return () => clearInterval(timer);
  }, [pairing]);

  async function create() {
    setBusy(true);
    setError("");
    try {
      const result = await api<{ pairing: Pairing }>(`/v1/devices/pairing`, { method: "POST" });
      setPairing(result.pairing);
      setQr(
        await QRCode.toDataURL(result.pairing.uri, {
          width: 460,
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

  async function copyCode() {
    if (!pairing) return;
    try {
      await navigator.clipboard.writeText(pairing.code);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1500);
    } catch {
      setError("Could not copy the code.");
    }
  }

  function cancel() {
    setPairing(null);
    setQr("");
    setSeconds(0);
    setError("");
  }

  const minutes = Math.floor(seconds / 60);
  const secs = String(seconds % 60).padStart(2, "0");

  return (
    <div className="stack">
      <div className="page-heading">
        <div>
          <h1>Pair a Device</h1>
          <p>Connect your Android phone securely to SwipPay to start forwarding payment notifications.</p>
        </div>
        <a className="button button-secondary button-sm" href="#connected-phone">
          Back to Connected Devices
        </a>
      </div>

      <FilterBar>
        {STEPS.map((item, index) => (
          <FilterChip key={item.id} active={item.id === step} onClick={() => {}}>
            {index + 1}. {item.label}
          </FilterChip>
        ))}
      </FilterBar>

      <ErrorLine message={error} />

      <div style={{ display: "grid", gridTemplateColumns: "minmax(0, 2fr) minmax(0, 1fr)", gap: 16 }}>
        <div>
          <Panel title="Connect Your Phone" description="Generate a short-lived pairing code and scan it from the SwipPay Android app.">
            {!pairing ? (
              <div className="stack">
                <p>Start a new pairing session. The code expires after five minutes and can be used once.</p>
                <div className="actions-row">
                  <Button onClick={create} disabled={busy}>
                    {busy ? "Creating…" : "Start New Pairing"}
                  </Button>
                </div>
              </div>
            ) : (
              <div className="pairing">
                {qr ? <Image src={qr} alt="Pairing QR code" unoptimized width={230} height={230} /> : <div />}
                <div className="pairing-detail">
                  <p className="data-meta">Pairing code — shown once, valid for five minutes</p>
                  <p className="pairing-code mono">{pairing.code}</p>
                  <p className="data-meta">
                    {seconds > 0 ? `Expires in ${minutes}:${secs}` : "Expired — create a new code"}
                  </p>
                  <div className="actions-row">
                    <Button variant="secondary" size="sm" onClick={copyCode}>
                      {copied ? "Copied" : "Copy Pairing Code"}
                    </Button>
                    <Button variant="secondary" size="sm" onClick={create} disabled={busy}>
                      {busy ? "Working…" : "Refresh QR Code"}
                    </Button>
                    <Button variant="danger" size="sm" onClick={cancel}>
                      Cancel Pairing
                    </Button>
                  </div>
                </div>
              </div>
            )}
          </Panel>

          <Panel title="How pairing works">
            <ol className="steps-list">
              <li>Open the SwipPay Android app and choose Pair a Device.</li>
              <li>Scan the QR code or enter the eight-digit code manually.</li>
              <li>Review the detected phone on this page, then approve it.</li>
              <li>Complete SMS monitoring setup and test synchronization.</li>
            </ol>
            <p className="data-meta">
              Open the SwipPay Android app and select Pair a Device. Scan this QR code to connect your phone.
            </p>
          </Panel>
        </div>

        <div>
          <Panel title="Android setup requirements">
            <ul className="steps-list">
              <li>Android phone with the SwipPay app installed.</li>
              <li>SMS and notification access for payment messages.</li>
              <li>Camera permission for QR scanning, or manual code entry.</li>
            </ul>
          </Panel>

          <Panel title="Security information">
            <p className="data-meta">
              Pairing codes are short-lived and single use. Never share a code with anyone. Credentials are issued only
              after approval on this page.
            </p>
          </Panel>

          <Panel title="Troubleshooting">
            <ul className="steps-list">
              <li>If the QR code expires, generate a new pairing session.</li>
              <li>If camera permission is unavailable, use Enter Pairing Code Manually.</li>
              <li>If pairing fails, check the server connection and try again.</li>
            </ul>
          </Panel>
        </div>
      </div>

      <Notice>
        A pairing code is a credential. Anyone who has it, and the phone, can claim to be yours — create one only when
        you are holding the phone you mean to pair.
      </Notice>
    </div>
  );
}
