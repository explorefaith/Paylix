"use client";

import { FormEvent, useCallback, useEffect, useRef, useState, useSyncExternalStore } from "react";

import { ProviderLogo } from "@/components/ui/ProviderLogo";
import { ApiError, api } from "@/lib/api";
import { formatBDT, formatDate } from "@/lib/format";
import type { CheckoutProvider, CheckoutSession } from "@/lib/types";

type SessionResponse = { session: CheckoutSession; providers: CheckoutProvider[] };
type VerifyResponse = { result: string; session: CheckoutSession; message?: string };

type Phase = "loading" | "form" | "submitting" | "settled" | "unavailable";

/** How long the buyer gets to read the confirmation before an embedded window
    closes itself. Long enough to see the tick, short enough not to be a trap. */
const CLOSE_DELAY_MS = 3500;

/**
 * The hosted checkout. It is one page for every buyer, opened either in a popup
 * or in an iframe inside the merchant's own shop.
 *
 * Two rules shape the whole component:
 *
 *   1. The buyer chooses nothing but the provider and the TrxID. The amount and
 *      the order come from the session on the server, so a page that has been
 *      edited, or a buyer who types a number into the console, still cannot ask
 *      to settle a Tk 10,000 order with a Tk 1 payment.
 *   2. Two CORS-friendly ways back to the merchant: postMessage to the window
 *      that opened this one, and a plain window.close() for the popup case. The
 *      message carries the session token, so the merchant's page can reject
 *      anything that is not the checkout it opened.
 */
