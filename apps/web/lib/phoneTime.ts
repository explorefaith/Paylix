import type { Locale } from "@/lib/i18n/core";

export const phoneLocaleTags: Record<Locale, string> = {
  en: "en-US",
  bn: "bn-BD",
  hi: "hi-IN",
  ur: "ur-PK",
  es: "es-ES",
};

export function formatPhoneTime(date: Date, locale: Locale): string {
  return new Intl.DateTimeFormat(phoneLocaleTags[locale], {
    hour: "numeric",
    minute: "2-digit",
  })
    .formatToParts(date)
    .filter((part) => part.type !== "dayPeriod")
    .map((part) => part.value)
    .join("")
    .trim();
}

export function formatPhoneDate(date: Date, locale: Locale): string {
  return new Intl.DateTimeFormat(phoneLocaleTags[locale], {
    weekday: "short",
    day: "numeric",
    month: "short",
  }).format(date);
}
