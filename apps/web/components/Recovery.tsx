"use client";

import Link from "next/link";
import { FormEvent, useEffect, useRef, useState } from "react";

import { ApiError, api } from "@/lib/api";
import { useT } from "@/components/LanguageProvider";

function ArrowRightIcon() {
  return (
    <svg className="arrow-icon" viewBox="0 0 24 24" aria-hidden="true" focusable="false">
      <path
        d="M3.5 12h16m-6.5-6.5L19.5 12l-6.5 6.5"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.8"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
  );
}

const CODE_PATTERN = "[0-9]{6}";

/**
 * Asking for a reset link.
 *
 * The form cannot tell the visitor whether an account exists, because the
 * server does not: it answers the same thing either way. The success state is
 * therefore worded as a condition ("if an account exists…") rather than as a
 * confirmation, which is what keeps the page from being an account finder.
 */
export function ForgotPasswordForm() {
  const t = useT();
  const [email, setEmail] = useState("");
  const [sent, setSent] = useState(false);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    setError("");
    try {
      await api("/v1/auth/forgot-password", { method: "POST", body: { email } });
      setSent(true);
    } catch (cause) {
      setError(cause instanceof ApiError ? cause.message : t("auth.networkError"));
    } finally {
      setBusy(false);
    }
  }

  if (sent) {
    return (
      <div className="auth-form auth-login">
        <p className="form-hint">{t("auth.forgotSent")}</p>
        <Link className="button button-auth" href="/login">
          {t("auth.backToSignin")}
        </Link>
      </div>
    );
  }

  return (
    <form className="auth-form auth-login" onSubmit={submit}>
      <div className="field-group field-line">
        <label htmlFor="email">{t("auth.email")}</label>
        <input
          className="input"
          id="email"
          name="email"
          type="email"
          autoComplete="email"
          required
          value={email}
          onChange={(event) => setEmail(event.target.value)}
        />
      </div>
      {error ? (
        <p className="form-error" role="alert">
          {error}
        </p>
      ) : null}
      <button className="button button-auth" type="submit" disabled={busy}>
        {busy ? t("auth.working") : t("auth.forgotSubmit")}
        {!busy ? <ArrowRightIcon /> : null}
      </button>
      <p className="auth-switch">
        <Link href="/login">{t("auth.backToSignin")}</Link>
      </p>
    </form>
  );
}

type ResetMode = "link" | "code";

/**
 * Choosing the new password. The token comes from the email link; the same mail
 * also carries a six-digit code, and either one is enough — they spend the same
 * server-side row, so using one kills the other. The code is for the person
 * reading mail on the phone they are trying to get back into, where the link is
 * awkward.
 */
export function ResetPasswordForm({ token }: { token: string }) {
  const t = useT();
  const [mode, setMode] = useState<ResetMode>(token ? "link" : "code");
  const [email, setEmail] = useState("");
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [done, setDone] = useState(false);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const usingLink = mode === "link" && token !== "";

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    setError("");
    try {
      const body = usingLink ? { token, password } : { email, code: code.trim(), password };
      await api("/v1/auth/reset-password", { method: "POST", body });
      setDone(true);
    } catch (cause) {
      setError(cause instanceof ApiError ? cause.message : t("auth.networkError"));
    } finally {
      setBusy(false);
    }
  }

  if (done) {
    return (
      <div className="auth-form auth-login">
        <p className="form-hint">{t("auth.resetDone")}</p>
        <Link className="button button-auth" href="/login">
          {t("auth.signin")}
        </Link>
      </div>
    );
  }

  return (
    <form className="auth-form auth-login" onSubmit={submit}>
      <p className="form-hint">{usingLink ? t("auth.resetIntro") : t("auth.codeIntro")}</p>
      {usingLink ? null : (
        <>
          <div className="field-group field-line">
            <label htmlFor="email">{t("auth.email")}</label>
            <input
              className="input"
              id="email"
              name="email"
              type="email"
              autoComplete="email"
              required
              value={email}
              onChange={(event) => setEmail(event.target.value)}
            />
          </div>
          <div className="field-group field-line">
            <label htmlFor="code">{t("auth.code")}</label>
            <input
              className="input code-input"
              id="code"
              name="code"
              type="text"
              inputMode="numeric"
              autoComplete="one-time-code"
              pattern={CODE_PATTERN}
              maxLength={6}
              required
              value={code}
              onChange={(event) => setCode(event.target.value.replace(/\D/g, "").slice(0, 6))}
            />
            <p className="form-hint">{t("auth.codeHint")}</p>
          </div>
        </>
      )}
      <div className="field-group field-line">
        <label htmlFor="password">{t("auth.newPassword")}</label>
        <input
          className="input"
          id="password"
          name="password"
          type="password"
          autoComplete="new-password"
          required
          minLength={12}
          maxLength={256}
          value={password}
          onChange={(event) => setPassword(event.target.value)}
        />
        <p className="form-hint">{t("auth.hint")}</p>
      </div>
      {error ? (
        <p className="form-error" role="alert">
          {error}
        </p>
      ) : null}
      <button className="button button-auth" type="submit" disabled={busy}>
        {busy ? t("auth.working") : usingLink ? t("auth.resetSubmit") : t("auth.resetCodeSubmit")}
        {!busy ? <ArrowRightIcon /> : null}
      </button>
      {token ? (
        <p className="auth-switch">
          <button className="text-button" type="button" onClick={() => setMode(usingLink ? "code" : "link")}>
            {usingLink ? t("auth.useCode") : t("auth.useLink")}
          </button>
        </p>
      ) : null}
    </form>
  );
}

