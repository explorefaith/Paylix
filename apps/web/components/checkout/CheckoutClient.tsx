"use client";

import { FormEvent, useCallback, useEffect, useMemo, useRef, useState, useSyncExternalStore } from "react";
import QRCode from "qrcode";

import { useLanguage } from "@/components/LanguageProvider";
import { ProviderLogo } from "@/components/ui/ProviderLogo";
import { ApiError, api } from "@/lib/api";
import { formatBDT, formatDate } from "@/lib/format";
import { LANG_COOKIE, isLocale, languageNames, locales, type Locale } from "@/lib/i18n/core";
import { makeCheckoutT, type CheckoutKey, type CheckoutTranslate } from "@/lib/i18n/checkout";
import type { CheckoutProvider, CheckoutSession } from "@/lib/types";

type SessionResponse = { session: CheckoutSession; providers: CheckoutProvider[]; server_time?: string };
type VerifyResponse = { result: string; session: CheckoutSession; message?: string };

type Phase = "loading" | "form" | "submitting" | "settled" | "unavailable";


type Failure = "open" | "invalid" | "expired" | "rateLimited" | "generic";
type Notice = "notFound" | "invalid" | "checkFailed" | "rateLimited" | "generic";

const NOTICE_KEYS: Record<Notice, CheckoutKey> = {
  notFound: "checkout.notice.notFound",
  invalid: "checkout.notice.invalid",
  checkFailed: "checkout.notice.checkFailed",
  rateLimited: "checkout.error.rateLimited",
  generic: "checkout.notice.checkFailed",
};

const FAILURE_KEYS: Record<Exclude<Failure, "expired">, CheckoutKey> = {
  open: "checkout.error.open",
  invalid: "checkout.error.invalid",
  rateLimited: "checkout.error.rateLimited",
  generic: "checkout.error.generic",
};


const CLOSE_DELAY_MS = 3500;


const EXPIRY_GRACE_MS = 1200;

function formatRemaining(milliseconds: number) {
  const totalSeconds = Math.max(0, Math.ceil(milliseconds / 1000));
  const minutes = Math.floor(totalSeconds / 60);
  const seconds = totalSeconds % 60;
  return `${minutes}:${String(seconds).padStart(2, "0")}`;
}


