"use client";

import Image from "next/image";
import { useState } from "react";

import { providerName } from "@/lib/format";
import type { Provider } from "@/lib/types";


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


export function ProviderLabel({ provider }: { provider: Provider | string }) {
  return (
    <span className="provider-label">
      <ProviderLogo provider={provider} />
      {providerName(provider)}
    </span>
  );
}
