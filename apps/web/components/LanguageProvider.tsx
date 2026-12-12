"use client";

import { useRouter } from "next/navigation";
import { createContext, useCallback, useContext, useEffect, useMemo, useRef } from "react";

import {
  LANG_COOKIE,
  dictionaries,
  isRtl,
  makeTranslate,
  type Locale,
  type Translate,
} from "@/lib/i18n/core";

type LanguageValue = {
  locale: Locale;
  t: Translate;
  setLocale: (locale: Locale) => void;
};

const LanguageContext = createContext<LanguageValue | null>(null);

function applyDocumentLocale(locale: Locale) {
  document.documentElement.lang = locale;
  document.documentElement.dir = isRtl(locale) ? "rtl" : "ltr";
}

export function LanguageProvider({
  locale: initialLocale,
  children,
}: {
  locale: Locale;
  children: React.ReactNode;
}) {
  const router = useRouter();
  const appliedRef = useRef<Locale>(initialLocale);

  useEffect(() => {
    if (appliedRef.current !== initialLocale) {
      appliedRef.current = initialLocale;
      applyDocumentLocale(initialLocale);
    }
  }, [initialLocale]);

  const setLocale = useCallback(
    (next: Locale) => {
      document.cookie = `${LANG_COOKIE}=${next}; path=/; max-age=31536000; samesite=lax`;
      appliedRef.current = next;
      applyDocumentLocale(next);
      router.refresh();
    },
    [router],
  );

  const value = useMemo<LanguageValue>(
    () => ({ locale: initialLocale, t: makeTranslate(dictionaries[initialLocale] ?? dictionaries.en), setLocale }),
    [initialLocale, setLocale],
  );

  return <LanguageContext.Provider value={value}>{children}</LanguageContext.Provider>;
}

export function useLanguage(): LanguageValue {
  const value = useContext(LanguageContext);
  if (!value) {
    // Components rendered outside the provider fall back to English.
    return { locale: "en", t: makeTranslate(dictionaries.en), setLocale: () => {} };
  }
  return value;
}

export function useT(): Translate {
  return useLanguage().t;
}

export function useLocale(): Locale {
  return useLanguage().locale;
}