export function CheckoutClient({ token }: { token: string }) {
  const { locale, setLocale } = useLanguage();
  const t = useMemo(() => makeCheckoutT(locale), [locale]);
  const [phase, setPhase] = useState<Phase>("loading");
  const [session, setSession] = useState<CheckoutSession | null>(null);
  const [providers, setProviders] = useState<CheckoutProvider[]>([]);
  const [provider, setProvider] = useState("");
  const [trxId, setTrxId] = useState("");
  const [result, setResult] = useState("");
  const [notice, setNotice] = useState<Notice | "">("");
  const [failure, setFailure] = useState<Failure>("generic");
  const [remainingMs, setRemainingMs] = useState<number | null>(null);
  const [copied, setCopied] = useState(false);
  const [qrDataUrl, setQrDataUrl] = useState("");
  
  
  
  const embedded = useSyncExternalStore(
    () => () => {},
    () => window.self !== window.top,
    () => false,
  );
  const announced = useRef(false);
  
  
  
  const skewRef = useRef(0);

  
  
  useEffect(() => {
    if (document.cookie.split("; ").some((item) => item.startsWith(`${LANG_COOKIE}=`))) return;
    const preferred = (navigator.languages?.[0] ?? navigator.language ?? "").split("-")[0].toLowerCase();
    if (isLocale(preferred) && preferred !== locale) setLocale(preferred);
    
    
  }, []);

  const measureSkew = useCallback((serverTime?: string) => {
    if (!serverTime) return;
    const parsed = new Date(serverTime).getTime();
    if (!Number.isNaN(parsed)) skewRef.current = parsed - Date.now();
  }, []);

  
  
  const receiptLines = useCallback(
    (current: CheckoutSession) => {
      const merchant = current.merchant || t("checkout.merchantFallback");
      return [
        t("checkout.receipt.heading"),
        `${t("checkout.receipt.paidTo")}: ${merchant}`,
        current.merchant_phone ? `${t("checkout.receipt.contact")}: ${current.merchant_phone}` : "",
        current.merchant_address ? `${t("checkout.receipt.address")}: ${current.merchant_address}` : "",
        current.merchant_website ? `${t("checkout.receipt.website")}: ${current.merchant_website}` : "",
        `${t("checkout.receipt.order")}: ${current.order_id}`,
        `${t("checkout.receipt.amount")}: ${formatBDT(current.amount_paisa)}`,
        `${t("checkout.receipt.paidWith")}: ${current.provider_name || current.provider || ""}`,
        current.trx_id ? `${t("checkout.receipt.trx")}: ${current.trx_id}` : "",
        current.payer ? `${t("checkout.receipt.payer")}: ${current.payer}` : "",
        `${t("checkout.receipt.status")}: ${t("checkout.receipt.statusValue")}`,
        `${t("checkout.receipt.verifiedAt")}: ${formatDate(current.completed_at ?? current.created_at)}`,
        `Reference: ${current.reference}`,
        t("checkout.receipt.note", { merchant }),
      ].filter(Boolean);
    },
    [t],
  );

  
  
  useEffect(() => {
    if (!session || session.state !== "VERIFIED") return;
    let cancelled = false;
    void QRCode.toDataURL(receiptLines(session).join("\n"), {
      errorCorrectionLevel: "M",
      margin: 1,
      width: 320,
    })
      .then((url) => {
        if (!cancelled) setQrDataUrl(url);
      })
      .catch(() => {
        if (!cancelled) setQrDataUrl("");
      });
    return () => {
      cancelled = true;
    };
  }, [session, receiptLines]);

  const deliver = useCallback(
    (event: "ready" | "result", current: CheckoutSession, outcome: string) => {
      const payload = {
        type: "swippay:checkout",
        event,
        token,
        status: statusOf(current.state),
        result: outcome,
        reference: current.reference,
        order_id: current.order_id,
        amount_paisa: current.amount_paisa,
        state: current.state,
      };
      
      
      
      if (typeof window !== "undefined" && window.parent && window.parent !== window) {
        window.parent.postMessage(payload, "*");
      }
      if (typeof window !== "undefined" && window.opener) {
        window.opener.postMessage(payload, "*");
      }
    },
    [token],
  );

  const refreshSession = useCallback(async (): Promise<"settled" | "open" | "failed"> => {
    try {
      const data = await api<SessionResponse>(`/v1/checkout/sessions/${encodeURIComponent(token)}`);
      measureSkew(data.server_time);
      setSession(data.session);
      if (data.providers.length > 0) setProviders(data.providers);
      if (data.session.state === "OPEN") return "open";
      setResult(data.session.result ?? "");
      setPhase("settled");
      return "settled";
    } catch (cause) {
      if (cause instanceof ApiError && cause.status === 410) {
        setFailure("expired");
      } else if (cause instanceof ApiError && cause.status === 404) {
        setFailure("invalid");
      } else if (cause instanceof ApiError && cause.status === 429) {
        setFailure("rateLimited");
      } else {
        setFailure("generic");
      }
      setPhase("unavailable");
      return "failed";
    }
  }, [token, measureSkew]);

  
  
  
  useEffect(() => {
    let cancelled = false;
    const run = async () => {
      try {
        const data = await api<SessionResponse>(`/v1/checkout/sessions/${encodeURIComponent(token)}`);
        if (cancelled) return;
        measureSkew(data.server_time);
        setSession(data.session);
        setProviders(data.providers);
        if (data.session.provider) setProvider(data.session.provider);
        else if (data.providers.length > 0) setProvider(data.providers[0].provider);
        if (data.session.state === "OPEN") {
          setPhase("form");
        } else {
          setResult(data.session.result ?? "");
          setPhase("settled");
        }
      } catch (cause) {
        if (cancelled) return;
        if (cause instanceof ApiError && cause.status === 404) {
          setFailure("invalid");
        } else if (cause instanceof ApiError && cause.status === 410) {
          setFailure("expired");
        } else if (cause instanceof ApiError && cause.status === 429) {
          setFailure("rateLimited");
        } else {
          setFailure("open");
        }
        setPhase("unavailable");
      }
    };
    void run();
    return () => {
      cancelled = true;
    };
  }, [token, measureSkew]);

  
  
  
  useEffect(() => {
    if (phase !== "form" || !session || session.state !== "OPEN") return;
    const expiresAt = new Date(session.expires_at).getTime();
    let asking = false;
    const tick = () => {
      const remaining = expiresAt - (Date.now() + skewRef.current);
      if (remaining > -EXPIRY_GRACE_MS) {
        setRemainingMs(Math.max(0, remaining));
        return;
      }
      setRemainingMs(0);
      if (asking) return;
      asking = true;
      void refreshSession().then((outcome) => {
        
        
        if (outcome === "open") asking = false;
      });
    };
    const first = setTimeout(tick, 0);
    const timer = setInterval(tick, 1000);
    return () => {
      clearTimeout(first);
      clearInterval(timer);
    };
  }, [phase, session, refreshSession]);

  
  
  useEffect(() => {
    if (!session || announced.current) return;
    announced.current = true;
    deliver("ready", session, "");
  }, [session, deliver]);

  
  
  useEffect(() => {
    if (phase !== "settled" || !session) return;
    const closable = embedded || (typeof window !== "undefined" && window.opener !== null);
    if (!closable) return;
    const timer = setTimeout(() => {
      if (embedded) return; 
      window.close();
    }, CLOSE_DELAY_MS);
    return () => clearTimeout(timer);
  }, [phase, session, embedded]);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!session) return;
    setNotice("");
    setPhase("submitting");
    try {
      const data = await api<VerifyResponse>(`/v1/checkout/sessions/${encodeURIComponent(token)}/verify`, {
        method: "POST",
        body: { provider, trx_id: trxId.trim().toUpperCase() },
      });
      setSession(data.session);
      if (data.result === "not_found") {
        
        setNotice("notFound");
        setPhase("form");
        return;
      }
      setResult(data.result);
      setPhase("settled");
      deliver("result", data.session, data.result);
    } catch (cause) {
      if (cause instanceof ApiError && (cause.status === 409 || cause.status === 410)) {
        
        
        const outcome = await refreshSession();
        if (outcome === "open") {
          setFailure("generic");
          setPhase("unavailable");
        }
      } else if (cause instanceof ApiError && cause.status === 429) {
        setNotice("rateLimited");
        setPhase("form");
      } else if (cause instanceof ApiError && cause.status === 400) {
        setNotice("invalid");
        setPhase("form");
      } else {
        setNotice("checkFailed");
        setPhase("form");
      }
    }
  }

  async function shareReceipt() {
    if (!session) return;
    const merchant = session.merchant || t("checkout.merchantFallback");
    const text = receiptLines(session).join("\n");
    const title = t("checkout.receipt.shareTitle", { merchant });
    const copy = async () => {
      try {
        await navigator.clipboard.writeText(text);
        setCopied(true);
        setTimeout(() => setCopied(false), 4000);
      } catch {
        setNotice("checkFailed");
      }
    };
    if (typeof navigator.share === "function") {
      try {
        await navigator.share({ title, text });
        return;
      } catch (cause) {
        
        if (cause instanceof DOMException && cause.name === "AbortError") return;
      }
    }
    await copy();
  }

  const languagePicker = (
    <label className="checkout-lang">
      <span className="sr-only">{t("checkout.language")}</span>
      <select
        value={locale}
        onChange={(event) => setLocale(event.target.value as Locale)}
        aria-label={t("checkout.language")}
      >
        {locales.map((code) => (
          <option key={code} value={code}>
            {languageNames[code]}
          </option>
        ))}
      </select>
    </label>
  );

  if (phase === "loading") {
    return (
      <main className="checkout" dir={locale === "ur" ? "rtl" : "ltr"} lang={locale}>
        <div className="checkout-card">
          <p className="checkout-loading">{t("checkout.loading")}</p>
        </div>
      </main>
    );
  }

  if (phase === "unavailable" || !session) {
    const merchant = session?.merchant || t("checkout.merchantFallback");
    const heading = failure === "expired" ? t("checkout.expired.title") : t("checkout.unavailableTitle");
    const lead =
      failure === "expired"
        ? t("checkout.expired.lead", { merchant })
        : t(FAILURE_KEYS[failure] ?? FAILURE_KEYS.generic);
    return (
      <main className="checkout" dir={locale === "ur" ? "rtl" : "ltr"} lang={locale}>
        <div className="checkout-card">
          <div className="checkout-unavailable-head">
            <h1>{heading}</h1>
            {languagePicker}
          </div>
          <p className="checkout-lead">{lead}</p>
        </div>
      </main>
    );
  }

  const settled = phase === "settled";
  const success = successOf(session.state, result);
  const merchant = session.merchant || t("checkout.merchantFallback");
  const outcome = settled ? outcomeOf(t, session, result) : null;
  const closable = embedded || (typeof window !== "undefined" && window.opener !== null);

  return (
    <main className="checkout" dir={locale === "ur" ? "rtl" : "ltr"} lang={locale}>
      <div className={`checkout-card${settled && success ? " is-success" : ""}`}>
        <header className="checkout-head">
          <div className="checkout-head-row">
            <p className="checkout-brand">SwipPay</p>
            {languagePicker}
          </div>
          <p className="checkout-ref mono">{session.reference}</p>
        </header>

        <div className="checkout-merchant">
          {session.merchant_logo ? (
            
            <img src={session.merchant_logo} alt={`${merchant} logo`} className="checkout-merchant-logo" />
          ) : (
            <span className="checkout-merchant-logo checkout-merchant-initial" aria-hidden="true">
              {(merchant.trim().charAt(0) || "S").toUpperCase()}
            </span>
          )}
          <div>
            <p className="checkout-merchant-label">{t("checkout.shopLabel")}</p>
            <p className="checkout-merchant-name">{merchant}</p>
            {session.merchant_phone ? <p className="checkout-merchant-phone">{session.merchant_phone}</p> : null}
          </div>
        </div>

        <div className="checkout-amount">
          <p className="checkout-due">{t("checkout.amount.due")}</p>
          <p className="checkout-figure">{formatBDT(session.amount_paisa)}</p>
          <p className="checkout-to">
            <strong>{t("checkout.amount.to", { merchant })}</strong>
            {session.merchant_phone ? <span className="checkout-phone"> · {session.merchant_phone}</span> : null}
          </p>
          <p className="checkout-order data-meta">
            {t("checkout.amount.order", { order: session.order_id })}
          </p>
          {phase === "form" && remainingMs !== null ? (
            <p className="checkout-countdown" role="timer" aria-label={t("checkout.countdown", { time: formatRemaining(remainingMs) })}>
              {t("checkout.countdown", { time: formatRemaining(remainingMs) })}
            </p>
          ) : null}
        </div>

        {settled && outcome ? (
          <div className="checkout-result">
            <p className={`checkout-verdict verdict-${success ? "verified" : verdictTone(session.state)}`}>
              {outcome.heading}
            </p>
            <p className="checkout-lead">{outcome.detail}</p>

            {session.state === "VERIFIED" ? (
              <section className="invoice" aria-label={t("checkout.receipt.heading")}>
                <div className="invoice-head">
                  <h2>{t("checkout.receipt.heading")}</h2>
                  <p className="mono">{session.reference}</p>
                </div>
                <div className="invoice-shop">
                  {session.merchant_logo ? (
                    
                    <img src={session.merchant_logo} alt={`${merchant} logo`} className="invoice-shop-logo" />
                  ) : (
                    <span className="invoice-shop-logo invoice-shop-initial" aria-hidden="true">
                      {(merchant.trim().charAt(0) || "S").toUpperCase()}
                    </span>
                  )}
                  <div className="invoice-shop-details">
                    <p className="invoice-shop-title">{t("checkout.receipt.shopDetails")}</p>
                    <strong className="invoice-shop-name">{merchant}</strong>
                    {session.merchant_address ? (
                      <span className="invoice-shop-line">{session.merchant_address}</span>
                    ) : null}
                    {session.merchant_website ? (
                      <span className="invoice-shop-line">{session.merchant_website}</span>
                    ) : null}
                  </div>
                </div>
                <dl className="invoice-rows">
                  <div>
                    <dt>{t("checkout.receipt.paidTo")}</dt>
                    <dd>{merchant}</dd>
                  </div>
                  {session.merchant_phone ? (
                    <div>
                      <dt>{t("checkout.receipt.contact")}</dt>
                      <dd>{session.merchant_phone}</dd>
                    </div>
                  ) : null}
                  {session.merchant_address ? (
                    <div>
                      <dt>{t("checkout.receipt.address")}</dt>
                      <dd>{session.merchant_address}</dd>
                    </div>
                  ) : null}
                  {session.merchant_website ? (
                    <div>
                      <dt>{t("checkout.receipt.website")}</dt>
                      <dd>{session.merchant_website}</dd>
                    </div>
                  ) : null}
                  <div>
                    <dt>{t("checkout.receipt.order")}</dt>
                    <dd className="mono">{session.order_id}</dd>
                  </div>
                  <div>
                    <dt>{t("checkout.receipt.amount")}</dt>
                    <dd>{formatBDT(session.amount_paisa)}</dd>
                  </div>
                  <div>
                    <dt>{t("checkout.receipt.paidWith")}</dt>
                    <dd>{session.provider_name || session.provider}</dd>
                  </div>
                  <div>
                    <dt>{t("checkout.receipt.trx")}</dt>
                    <dd className="mono">{session.trx_id}</dd>
                  </div>
                  {session.payer ? (
                    <div>
                      <dt>{t("checkout.receipt.payer")}</dt>
                      <dd className="mono">{session.payer}</dd>
                    </div>
                  ) : null}
                  <div>
                    <dt>{t("checkout.receipt.status")}</dt>
                    <dd>{t("checkout.receipt.statusValue")}</dd>
                  </div>
                  <div>
                    <dt>{t("checkout.receipt.verifiedAt")}</dt>
                    <dd>{formatDate(session.completed_at ?? session.created_at)}</dd>
                  </div>
                </dl>
                {qrDataUrl ? (
                  <div className="invoice-qr">
                    {}
                    <img src={qrDataUrl} alt={t("checkout.receipt.qrAlt")} width={144} height={144} />
                    <p>{t("checkout.receipt.qrHint")}</p>
                  </div>
                ) : null}
                <p className="invoice-note">{t("checkout.receipt.note", { merchant })}</p>
              </section>
            ) : null}
          </div>
        ) : (
          <form className="checkout-form" onSubmit={submit}>
            <fieldset className="provider-choice">
              <legend>{t("checkout.provider.legend")}</legend>
              <div className="provider-choice-row">
                {providers.map((option) => (
                  <label
                    key={option.provider}
                    className={provider === option.provider ? "provider-option is-selected" : "provider-option"}
                  >
                    <input
                      type="radio"
                      name="provider"
                      value={option.provider}
                      checked={provider === option.provider}
                      onChange={() => setProvider(option.provider)}
                    />
                    <ProviderLogo provider={option.provider} size={22} />
                    <span>{option.display_name}</span>
                  </label>
                ))}
              </div>
            </fieldset>

            <label className="field-group">
              <span>{t("checkout.trx.label")}</span>
              <input
                value={trxId}
                onChange={(event) => setTrxId(event.target.value)}
                placeholder="9F2K4LQX7B"
                autoComplete="off"
                autoCapitalize="characters"
                spellCheck={false}
                inputMode="text"
                pattern="[A-Za-z0-9]{6,24}"
                title={t("checkout.trx.title")}
                minLength={6}
                maxLength={24}
                required
              />
              <small>{t("checkout.trx.hint")}</small>
            </label>

            {notice ? <p className="checkout-notice">{t(NOTICE_KEYS[notice])}</p> : null}

            <button className="button checkout-submit" type="submit" disabled={phase === "submitting"}>
              {phase === "submitting" ? t("checkout.submitting") : t("checkout.submit")}
            </button>

            <p className="checkout-fineprint">{t("checkout.fineprint")}</p>
          </form>
        )}

        {settled ? (
          <>
            <div className="checkout-actions">
              {session.state === "VERIFIED" ? (
                <>
                  <button className="button-secondary" type="button" onClick={() => window.print()}>
                    {t("checkout.receipt.print")}
                  </button>
                  <button className="button-secondary" type="button" onClick={() => void shareReceipt()}>
                    {t("checkout.receipt.share")}
                  </button>
                </>
              ) : null}
              {closable ? (
                <button
                  className="button"
                  type="button"
                  onClick={() => {
                    if (typeof window !== "undefined" && window.opener) window.close();
                  }}
                >
                  {t("checkout.receipt.done")}
                </button>
              ) : null}
            </div>
            {copied ? (
              <p className="checkout-notice" role="status">
                {t("checkout.receipt.copied")}
              </p>
            ) : null}
          </>
        ) : null}
      </div>

      <p className="checkout-footnote">{t("checkout.footnote")}</p>
    </main>
  );
}


