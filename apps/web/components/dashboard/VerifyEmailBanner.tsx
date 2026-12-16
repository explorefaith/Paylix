"use client";

import { useState } from "react";

import { api, ApiError } from "@/lib/api";
import { useDashboardT } from "@/lib/i18n/dashboard";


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