type VerifyState = "checking" | "done" | "manual";

/**
 * Confirming an inbox. A link verifies on mount because the link is the whole
 * intent; when the visitor arrives without one — or the link has already been
 * spent — the page asks for the email and the six-digit code instead.
 */
export function VerifyEmailPanel({ token }: { token: string }) {
  const t = useT();
  const [state, setState] = useState<VerifyState>(token ? "checking" : "manual");
  const [email, setEmail] = useState("");
  const [code, setCode] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const attempted = useRef(false);

  useEffect(() => {
    if (!token || attempted.current) return;
    attempted.current = true;
    const run = async () => {
      try {
        await api("/v1/auth/verify-email", { method: "POST", body: { token } });
        setState("done");
      } catch {
        setError(t("auth.verifyLinkProblem"));
        setState("manual");
      }
    };
    void run();
  }, [token, t]);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    setError("");
    try {
      await api("/v1/auth/verify-email", { method: "POST", body: { email, code: code.trim() } });
      setState("done");
    } catch (cause) {
      setError(cause instanceof ApiError ? cause.message : t("auth.networkError"));
    } finally {
      setBusy(false);
    }
  }

  if (state === "checking") {
    return (
      <div className="auth-form auth-login">
        <p className="form-hint">{t("auth.verifyTitle")}</p>
      </div>
    );
  }

  if (state === "done") {
    return (
      <div className="auth-form auth-login">
        <p className="form-hint">{t("auth.verifyDone")}</p>
        <Link className="button button-auth" href="/dashboard">
          {t("auth.openDashboard")}
        </Link>
      </div>
    );
  }

  return (
    <form className="auth-form auth-login" onSubmit={submit}>
      <p className="form-hint">{t("auth.verifyCodeIntro")}</p>
      {error ? (
        <p className="form-error" role="alert">
          {error}
        </p>
      ) : null}
      <div className="field-group field-line">
        <label htmlFor="verify-email">{t("auth.email")}</label>
        <input
          className="input"
          id="verify-email"
          name="email"
          type="email"
          autoComplete="email"
          required
          value={email}
          onChange={(event) => setEmail(event.target.value)}
        />
      </div>
      <div className="field-group field-line">
        <label htmlFor="verify-code">{t("auth.code")}</label>
        <input
          className="input code-input"
          id="verify-code"
          name="code"
          type="text"
          inputMode="numeric"
          autoComplete="one-time-code"
          pattern={CODE_PATTERN}
          maxLength={6}
          required
          value={code}
          onChange={(event) => setCode(event.target.value.replace(/\D/g, "").slice(0, 6))}
        />
        <p className="form-hint">{t("auth.codeHint")}</p>
      </div>
      <button className="button button-auth" type="submit" disabled={busy}>
        {busy ? t("auth.working") : t("auth.verifyCodeSubmit")}
        {!busy ? <ArrowRightIcon /> : null}
      </button>
    </form>
  );
}