export function CheckoutClient({ token }: { token: string }) {
  const [phase, setPhase] = useState<Phase>("loading");
  const [session, setSession] = useState<CheckoutSession | null>(null);
  const [providers, setProviders] = useState<CheckoutProvider[]>([]);
  const [provider, setProvider] = useState("");
  const [trxId, setTrxId] = useState("");
  const [result, setResult] = useState("");
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");
  // Whether this page is running inside the merchant's frame. It is browser state
  // rather than React state — fixed for the life of the document — so it is read
  // through an external store instead of being copied into an effect.
  const embedded = useSyncExternalStore(
    () => () => {},
    () => window.self !== window.top,
    () => false,
  );
  const announced = useRef(false);

  const deliver = useCallback(
    (event: "ready" | "result", current: CheckoutSession, outcome: string) => {
      const payload = {
        type: "paylix:checkout",
        event,
        token,
        status: statusOf(current.state),
        result: outcome,
        reference: current.reference,
        order_id: current.order_id,
        amount_paisa: current.amount_paisa,
        state: current.state,
      };
      // The parent's origin is a merchant shop we do not know, so the token in the
      // payload is what lets our own snippet tell a real checkout message from
      // anything else on the page.
      if (typeof window !== "undefined" && window.parent && window.parent !== window) {
        window.parent.postMessage(payload, "*");
      }
      if (typeof window !== "undefined" && window.opener) {
        window.opener.postMessage(payload, "*");
      }
    },
    [token],
  );

  // The session is read once, when the page opens. What the buyer may do with it
  // is decided entirely by the state it comes back in, so there is nothing to
  // poll: an open session waits for the buyer, and a decided one is a receipt.
  useEffect(() => {
    let cancelled = false;
    const run = async () => {
      try {
        const data = await api<SessionResponse>(`/v1/checkout/sessions/${encodeURIComponent(token)}`);
        if (cancelled) return;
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
        setError(
          cause instanceof ApiError ? cause.message : "This checkout link could not be opened. Check your connection.",
        );
        setPhase("unavailable");
      }
    };
    void run();
    return () => {
      cancelled = true;
    };
  }, [token]);

  // Announce readiness once, so a merchant page can reveal the window it opened
  // without guessing when the checkout has painted.
  useEffect(() => {
    if (!session || announced.current) return;
    announced.current = true;
    deliver("ready", session, "");
  }, [session, deliver]);

  // After a decision the window closes itself: the merchant's page has already
  // been told the outcome, so leaving a spent checkout open is just a dead end.
  useEffect(() => {
    if (phase !== "settled" || !session) return;
    const closable = embedded || (typeof window !== "undefined" && window.opener !== null);
    if (!closable) return;
    const timer = setTimeout(() => {
      if (embedded) return; // The parent removes the frame when it closes.
      window.close();
    }, CLOSE_DELAY_MS);
    return () => clearTimeout(timer);
  }, [phase, session, embedded]);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!session) return;
    setNotice("");
    setError("");
    setPhase("submitting");
    try {
      const data = await api<VerifyResponse>(`/v1/checkout/sessions/${encodeURIComponent(token)}/verify`, {
        method: "POST",
        body: { provider, trx_id: trxId.trim().toUpperCase() },
      });
      setSession(data.session);
      if (data.result === "not_found") {
        // Not a failure: the SMS may simply not have reached Paylix yet.
        setNotice(data.message ?? "We have not received that payment yet. Try again in a few seconds.");
        setPhase("form");
        return;
      }
      setResult(data.result);
      setPhase("settled");
      deliver("result", data.session, data.result);
    } catch (cause) {
      if (cause instanceof ApiError && (cause.status === 409 || cause.status === 410)) {
        setError(cause.message);
        setPhase("unavailable");
      } else if (cause instanceof ApiError && cause.status === 400) {
        setNotice(cause.message);
        setPhase("form");
      } else {
        setError(
          cause instanceof ApiError ? cause.message : "We could not check that payment. Try again in a moment.",
        );
        setPhase("form");
      }
    }
  }

  if (phase === "loading") {
    return (
      <main className="checkout">
        <div className="checkout-card">
          <p className="checkout-loading">Opening the checkout…</p>
        </div>
      </main>
    );
  }

  if (phase === "unavailable" || !session) {
    return (
      <main className="checkout">
        <div className="checkout-card">
          <h1>Checkout unavailable</h1>
          <p className="checkout-lead">{error}</p>
        </div>
      </main>
    );
  }

  const settled = phase === "settled";
  const success = successOf(session.state, result);

  return (
    <main className="checkout">
      <div className={`checkout-card${settled && success ? " is-success" : ""}`}>
        <header className="checkout-head">
          <p className="checkout-brand">Paylix</p>
          <p className="checkout-ref mono">{session.reference}</p>
        </header>

        <div className="checkout-amount">
          <p className="checkout-due">Amount to pay</p>
          <p className="checkout-figure">{formatBDT(session.amount_paisa)}</p>
          <p className="checkout-to">
            to <strong>{session.merchant || "the merchant"}</strong>
            {session.merchant_phone ? <span className="checkout-phone"> · {session.merchant_phone}</span> : null}
          </p>
          <p className="checkout-order data-meta">
            Order <span className="mono">{session.order_id}</span>
          </p>
        </div>

        {settled ? (
          <div className="checkout-result">
            <p className={`checkout-verdict verdict-${success ? "verified" : verdictTone(session.state)}`}>
              {outcomeHeading(session, result)}
            </p>
            <p className="checkout-lead">{outcomeDetail(session, result)}</p>

            {session.state === "VERIFIED" ? (
              <section className="invoice" aria-label="Payment receipt">
                <div className="invoice-head">
                  <h2>Payment receipt</h2>
                  <p className="mono">{session.reference}</p>
                </div>
                <dl className="invoice-rows">
                  <div>
                    <dt>Paid to</dt>
                    <dd>{session.merchant || "The merchant"}</dd>
                  </div>
                  {session.merchant_phone ? (
                    <div>
                      <dt>Contact</dt>
                      <dd>{session.merchant_phone}</dd>
                    </div>
                  ) : null}
                  <div>
                    <dt>Order</dt>
                    <dd className="mono">{session.order_id}</dd>
                  </div>
                  <div>
                    <dt>Amount</dt>
                    <dd>{formatBDT(session.amount_paisa)}</dd>
                  </div>
                  <div>
                    <dt>Paid with</dt>
                    <dd>{session.provider_name || session.provider}</dd>
                  </div>
                  <div>
                    <dt>Transaction ID</dt>
                    <dd className="mono">{session.trx_id}</dd>
                  </div>
                  {session.payer ? (
                    <div>
                      <dt>Payer</dt>
                      <dd className="mono">{session.payer}</dd>
                    </div>
                  ) : null}
                  <div>
                    <dt>Status</dt>
                    <dd>Verified against the provider&apos;s message</dd>
                  </div>
                  <div>
                    <dt>Verified at</dt>
                    <dd>{formatDate(session.completed_at ?? session.created_at)}</dd>
                  </div>
                </dl>
                <p className="invoice-note">
                  Paylix checked this payment against the payment message received by {session.merchant || "the merchant"}
                  . Keep this receipt for your records.
                </p>
              </section>
            ) : null}
          </div>
        ) : (
          <form className="checkout-form" onSubmit={submit}>
            <fieldset className="provider-choice">
              <legend>Which one did you pay with?</legend>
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
              <span>Transaction ID (TrxID)</span>
              <input
                value={trxId}
                onChange={(event) => setTrxId(event.target.value)}
                placeholder="9F2K4LQX7B"
                autoComplete="off"
                autoCapitalize="characters"
                spellCheck={false}
                inputMode="text"
                pattern="[A-Za-z0-9]{6,24}"
                title="6 to 24 letters or digits"
                minLength={6}
                maxLength={24}
                required
              />
              <small>
                It is in the SMS you received after paying. Every message contains its own TrxID.
              </small>
            </label>

            {notice ? <p className="checkout-notice">{notice}</p> : null}
            {error ? <p className="checkout-notice is-error">{error}</p> : null}

            <button className="button checkout-submit" type="submit" disabled={phase === "submitting"}>
              {phase === "submitting" ? "Checking…" : "Verify this payment"}
            </button>

            <p className="checkout-fineprint">
              Paylix matches the TrxID and the amount against the payment message the merchant received. Nothing is
              charged here.
            </p>
          </form>
        )}

        {settled ? (
          <div className="checkout-actions">
            {session.state === "VERIFIED" ? (
              <button className="button-secondary" type="button" onClick={() => window.print()}>
                Print / Save as PDF
              </button>
            ) : null}
            {embedded || (typeof window !== "undefined" && window.opener) ? (
              <button
                className="button"
                type="button"
                onClick={() => {
                  if (typeof window !== "undefined" && window.opener) window.close();
                }}
              >
                Done
              </button>
            ) : null}
          </div>
        ) : null}
      </div>

      <p className="checkout-footnote">
        Payments are verified by Paylix for the merchant. Keep your payment SMS until the merchant confirms.
      </p>
    </main>
  );
}

