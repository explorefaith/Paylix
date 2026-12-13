"use client";

import Image from "next/image";
import { useState } from "react";

import { providerName } from "@/lib/format";
import type { Provider } from "@/lib/types";

/**
 * The mark for a payment provider.
 *
 * The official artwork lives in `public/brands/<provider>.svg` and is used when
 * it is there. When it is not — a provider we have no mark for, or a deployment
 * that has not had the files dropped in — this falls back to a coloured initial
 * rather than a broken image, so the ledger never shows a hole where a brand
 * should be.
 */
export function ProviderLogo({ provider, size = 18 }: { provider: Provider | string; size?: number }) {
  const [missing, setMissing] = useState(false);
  const label = providerName(provider);

  if (missing) {
    return (
      <span className="provider-mark" data-provider={provider} title={label} aria-hidden="true">
        {label.slice(0, 1).toUpperCase()}
      </span>
    );
  }

  return (
    <Image
      className="provider-logo"
      src={`/brands/${provider}.svg`}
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
