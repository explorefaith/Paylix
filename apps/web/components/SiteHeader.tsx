"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { Brand } from "./Brand";

export function SiteHeader() {
  const pathname = usePathname();
  return (
    <header className="site-header">
      <div className="shell site-header-inner">
        <Brand />
        <nav className="site-nav" aria-label="Main">
          <Link className="site-nav-link site-nav-secondary" href="/#features">
            Features
          </Link>
          <Link className="site-nav-link site-nav-secondary" href="/#how-it-works">
            How it works
          </Link>
          <Link className="site-nav-link site-nav-secondary" href="/#questions">
            FAQ
          </Link>
          <Link
            className="site-nav-link"
            href="/login"
            aria-current={pathname === "/login" ? "page" : undefined}
          >
            Sign in
          </Link>
          <Link
            className="button button-small"
            href="/register"
            aria-current={pathname === "/register" ? "page" : undefined}
          >
            Start
          </Link>
          <Link
            className="button button-small"
            href="/download/paylix.apk"
            download
          >
            Download
          </Link>
        </nav>
      </div>
    </header>
  );
}