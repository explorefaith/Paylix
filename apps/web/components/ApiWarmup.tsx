"use client";

import { useEffect } from "react";
import { usePathname } from "next/navigation";
import { warmApi } from "@/lib/warm";


export function ApiWarmup() {
  const pathname = usePathname();
  useEffect(() => {
    warmApi();
  }, [pathname]);
  return null;
}
