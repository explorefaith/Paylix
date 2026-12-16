"use client";

import Link from "next/link";
import type { ReactNode } from "react";
import { warmOnIntent } from "@/lib/warm";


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
