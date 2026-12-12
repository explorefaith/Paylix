import { bn } from "./bn";
import { en } from "./en";
import { es } from "./es";
import { hi } from "./hi";
import { ur } from "./ur";
import { COUNTRY_COOKIE, LANG_COOKIE, LOCALE_MAX_AGE } from "./cookies";

export { COUNTRY_COOKIE, LANG_COOKIE, LOCALE_MAX_AGE };

export const locales = ["en", "bn", "hi", "ur", "es"] as const;

export type Locale = (typeof locales)[number];

export type DictKey = keyof typeof en;

export type Dict = Record<DictKey, string>;

export const dictionaries: Record<Locale, Dict> = { en, bn, hi, ur, es };

export const languageNames: Record<Locale, string> = {
  en: "English",
  bn: "বাংলা",
  hi: "हिन्दी",
  ur: "اردو",
  es: "Español",
};

export const languageEnglishNames: Record<Locale, string> = {
  en: "English",
  bn: "Bangla",
  hi: "Hindi",
  ur: "Urdu",
  es: "Spanish",
};

const byCountry: Record<string, Locale> = {
  BD: "bn",
  IN: "hi",
  PK: "ur",
};

export function isLocale(value: string | undefined): value is Locale {
  return !!value && (locales as readonly string[]).includes(value);
}

export function isRtl(locale: Locale): boolean {
  return locale === "ur";
}

/** Bangladesh reads Bangla, India Hindi, Pakistan Urdu; any other known country Spanish. */
export function localeFromCountry(country: string | undefined): Locale {
  const code = (country ?? "").trim().toUpperCase();
  if (!code) return "en";
  return byCountry[code] ?? "es";
}

export function getDictionary(locale: Locale): Dict {
  return dictionaries[locale] ?? en;
}

export type Translate = (key: DictKey, vars?: Record<string, string | number>) => string;

export function makeTranslate(dict: Dict): Translate {
  return (key, vars) => {
    let text = dict[key] ?? en[key];
    if (vars) {
      for (const [name, value] of Object.entries(vars)) {
        text = text.replaceAll(`{${name}}`, String(value));
      }
    }
    return text;
  };
}
