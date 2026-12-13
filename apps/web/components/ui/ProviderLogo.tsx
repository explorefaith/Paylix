"use client";

import Image from "next/image";
import { useState } from "react";

import { providerName } from "@/lib/format";
import type { Provider } from "@/lib/types";

/**
 * The providers we have artwork for, in `public/brands/<name>.png`.
 *
 * The list doubles as a guard: the provider string reaches this component from
 * the API, so only a name that is on it is ever turned into a path.
 */
const marks = new Set([
  "bkash",
  "cellfin",
  "marcent",
  "mcash",
  "nagad",
  "ok-wallet",
  "pathao-pay",
  "rocket",
  "tap",
  "upay",
]);

/**
 * The mark for a payment provider.
 *
 * The official artwork lives in `public/brands/<provider>.png`. When a provider
 * has no file — one we have no mark for, or a deployment that has not had the
 * files dropped in — this falls back to a coloured initial rather than a broken
 * image, so the ledger never shows a hole where a brand should be.
 *
 * The source images are not square (612×408 for bKash, 350×350 for Rocket), so
 * the square box plus `object-fit: contain` in `.provider-logo` is what keeps
 * each mark's own proportions.
 */
export function ProviderLogo({ provider, size = 18 }: { provider: Provider | string; size?: number }) {
  const [missing, setMissing] = useState(false);
  const label = providerName(provider);

  if (missing || !marks.has(String(provider).toLowerCase())) {
    return (
      <span className="provider-mark" data-provider={provider} title={label} aria-hidden="true">
        {label.slice(0, 1).toUpperCase()}
      </span>
    );
  }

  return (
    <Image
      className="provider-logo"
      src={`/brands/${String(provider).toLowerCase()}.png`}
      alt=""
      width={size}
      height={size}
      onError={() => setMissing(true)}
      aria-hidden="true"
    />
  );
}

/** A provider's mark with its name beside it, which is how it appears in lists. */
export function ProviderLabel({ provider }: { provider: Provider | string }) {
  return (
    <span className="provider-label">
      <ProviderLogo provider={provider} />
      {providerName(provider)}
    </span>
  );
}
