"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { Brand } from "./Brand";
import { LanguageMenu } from "./LanguageMenu";
import { useT } from "./LanguageProvider";

export function SiteHeader() {
  const pathname = usePathname();
  const t = useT();
  return (
    <header className="site-header">
      <div className="shell site-header-inner">
        <Brand />
        <nav className="site-nav" aria-label={t("a11y.mainNav")}>
          <Link className="site-nav-link site-nav-secondary" href="/#features">
            {t("nav.features")}
          </Link>
          <Link className="site-nav-link site-nav-secondary" href="/#how-it-works">
            {t("nav.how")}
          </Link>
          <Link className="site-nav-link site-nav-secondary" href="/#questions">
            {t("nav.faq")}
          </Link>
          <LanguageMenu />
          <Link
            className="site-nav-link"
            href="/login"
            aria-current={pathname === "/login" ? "page" : undefined}
          >
            {t("nav.signin")}
          </Link>
          <Link
            className="button button-small"
            href="/register"
            aria-current={pathname === "/register" ? "page" : undefined}
          >
            {t("nav.start")}
          </Link>
          <Link className="button button-small" href="/download/paylix.apk" download>
            {t("nav.download")}
          </Link>
        </nav>
      </div>
    </header>
  );
}
