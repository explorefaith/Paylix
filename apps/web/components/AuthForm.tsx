"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { FormEvent, useState } from "react";
import { api, ApiError } from "@/lib/api";
import { useT } from "./LanguageProvider";

export function AuthForm({ mode }: { mode: "register" | "login" }) {
  const t = useT();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const router = useRouter();
  const registering = mode === "register";

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    setError("");
    try {
      await api<{ csrf_token: string }>(registering ? "/v1/auth/register" : "/v1/auth/login", {
        method: "POST",
        body: { email, password },
      });
      router.replace("/dashboard");
      router.refresh();
    } catch (cause) {
      setError(cause instanceof ApiError ? cause.message : t("auth.networkError"));
      setBusy(false);
    }
  }

  return (
    <form className="auth-form" onSubmit={submit}>
      <div className="field-group">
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
      <div className="field-group">
        <label htmlFor="password">{t("auth.password")}</label>
        <input
          className="input"
          id="password"
          name="password"
          type="password"
          autoComplete={registering ? "new-password" : "current-password"}
          required
          minLength={registering ? 12 : undefined}
          maxLength={256}
          value={password}
          onChange={(event) => setPassword(event.target.value)}
        />
        {registering ? <p className="form-hint">{t("auth.hint")}</p> : null}
      </div>
      {error ? (
        <p className="form-error" role="alert">
          {error}
        </p>
      ) : null}
      <button className="button" type="submit" disabled={busy}>
        {busy ? t("auth.working") : registering ? t("auth.create") : t("auth.signin")}
      </button>
      <p className="auth-switch">
        {registering ? t("auth.haveAccount") : t("auth.newHere")}
        <Link href={registering ? "/login" : "/register"}>
          {registering ? t("auth.signin") : t("auth.createLink")}
        </Link>
      </p>
    </form>
  );
}
