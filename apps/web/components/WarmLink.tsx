"use client";

import Link from "next/link";
import type { ReactNode } from "react";
import { warmOnIntent } from "@/lib/warm";

/**
 * A Link that starts warming the API on hover, focus or touch — before the
 * click. Used for the sign-in / create-account actions, where a sleeping API
 * is the whole delay.
 */
export function WarmLink({
  children,
  href,
  className,
}: {
  children: ReactNode;
  href: string;
  className?: string;
}) {
  return (
    <Link href={href} className={className} {...warmOnIntent()}>
      {children}
    </Link>
  );
}
