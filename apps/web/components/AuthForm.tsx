"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { FormEvent, useState } from "react";
import { api, ApiError } from "@/lib/api";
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
  const [busy, setBusy] = useState(false);
  const router = useRouter();
  const registering = mode === "register";

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    setError("");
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
      await api<{ csrf_token: string }>(registering ? "/v1/auth/register" : "/v1/auth/login", {
        method: "POST",
        body,
      });
      router.replace("/dashboard");
      router.refresh();
    } catch (cause) {
      setError(cause instanceof ApiError ? cause.message : t("auth.networkError"));
      setBusy(false);
    }
  }

  const selectClass = "input";

  return (
    <form className="auth-form" onSubmit={submit}>
      {registering ? (
        <>
          <p className="form-section-title">{t("auth.personalSection")}</p>
          <div className="field-group">
            <label htmlFor="fullName">{t("auth.fullName")}</label>
            <input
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
          <div className="field-group">
            <label htmlFor="username">{t("auth.username")}</label>
            <input
              className="input"
              id="username"
              name="username"
              type="text"
              autoComplete="username"
              pattern="[A-Za-z0-9_.\-]{3,30}"
              title={t("auth.usernameHint")}
              maxLength={30}
              value={username}
              onChange={(event) => setUsername(event.target.value)}
            />
            <p className="form-hint">{t("auth.usernameHint")}</p>
          </div>
          <div className="field-row">
            <div className="field-group">
              <label htmlFor="dob">{t("auth.dob")}</label>
              <input
                className="input"
                id="dob"
                name="dob"
                type="date"
                autoComplete="bday"
                value={dob}
                onChange={(event) => setDob(event.target.value)}
              />
            </div>
            <div className="field-group">
              <label htmlFor="gender">{t("auth.gender")}</label>
              <select
                className={selectClass}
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
          </div>
        </>
      ) : null}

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

      {registering ? (
        <>
          <p className="form-section-title">{t("auth.businessSection")}</p>
          <div className="field-row">
            <div className="field-group">
              <label htmlFor="businessName">{t("auth.businessName")}</label>
              <input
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
            <div className="field-group">
              <label htmlFor="businessType">{t("auth.businessType")}</label>
              <select
                className={selectClass}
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
          </div>
          <div className="field-row">
            <div className="field-group">
              <label htmlFor="whatsapp">{t("auth.whatsapp")}</label>
              <input
                className="input"
                id="whatsapp"
                name="whatsapp_number"
                type="tel"
                inputMode="tel"
                autoComplete="tel"
                pattern="[+0-9][0-9 ()\-]{6,19}"
                placeholder="+880 1XXX-XXXXXX"
                maxLength={20}
                value={whatsapp}
                onChange={(event) => setWhatsapp(event.target.value)}
              />
            </div>
            <div className="field-group">
              <label htmlFor="phone">{t("auth.phone")}</label>
              <input
                className="input"
                id="phone"
                name="phone_number"
                type="tel"
                inputMode="tel"
                autoComplete="tel-national"
                pattern="[+0-9][0-9 ()\-]{6,19}"
                maxLength={20}
                value={phone}
                onChange={(event) => setPhone(event.target.value)}
              />
            </div>
          </div>
          <div className="field-row">
            <div className="field-group">
              <label htmlFor="country">{t("auth.country")}</label>
              <input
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
            <div className="field-group">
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
          </div>
          <div className="field-group">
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
          <div className="field-row">
            <div className="field-group">
              <label htmlFor="website">{t("auth.website")}</label>
              <input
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
            <div className="field-group">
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
          </div>

          <p className="form-section-title">
            {t("auth.legalSection")} <span className="form-optional">{t("auth.optionalSuffix")}</span>
          </p>
          <div className="field-group">
            <label htmlFor="legalDocType">{t("auth.legalDocType")}</label>
            <select
              className={selectClass}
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
          <div className="field-group">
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
        </>
      ) : null}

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