/** A short status word for the merchant's page to switch on. */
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

function outcomeHeading(session: CheckoutSession, result: string) {
  if (session.state === "VERIFIED") return "Payment verified";
  if (session.state === "REVIEW") return "Payment received — waiting for the merchant";
  if (result === "amount_mismatch") return "The amount does not match";
  if (result === "already_used") return "This TrxID was used for another order";
  if (result === "rejected") return "The payment message was rejected";
  if (result === "fraud_suspected") return "Held for a security check";
  return "This checkout is closed";
}

function outcomeDetail(session: CheckoutSession, result: string) {
  if (session.state === "VERIFIED") {
    return `We found the payment, the TrxID and the amount all agree, so order ${session.order_id} is settled.`;
  }
  if (session.state === "REVIEW") {
    return "The merchant can see this payment on their dashboard and will confirm it after a quick check.";
  }
  if (result === "amount_mismatch") {
    return `The payment we found is not for ${formatBDT(session.amount_paisa)}. Ask the merchant to check the order amount.`;
  }
  if (result === "already_used") {
    return "That TrxID has already settled a different order. Ask the merchant for a new checkout link.";
  }
  if (result === "rejected") {
    return "The payment message was not accepted, so this checkout cannot be settled. Ask the merchant for a new link.";
  }
  if (result === "fraud_suspected") {
    return "Something about this payment did not look right, so it needs a merchant review before it can be approved.";
  }
  return "Ask the merchant for a new checkout link.";
}
