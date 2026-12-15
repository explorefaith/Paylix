"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { FormEvent, useEffect, useRef, useState } from "react";
import { api, ApiError } from "@/lib/api";
import { prefetchApi, seedApiCache } from "@/lib/useApi";
import { warmApi, warmOnIntent } from "@/lib/warm";
import { useT } from "./LanguageProvider";

const businessTypes = [
  "sole_proprietorship",
  "partnership",
  "limited_company",
  "freelancer",
  "other",
] as const;

const genders = ["male", "female", "other", "prefer_not_to_say"] as const;

const legalDocTypes = [
  "trade_license",
  "nid",
  "passport",
  "company_registration",
  "tax_certificate",
  "other",
] as const;

const TOTAL_STEPS = 13;

function ArrowRightIcon() {
  return (
    <svg className="arrow-icon" viewBox="0 0 24 24" aria-hidden="true" focusable="false">
      <path d="M3.5 12h16m-6.5-6.5L19.5 12l-6.5 6.5" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

function ArrowLeftIcon() {
  return (
    <svg className="arrow-icon" viewBox="0 0 24 24" aria-hidden="true" focusable="false">
      <path d="M20.5 12h-16m6.5-6.5L4.5 12l6.5 6.5" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

function EyeIcon() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true" focusable="false">
      <path d="M2.5 12c2.4-4 5.6-6 9.5-6s7.1 2 9.5 6c-2.4 4-5.6 6-9.5 6s-7.1-2-9.5-6z" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinejoin="round" />
      <circle cx="12" cy="12" r="3" fill="none" stroke="currentColor" strokeWidth="1.6" />
    </svg>
  );
}

function EyeOffIcon() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true" focusable="false">
      <path d="M4 4l16 16M9.9 6.2A9.6 9.6 0 0112 6c3.9 0 7.1 2 9.5 6a13.6 13.6 0 01-2.7 3.3M6.1 8.1A12.9 12.9 0 002.5 12c2.4 4 5.6 6 9.5 6 1.2 0 2.3-.2 3.3-.5" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

function CheckMiniIcon() {
  return (
    <svg viewBox="0 0 20 20" aria-hidden="true" focusable="false">
      <circle cx="10" cy="10" r="8.6" fill="none" stroke="currentColor" strokeWidth="1.4" opacity="0.45" />
      <path d="M6.2 10.4l2.5 2.5L14 7.4" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

/**
 * Register: one field per step, 13 steps.
 * Login: plain single screen (unchanged).
 */
export function AuthForm({ mode }: { mode: "register" | "login" }) {
  const t = useT();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [fullName, setFullName] = useState("");
  const [username, setUsername] = useState("");
  const [dob, setDob] = useState("");
  const [gender, setGender] = useState("");
  const [businessType, setBusinessType] = useState("");
  const [businessName, setBusinessName] = useState("");
  const [whatsapp, setWhatsapp] = useState("");
  const [phone, setPhone] = useState("");
  const [country, setCountry] = useState("");
  const [city, setCity] = useState("");
  const [address, setAddress] = useState("");
  const [website, setWebsite] = useState("");
  const [taxId, setTaxId] = useState("");
  const [legalDocType, setLegalDocType] = useState("");
  const [legalDoc, setLegalDoc] = useState("");
  const [error, setError] = useState("");
  const [stepError, setStepError] = useState("");
  const [busy, setBusy] = useState(false);
  // True only while the first request is still waiting for a sleeping server to
  // wake. The button says so plainly instead of spinning silently, and the form
  // is already warm by the time most visitors submit.
  const [waking, setWaking] = useState(false);
  const [step, setStep] = useState(0);
  const [dir, setDir] = useState<"fwd" | "back">("fwd");
  const [showPassword, setShowPassword] = useState(false);
  const inputRef = useRef<HTMLInputElement | HTMLSelectElement | null>(null);
  const router = useRouter();
  const registering = mode === "register";

  // Focus the first field when the step changes.
  useEffect(() => {
    if (registering) {
      const el = inputRef.current;
      if (el) el.focus({ preventScroll: true });
    }
  }, [step, registering]);

  // Wake the API the moment this page opens, and again on any intent to submit.
  // The visitor spends far longer typing than the server takes to wake, so the
  // cold start is paid here, in the background, not after the click.
  useEffect(() => {
    void warmApi();
  }, []);

  useEffect(() => {
    if (!registering || step < TOTAL_STEPS - 3) return;
    void warmApi();
    prefetchApi("/v1/auth/me");
  }, [registering, step]);

  function validateStep(current: number): string {
    switch (current) {
      case 0:
        return fullName.trim() ? "" : t("auth.stepRequired");
      case 1: {
        const value = username.trim();
        if (!value) return "";
        return /^[A-Za-z0-9_.-]{3,30}$/.test(value) ? "" : t("auth.usernameHint");
      }
      case 4:
        return /.+@.+\..+/.test(email.trim()) ? "" : t("auth.stepEmailInvalid");
      case 5:
        return password.length >= 12 ? "" : t("auth.hint");
      case 8:
        return whatsapp.trim() && !/^[+0-9][0-9 ()-]{6,19}$/.test(whatsapp.trim())
          ? t("auth.stepPhoneInvalid")
          : "";
      case 9:
        return phone.trim() && !/^[+0-9][0-9 ()-]{6,19}$/.test(phone.trim())
          ? t("auth.stepPhoneInvalid")
          : "";
      default:
        return "";
    }
  }

  function nextStep() {
    const problem = validateStep(step);
    if (problem) {
      setStepError(problem);
      return;
    }
    setStepError("");
    setError("");
    setDir("fwd");
    setStep((value) => Math.min(value + 1, TOTAL_STEPS - 1));
  }

  function skipStep() {
    setStepError("");
    setError("");
    setDir("fwd");
    setStep((value) => Math.min(value + 1, TOTAL_STEPS - 1));
  }

  function prevStep() {
    setStepError("");
    setError("");
    setDir("back");
    setStep((value) => Math.max(value - 1, 0));
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (registering && step < TOTAL_STEPS - 1) {
      nextStep();
      return;
    }
    setBusy(true);
    setError("");
    void warmApi();
    // If the server is still asleep after a moment, say so on the button rather
    // than holding a silent spinner. Cleared as soon as the request settles.
    const wakingTimer = window.setTimeout(() => setWaking(true), 1200);
    try {
      const body: Record<string, string> = { email, password };
      if (registering) {
        body.full_name = fullName.trim();
        body.username = username.trim();
        body.dob = dob;
        body.gender = gender;
        body.business_type = businessType;
        body.business_name = businessName.trim();
        body.whatsapp_number = whatsapp.trim();
        body.phone_number = phone.trim();
        body.country = country.trim();
        body.city = city.trim();
        body.address = address.trim();
        body.website = website.trim();
        body.tax_id = taxId.trim();
        body.legal_document_type = legalDocType;
        body.legal_document_name = legalDoc.trim();
      }
      const account = await api<{
        merchant?: unknown;
        role?: string;
        csrf_token?: string;
        email_verified?: boolean;
      }>(
        registering ? "/v1/auth/register" : "/v1/auth/login",
        { method: "POST", body },
      );
      window.clearTimeout(wakingTimer);
      setWaking(false);
      // The dashboard's first question is "who am I?", and the answer is already
      // in this response. Seeding it means the shell paints at once and only
      // refreshes in the background.
      if (registering && account && typeof account === "object" && "merchant" in account && !account.merchant) {
        // The server accepted the email without saying whether an account
        // already existed. Ask the visitor to sign in instead of navigating.
        setError(t("auth.alreadyExistsHint"));
        setBusy(false);
        return;
      }
      if (account && typeof account === "object" && "merchant" in account) {
        seedApiCache("/v1/auth/me", account);
      }
      // Start fetching the overview now, while the navigation is in flight.
      prefetchApi("/v1/dashboard/summary");
      prefetchApi("/v1/dashboard/metrics");
      prefetchApi("/v1/devices");
      router.replace("/dashboard");
      router.refresh();
    } catch (cause) {
      window.clearTimeout(wakingTimer);
      setWaking(false);
      setError(cause instanceof ApiError ? cause.message : t("auth.networkError"));
      setBusy(false);
    }
  }

  if (!registering) {
    return (
      <form className="auth-form auth-login" onSubmit={submit} {...warmOnIntent()}>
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
          <label htmlFor="password">{t("auth.password")}</label>
          <div className="field-with-toggle">
            <input
              className="input"
              id="password"
              name="password"
              type={showPassword ? "text" : "password"}
              autoComplete="current-password"
              required
              maxLength={256}
              value={password}
              onChange={(event) => setPassword(event.target.value)}
            />
            <button
              className="password-toggle"
              type="button"
              aria-label={showPassword ? t("auth.hidePassword") : t("auth.showPassword")}
              aria-pressed={showPassword}
              onClick={() => setShowPassword((value) => !value)}
            >
              {showPassword ? <EyeOffIcon /> : <EyeIcon />}
            </button>
          </div>
        </div>
        {error ? (
          <p className="form-error" role="alert">
            {error}
          </p>
        ) : null}
        <button className="button button-auth" type="submit" disabled={busy}>
          {waking ? t("auth.waking") : busy ? t("auth.working") : t("auth.signin")}
          {!busy ? <ArrowRightIcon /> : null}
        </button>
        <p className="auth-switch">
          <Link href="/forgot-password">{t("auth.forgotLink")}</Link>
        </p>
        <p className="auth-switch">
          {t("auth.newHere")}
          <Link href="/register">{t("auth.createLink")}</Link>
        </p>
      </form>
    );
  }

  const stepTitles = [
    t("auth.stepFullNameTitle"),
    t("auth.stepUsernameTitle"),
    t("auth.stepDobTitle"),
    t("auth.stepGenderTitle"),
    t("auth.stepEmailTitle"),
    t("auth.stepPasswordTitle"),
    t("auth.stepBusinessNameTitle"),
    t("auth.stepBusinessTypeTitle"),
    t("auth.stepWhatsappTitle"),
    t("auth.stepPhoneTitle"),
    t("auth.stepLocationTitle"),
    t("auth.stepWebsiteTitle"),
    t("auth.stepLegalTitle"),
  ];

  const isLast = step === TOTAL_STEPS - 1;
  const isOptionalStep = [1, 2, 3, 6, 7, 8, 9, 10, 11, 12].includes(step);

  const reviewRows: Array<[string, string]> = ([
    [t("auth.fullName"), fullName.trim()],
    [t("auth.username"), username.trim()],
    [t("auth.dob"), dob],
    [t("auth.gender"), gender ? t(`auth.gender.${gender}` as "auth.gender.male") : ""],
    [t("auth.email"), email.trim()],
    [t("auth.businessName"), businessName.trim()],
    [t("auth.businessType"), businessType ? t(`auth.businessType.${businessType}` as "auth.businessType.other") : ""],
    [t("auth.whatsapp"), whatsapp.trim()],
    [t("auth.phone"), phone.trim()],
    [t("auth.country"), country.trim()],
    [t("auth.city"), city.trim()],
    [t("auth.address"), address.trim()],
    [t("auth.website"), website.trim()],
    [t("auth.taxId"), taxId.trim()],
    [t("auth.legalDocType"), legalDocType ? t(`auth.legalDocType.${legalDocType}` as "auth.legalDocType.other") : ""],
    [t("auth.legalDoc"), legalDoc.trim()],
  ] as Array<[string, string]>).filter(([, value]) => value !== "");

  return (
    <form className="auth-form auth-steps" onSubmit={submit} noValidate={step !== 4 && step !== 5} {...warmOnIntent()}>
      <div className="step-meta">
        <p className="step-count">
          {t("auth.stepOf", { current: step + 1, total: TOTAL_STEPS })}
        </p>
        <div className="step-rail" aria-hidden="true">
          {stepTitles.map((title, index) => {
            const stateClass = index === step ? " is-current" : index < step ? " is-done" : "";
            return <span key={title} className={`step-seg${stateClass}`} />;
          })}
        </div>
      </div>
      <ol className="step-dots sr-only" aria-label={t("auth.stepOf", { current: step + 1, total: TOTAL_STEPS })}>
        {stepTitles.map((title, index) => (
          <li key={title}>
            <button
              type="button"
              aria-current={index === step ? "step" : undefined}
              aria-label={`${index + 1}. ${title}`}
              onClick={() => {
                if (index < step) {
                  setDir("back");
                  setStep(index);
                  setStepError("");
                }
              }}
            >
              {title}
            </button>
          </li>
        ))}
      </ol>

      <div className={`stage stage--${dir}`} key={step} aria-live="polite">
      <h2 className="stage-title">{stepTitles[step]}</h2>

      {step === 0 ? (
        <div className="field-group field-line">
          <label htmlFor="fullName">{t("auth.fullName")}</label>
          <input
            ref={(el) => { inputRef.current = el; }}
            className="input"
            id="fullName"
            name="full_name"
            type="text"
            autoComplete="name"
            maxLength={120}
            value={fullName}
            onChange={(event) => setFullName(event.target.value)}
          />
        </div>
      ) : null}

      {step === 1 ? (
        <div className="field-group field-line">
          <label htmlFor="username">{t("auth.username")}</label>
          <input
            ref={(el) => { inputRef.current = el; }}
            className="input"
            id="username"
            name="username"
            type="text"
            autoComplete="username"
            maxLength={30}
            value={username}
            onChange={(event) => setUsername(event.target.value)}
          />
          <p className="form-hint">{t("auth.usernameHint")}</p>
        </div>
      ) : null}

      {step === 2 ? (
        <div className="field-group field-line">
          <label htmlFor="dob">{t("auth.dob")}</label>
          <input
            ref={(el) => { inputRef.current = el; }}
            className="input"
            id="dob"
            name="dob"
            type="date"
            autoComplete="bday"
            value={dob}
            onChange={(event) => setDob(event.target.value)}
          />
        </div>
      ) : null}

      {step === 3 ? (
        <div className="field-group field-line">
          <label htmlFor="gender">{t("auth.gender")}</label>
          <select
            ref={(el) => { inputRef.current = el; }}
            className="input"
            id="gender"
            name="gender"
            value={gender}
            onChange={(event) => setGender(event.target.value)}
          >
            <option value="">{t("auth.optionalSelect")}</option>
            {genders.map((value) => (
              <option key={value} value={value}>
                {t(`auth.gender.${value}` as "auth.gender.male")}
              </option>
            ))}
          </select>
        </div>
      ) : null}

      {step === 4 ? (
        <div className="field-group field-line">
          <label htmlFor="email">{t("auth.email")}</label>
          <input
            ref={(el) => { inputRef.current = el; }}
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
      ) : null}

      {step === 5 ? (
        <div className="field-group field-line">
          <label htmlFor="password">{t("auth.password")}</label>
          <div className="field-with-toggle">
            <input
              ref={(el) => { inputRef.current = el; }}
              className="input"
              id="password"
              name="password"
              type={showPassword ? "text" : "password"}
              autoComplete="new-password"
              required
              minLength={12}
              maxLength={256}
              value={password}
              onChange={(event) => setPassword(event.target.value)}
            />
            <button
              className="password-toggle"
              type="button"
              aria-label={showPassword ? t("auth.hidePassword") : t("auth.showPassword")}
              aria-pressed={showPassword}
              onClick={() => setShowPassword((value) => !value)}
            >
              {showPassword ? <EyeOffIcon /> : <EyeIcon />}
            </button>
          </div>
          <p className="form-hint">{t("auth.hint")}</p>
        </div>
      ) : null}

      {step === 6 ? (
        <div className="field-group field-line">
          <label htmlFor="businessName">{t("auth.businessName")}</label>
          <input
            ref={(el) => { inputRef.current = el; }}
            className="input"
            id="businessName"
            name="business_name"
            type="text"
            autoComplete="organization"
            maxLength={160}
            value={businessName}
            onChange={(event) => setBusinessName(event.target.value)}
          />
        </div>
      ) : null}

      {step === 7 ? (
        <div className="field-group field-line">
          <label htmlFor="businessType">{t("auth.businessType")}</label>
          <select
            ref={(el) => { inputRef.current = el; }}
            className="input"
            id="businessType"
            name="business_type"
            value={businessType}
            onChange={(event) => setBusinessType(event.target.value)}
          >
            <option value="">{t("auth.optionalSelect")}</option>
            {businessTypes.map((value) => (
              <option key={value} value={value}>
                {t(`auth.businessType.${value}` as "auth.businessType.other")}
              </option>
            ))}
          </select>
        </div>
      ) : null}

      {step === 8 ? (
        <div className="field-group field-line">
          <label htmlFor="whatsapp">{t("auth.whatsapp")}</label>
          <input
            ref={(el) => { inputRef.current = el; }}
            className="input"
            id="whatsapp"
            name="whatsapp_number"
            type="tel"
            inputMode="tel"
            autoComplete="tel"
            placeholder="+880 1XXX-XXXXXX"
            maxLength={20}
            value={whatsapp}
            onChange={(event) => setWhatsapp(event.target.value)}
          />
        </div>
      ) : null}

      {step === 9 ? (
        <div className="field-group field-line">
          <label htmlFor="phone">{t("auth.phone")}</label>
          <input
            ref={(el) => { inputRef.current = el; }}
            className="input"
            id="phone"
            name="phone_number"
            type="tel"
            inputMode="tel"
            autoComplete="tel-national"
            maxLength={20}
            value={phone}
            onChange={(event) => setPhone(event.target.value)}
          />
        </div>
      ) : null}

      {step === 10 ? (
        <>
          <div className="field-group field-line">
            <label htmlFor="country">{t("auth.country")}</label>
            <input
              ref={(el) => { inputRef.current = el; }}
              className="input"
              id="country"
              name="country"
              type="text"
              autoComplete="country-name"
              maxLength={60}
              value={country}
              onChange={(event) => setCountry(event.target.value)}
            />
          </div>
          <div className="field-group field-line">
            <label htmlFor="city">{t("auth.city")}</label>
            <input
              className="input"
              id="city"
              name="city"
              type="text"
              autoComplete="address-level2"
              maxLength={80}
              value={city}
              onChange={(event) => setCity(event.target.value)}
            />
          </div>
          <div className="field-group field-line">
            <label htmlFor="address">{t("auth.address")}</label>
            <input
              className="input"
              id="address"
              name="address"
              type="text"
              autoComplete="street-address"
              maxLength={300}
              value={address}
              onChange={(event) => setAddress(event.target.value)}
            />
          </div>
        </>
      ) : null}

      {step === 11 ? (
        <>
          <div className="field-group field-line">
            <label htmlFor="website">{t("auth.website")}</label>
            <input
              ref={(el) => { inputRef.current = el; }}
              className="input"
              id="website"
              name="website"
              type="url"
              autoComplete="url"
              placeholder="https://"
              maxLength={200}
              value={website}
              onChange={(event) => setWebsite(event.target.value)}
            />
          </div>
          <div className="field-group field-line">
            <label htmlFor="taxId">{t("auth.taxId")}</label>
            <input
              className="input"
              id="taxId"
              name="tax_id"
              type="text"
              maxLength={60}
              value={taxId}
              onChange={(event) => setTaxId(event.target.value)}
            />
          </div>
        </>
      ) : null}

      {step === 12 ? (
        <>
          <p className="form-section-title">
            {t("auth.legalSection")} <span className="form-optional">{t("auth.optionalSuffix")}</span>
          </p>
          <div className="field-group field-line">
            <label htmlFor="legalDocType">{t("auth.legalDocType")}</label>
            <select
              ref={(el) => { inputRef.current = el; }}
              className="input"
              id="legalDocType"
              name="legal_document_type"
              value={legalDocType}
              onChange={(event) => setLegalDocType(event.target.value)}
            >
              <option value="">{t("auth.optionalSelect")}</option>
              {legalDocTypes.map((value) => (
                <option key={value} value={value}>
                  {t(`auth.legalDocType.${value}` as "auth.legalDocType.other")}
                </option>
              ))}
            </select>
          </div>
          <div className="field-group field-line">
            <label htmlFor="legalDoc">{t("auth.legalDoc")}</label>
            <input
              className="input"
              id="legalDoc"
              name="legal_document_name"
              type="text"
              placeholder={t("auth.legalDocHint")}
              maxLength={200}
              value={legalDoc}
              onChange={(event) => setLegalDoc(event.target.value)}
            />
            <p className="form-hint">{t("auth.legalDocHint")}</p>
          </div>
          <dl className="step-review">
            {reviewRows.map(([label, value]) => (
              <div key={label} className="step-review-row">
                <dt>{label}</dt>
                <dd>{value}</dd>
              </div>
            ))}
          </dl>
        </>
      ) : null}
      </div>

      {stepError ? (
        <p className="form-error" role="alert">
          {stepError}
        </p>
      ) : null}
      {error ? (
        <p className="form-error" role="alert">
          {error}
        </p>
      ) : null}

      <div className="step-actions">
        {step > 0 ? (
          <button className="button button-secondary" type="button" onClick={prevStep} disabled={busy}>
            <ArrowLeftIcon />
            {t("auth.stepBack")}
          </button>
        ) : null}
        {isOptionalStep ? (
          <button className="button button-ghost" type="button" onClick={skipStep} disabled={busy}>
            {t("auth.stepSkip")}
          </button>
        ) : null}
        {isLast ? (
          <button className="button button-auth" type="submit" disabled={busy}>
            {waking ? t("auth.waking") : busy ? t("auth.working") : t("auth.create")}
            {!busy ? <CheckMiniIcon /> : null}
          </button>
        ) : (
          <button className="button button-auth" type="submit" disabled={busy}>
            {t("auth.stepNext")}
            <ArrowRightIcon />
          </button>
        )}
      </div>

      <p className="auth-switch">
        {t("auth.haveAccount")}
        <Link href="/login">{t("auth.signin")}</Link>
      </p>
    </form>
  );
}
