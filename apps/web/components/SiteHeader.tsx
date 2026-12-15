"use client";

import Link from "next/link";
import { useEffect, useRef, useState } from "react";
import { Menu, X } from "lucide-react";
import { usePathname } from "next/navigation";
import { warmOnIntent } from "@/lib/warm";
import { Brand } from "./Brand";
import { LanguageMenu } from "./LanguageMenu";
import { useT } from "./LanguageProvider";

export function SiteHeader() {
  const pathname = usePathname();
  const t = useT();
  const headerRef = useRef<HTMLElement>(null);
  const [menuOpen, setMenuOpen] = useState(false);
  useEffect(() => {
    const node = headerRef.current;
    if (!node) return;
    let lastY = window.scrollY;
    const onScroll = () => {
      const y = window.scrollY;
      const hidden = y > lastY && y > 140;
      node.classList.toggle("header-hidden", hidden);
      node.classList.toggle("header-solid", y > 24);
      lastY = y;
    };
    onScroll();
    window.addEventListener("scroll", onScroll, { passive: true });
    return () => window.removeEventListener("scroll", onScroll);
  }, []);
  return (
    <header className="site-header" ref={headerRef}>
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
            {...warmOnIntent()}
            aria-current={pathname === "/login" ? "page" : undefined}
          >
            {t("nav.signin")}
          </Link>
          <Link
            className="button button-small nav-start"
            href="/register"
            {...warmOnIntent()}
            aria-current={pathname === "/register" ? "page" : undefined}
          >
            {t("nav.start")}
          </Link>
          <a className="button button-small" href="/download/swippay.apk">
            {t("nav.download")}
          </a>
          <button
            type="button"
            className="site-menu-toggle"
            aria-label={menuOpen ? "Close menu" : "Open menu"}
            aria-expanded={menuOpen}
            aria-controls="site-mobile-menu"
            onClick={() => setMenuOpen((open) => !open)}
          >
            {menuOpen ? <X size={20} aria-hidden="true" /> : <Menu size={20} aria-hidden="true" />}
          </button>
        </nav>
      </div>
      {menuOpen ? (
        <div className="site-mobile-menu" id="site-mobile-menu">
          <Link href="/#features" onClick={() => setMenuOpen(false)}>
            {t("nav.features")}
          </Link>
          <Link href="/#how-it-works" onClick={() => setMenuOpen(false)}>
            {t("nav.how")}
          </Link>
          <Link href="/#questions" onClick={() => setMenuOpen(false)}>
            {t("nav.faq")}
          </Link>
          <Link href="/login" onClick={() => setMenuOpen(false)}>
            {t("nav.signin")}
          </Link>
          <Link href="/register" onClick={() => setMenuOpen(false)}>
            {t("nav.start")}
          </Link>
        </div>
      ) : null}
    </header>
  );
}
