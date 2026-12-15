"use client";

import { useState } from "react";

import { api, ApiError } from "@/lib/api";
import { useDashboardT } from "@/lib/i18n/dashboard";

/**
 * The soft email-verification reminder.
 *
 * Verification is not a gate: the account works, the dashboard works, payments
 * verify. What an unverified inbox costs is the way back in — with no confirmed
 * address there is nowhere to send a reset link — so this is a nudge that can be
 * dismissed and re-sent, not a wall. It disappears the moment the server says the
 * address is proven.
 */
export function VerifyEmailBanner({ onVerified }: { onVerified: () => void }) {
  const t = useDashboardT();
  const [hidden, setHidden] = useState(false);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");

  async function resend() {
    setBusy(true);
    setMessage("");
    try {
      const result = await api<{ email_verified: boolean }>("/v1/auth/resend-verification", { method: "POST" });
      if (result.email_verified) {
        onVerified();
        return;
      }
      setMessage(t("verify.sent"));
    } catch (cause) {
      setMessage(cause instanceof ApiError ? cause.message : t("verify.failed"));
    } finally {
      setBusy(false);
    }
  }

  if (hidden) return null;

  return (
    <div className="verify-banner" role="status">
      <p>{t("verify.banner")}</p>
      <div className="verify-banner-actions">
        <button className="button-small button-secondary" type="button" onClick={resend} disabled={busy}>
          {busy ? t("verify.sending") : t("verify.resend")}
        </button>
        <button className="text-button" type="button" onClick={() => setHidden(true)}>
          {t("verify.dismiss")}
        </button>
      </div>
      {message ? <p className="data-meta">{message}</p> : null}
    </div>
  );
}
