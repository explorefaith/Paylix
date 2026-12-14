"use client";

import { useEffect } from "react";
import { usePathname } from "next/navigation";
import { warmApi } from "@/lib/warm";

/**
 * Starts warming the API as soon as any page is open.
 *
 * The API runs on a free host that sleeps when idle, and waking it takes far
 * longer than signing in does. Nearly every visitor arrives through the landing
 * page or an auth page and spends at least a few seconds there, so the cold
 * start is almost always paid for in background instead of at the moment the
 * button is pressed. The ping is fire-and-forget: it carries no credentials and
 * its answer is discarded.
 */
export function ApiWarmup() {
  const pathname = usePathname();
  useEffect(() => {
    warmApi();
  }, [pathname]);
  return null;
}
