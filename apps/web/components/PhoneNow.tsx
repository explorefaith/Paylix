"use client";

import { useEffect, useState } from "react";

import { formatPhoneDate, formatPhoneTime } from "@/lib/phoneTime";
import type { Locale } from "@/lib/i18n/core";

function useLivePhoneText(locale: Locale, initialText: string, kind: "time" | "date") {
  const [text, setText] = useState(initialText);

  useEffect(() => {
    const update = () => {
      const now = new Date();
      setText(kind === "time" ? formatPhoneTime(now, locale) : formatPhoneDate(now, locale));
    };
    update();
    const id = window.setInterval(update, 20_000);
    return () => window.clearInterval(id);
  }, [kind, locale]);

  return text;
}

export function LivePhoneTime({ locale, initialText }: { locale: Locale; initialText: string }) {
  const text = useLivePhoneText(locale, initialText, "time");
  return <span className="phone-time">{text}</span>;
}

export function LivePhoneDate({ locale, initialText }: { locale: Locale; initialText: string }) {
  const text = useLivePhoneText(locale, initialText, "date");
  return <span>{text}</span>;
}
