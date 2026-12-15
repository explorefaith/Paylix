"use client";

import { useEffect, useState } from "react";
import Image from "next/image";
import QRCode from "qrcode";

import { api } from "@/lib/api";
import type { Pairing } from "@/lib/types";
import { Button, ErrorLine, Notice, Panel } from "@/components/ui/Primitives";

/**
 * Pairing and nothing else: a code and a QR to scan.
 *
 * This is deliberately the only thing on the page. The phone is configured from
 * its own inbox, and everything that can be *done* to a phone lives on the
 * Connected phone page, so this page has one job.
 */
export function PairPhonePanel() {
  const [pairing, setPairing] = useState<Pairing | null>(null);
  const [qr, setQr] = useState("");
  const [seconds, setSeconds] = useState(0);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!pairing) return;
    const tick = () => {
      const left = Math.max(0, Math.round((new Date(pairing.expires_at).getTime() - Date.now()) / 1000));
      setSeconds(left);
      if (left === 0) setPairing(null);
    };
    tick();
    const timer = setInterval(tick, 1000);
    return () => clearInterval(timer);
  }, [pairing]);

  async function create() {
    setBusy(true);
    setError("");
    try {
      const result = await api<{ pairing: Pairing }>("/v1/devices/pairing", { method: "POST" });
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

  return (
    <div className="stack">
      <Panel
        title="Pair a phone"
        description="The phone that receives your payment messages. It reads them, signs them, and uploads them — SwipPay never asks for your provider password."
      >
        <ErrorLine message={error} />
        {pairing ? (
          <div className="pairing">
            {qr ? <Image src={qr} alt="Pairing QR code" unoptimized width={230} height={230} /> : <div />}
            <div className="pairing-detail">
              <p className="data-meta">Pairing code — shown once, valid for five minutes</p>
              <p className="pairing-code mono">{pairing.code}</p>
              <p className="data-meta">
                {seconds > 0
                  ? `Expires in ${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`
                  : "Expired — create a new code"}
              </p>
              <div className="actions-row">
                <Button variant="secondary" size="sm" onClick={create} disabled={busy}>
                  {busy ? "Working…" : "Create another code"}
                </Button>
              </div>
            </div>
          </div>
        ) : (
          <div className="actions-row">
            <Button onClick={create} disabled={busy}>
              {busy ? "Creating…" : "Create a pairing code"}
            </Button>
          </div>
        )}
      </Panel>

      <Panel title="How to pair" description="Three steps, in the app on the phone.">
        <ol className="steps-list">
          <li>
            <strong>Install SwipPay</strong> on the phone that gets your payment SMS, and allow SMS and notification
            access.
          </li>
          <li>
            <strong>Scan this code</strong> from the app&rsquo;s pairing screen, or type the eight digits. The code is
            single use and expires after five minutes.
          </li>
          <li>
            <strong>Choose your senders</strong> in the app from the message inbox. Trust is decided there, never here:
            the server only ever checks a message against what the phone told it.
          </li>
        </ol>
        <Notice>
          A pairing code is a credential. Anyone who has it, and the phone, can claim to be yours — create one only when
          you are holding the phone you mean to pair.
        </Notice>
      </Panel>
    </div>
  );
}
