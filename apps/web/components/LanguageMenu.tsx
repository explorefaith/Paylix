"use client";

import { useId } from "react";

import { languageEnglishNames, languageNames, locales, type Locale } from "@/lib/i18n/core";
import { useLanguage, useT } from "./LanguageProvider";

function GlobeIcon() {
  return (
    <svg viewBox="0 0 20 20" aria-hidden="true" focusable="false">
      <circle cx="10" cy="10" r="7.2" fill="none" stroke="currentColor" strokeWidth="1.3" />
      <path
        d="M2.8 10h14.4M10 2.8c2.1 2 3.2 4.4 3.2 7.2S12.1 15.2 10 17.2C7.9 15.2 6.8 12.8 6.8 10S7.9 4.8 10 2.8z"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.3"
      />
    </svg>
  );
}

export function LanguageMenu() {
  const { locale, setLocale } = useLanguage();
  const t = useT();
  const id = useId();

  return (
    <div className="lang-menu">
      <label className="sr-only" htmlFor={id}>
        {t("nav.language")}
      </label>
      <span className="lang-menu-icon" aria-hidden="true">
        <GlobeIcon />
      </span>
      <select
        className="lang-select"
        id={id}
        value={locale}
        onChange={(event) => setLocale(event.target.value as Locale)}
        aria-label={t("nav.language")}
      >
        {locales.map((code) => (
          <option key={code} value={code} lang={code} title={languageEnglishNames[code]}>
            {languageNames[code]}
          </option>
        ))}
      </select>
    </div>
  );
}