function statusOf(state: CheckoutSession["state"]) {
  switch (state) {
    case "VERIFIED":
      return "verified";
    case "FAILED":
      return "failed";
    case "REVIEW":
      return "review";
    default:
      return "open";
  }
}

function successOf(state: CheckoutSession["state"], result: string) {
  return state === "VERIFIED" && (result === "" || result === "verified");
}

function verdictTone(state: CheckoutSession["state"]) {
  switch (state) {
    case "REVIEW":
      return "review";
    case "FAILED":
      return "failed";
    default:
      return "pending";
  }
}

function outcomeOf(t: CheckoutTranslate, session: CheckoutSession, result: string) {
  if (session.state === "VERIFIED") {
    return {
      heading: t("checkout.outcome.verified.heading"),
      detail: t("checkout.outcome.verified.detail", { order: session.order_id }),
    };
  }
  if (session.state === "REVIEW") {
    return {
      heading: t("checkout.outcome.review.heading"),
      detail: t("checkout.outcome.review.detail"),
    };
  }
  if (result === "amount_mismatch") {
    return {
      heading: t("checkout.outcome.mismatch.heading"),
      detail: t("checkout.outcome.mismatch.detail", { amount: formatBDT(session.amount_paisa) }),
    };
  }
  if (result === "already_used") {
    return {
      heading: t("checkout.outcome.used.heading"),
      detail: t("checkout.outcome.used.detail"),
    };
  }
  if (result === "rejected") {
    return {
      heading: t("checkout.outcome.rejected.heading"),
      detail: t("checkout.outcome.rejected.detail"),
    };
  }
  if (result === "fraud_suspected") {
    return {
      heading: t("checkout.outcome.fraud.heading"),
      detail: t("checkout.outcome.fraud.detail"),
    };
  }
  return {
    heading: t("checkout.outcome.closed.heading"),
    detail: t("checkout.outcome.closed.detail"),
  };
}
