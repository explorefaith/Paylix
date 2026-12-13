"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Brand } from "@/components/Brand";
import { clearApiCache } from "@/lib/useApi";
import { api, ApiError } from "@/lib/api";
import { useDashboardT, type DashboardKey } from "@/lib/i18n/dashboard";
import type { Merchant } from "@/lib/types";
import { Button, Notice, PageHeader, Skeleton } from "@/components/ui/Primitives";
import { DevicesPanel } from "./DevicesPanel";
import { FraudReviewPanel } from "./FraudReviewPanel";
import { HomePanel } from "./HomePanel";
import { KeysPanel } from "./KeysPanel";
import { PaymentsPanel } from "./PaymentsPanel";
import { SettingsPanel } from "./SettingsPanel";
import { TeamPanel } from "./TeamPanel";
import { WebhookPanel } from "./WebhookPanel";

type Section = "overview" | "devices" | "transactions" | "fraud" | "keys" | "webhook" | "team" | "settings";

type SectionMeta = {
  id: Section;
  group: DashboardKey;
  label: DashboardKey;
  title: string;
  intro: string;
};

// The sidebar is grouped the way a payments product is usually organised:
// the ledger first, then risk, then the developer surface, then the workspace.
const sections: SectionMeta[] = [
  {
    id: "overview",
    group: "nav.group.payments",
    label: "nav.overview",
    title: "Your payment activity.",
    intro: "Monitoring status and the totals taken from your own payment records.",
  },
  {
    id: "transactions",
    group: "nav.group.payments",
    label: "nav.payments",
    title: "The payment ledger.",
    intro: "Every payment message with its state, its risk level and the evidence behind it.",
  },
  {
    id: "fraud",
    group: "nav.group.risk",
    label: "nav.risk",
    title: "The checks that held something back.",
    intro: "Suspicious events, unreadable messages and restricted payers, with the reason for each.",
  },
  {
    id: "keys",
    group: "nav.group.developers",
    label: "nav.developers",
    title: "Keys for your store.",
    intro: "Call the verify API from your checkout. Keys are shown once, stored as hashes, and revocable.",
  },
  {
    id: "webhook",
    group: "nav.group.developers",
    label: "nav.webhook",
    title: "Tell your system when it matches.",
    intro: "Paylix signs every delivery. The secret is shown once and can be rotated at any time.",
  },
  {
    id: "devices",
    group: "nav.group.workspace",
    label: "nav.devices",
    title: "Phones that read payments.",
    intro: "Pair the phone that receives your payment messages and revoke one at any time.",
  },
  {
    id: "team",
    group: "nav.group.workspace",
    label: "nav.team",
    title: "One workspace, several people.",
    intro: "Invite a colleague with a one-time code, give them a role, and remove them when they leave.",
  },
  {
    id: "settings",
    group: "nav.group.workspace",
    label: "nav.settings",
    title: "Your account and its security.",
    intro: "The business profile, your password, two-factor and the sessions that can reach this account.",
  },
];

function isSection(value: string): value is Section {
  return sections.some((item) => item.id === value);
}

const GROUPS: DashboardKey[] = [
  "nav.group.payments",
  "nav.group.risk",
  "nav.group.developers",
  "nav.group.workspace",
];

export function Dashboard() {
  const [merchant, setMerchant] = useState<Merchant | null>(null);
  const [role, setRole] = useState("");
  const [error, setError] = useState("");
  const [section, setSection] = useState<Section>("overview");
  const [paletteOpen, setPaletteOpen] = useState(false);
  const router = useRouter();
  const t = useDashboardT();

  // Section lives in the URL fragment, and section changes push a history entry
  // so Back and Forward move between sections.
  useEffect(() => {
    function apply() {
      const next = window.location.hash.replace(/^#/, "");
      setSection(isSection(next) ? next : "overview");
    }
    apply();
    window.addEventListener("popstate", apply);
    window.addEventListener("hashchange", apply);
    return () => {
      window.removeEventListener("popstate", apply);
      window.removeEventListener("hashchange", apply);
    };
  }, []);

  const goTo = useCallback((next: Section) => {
    setSection(next);
    setPaletteOpen(false);
    if (window.location.hash !== `#${next}`) {
      window.history.pushState(null, "", `#${next}`);
    }
  }, []);

  // The account is the shell's only own request.
  useEffect(() => {
    api<{ merchant: Merchant; role: string }>("/v1/auth/me")
      .then((data) => {
        setMerchant(data.merchant);
        setRole(data.role ?? "");
      })
      .catch((cause) => {
        if (cause instanceof ApiError && cause.status === 401) {
          router.replace("/login");
          return;
        }
        setError(cause instanceof Error ? cause.message : "Could not load your account.");
      });
  }, [router]);

  // A session that expires mid-visit sends the visitor back to sign in, wherever
  // the request came from.
  useEffect(() => {
    function onUnauthorized() {
      clearApiCache();
      router.replace("/login");
    }
    window.addEventListener("paylix:unauthorized", onUnauthorized);
    return () => window.removeEventListener("paylix:unauthorized", onUnauthorized);
  }, [router]);

  // Command palette: Cmd/Ctrl+K opens it from anywhere in the dashboard.
  useEffect(() => {
    function onKey(event: KeyboardEvent) {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "k") {
        event.preventDefault();
        setPaletteOpen((open) => !open);
      }
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  const signOut = useCallback(async () => {
    try {
      await api("/v1/auth/logout", { method: "POST" });
    } finally {
      clearApiCache();
      router.replace("/login");
      router.refresh();
    }
  }, [router]);

  const active = sections.find((item) => item.id === section) ?? sections[0];
  const retry = useCallback(() => window.location.reload(), []);

  if (!merchant) {
    return (
      <div className="dashboard-page">
        <div className="shell" style={{ paddingTop: 64 }}>
          {error ? (
            <>
              <Notice tone="warn">{error}</Notice>
              <div style={{ marginTop: 16 }}>
                <Button onClick={retry}>Try again</Button>
              </div>
            </>
          ) : (
            <div className="stack-tight" aria-busy="true" aria-label="Opening your ledger">
              <Skeleton width="180px" />
              <Skeleton width="60%" />
              <Skeleton width="40%" />
            </div>
          )}
        </div>
      </div>
    );
  }

  return (
    <div className="dashboard-page">
      <a className="skip-link" href="#main">
        Skip to content
      </a>
      <header className="dashboard-top">
        <div className="shell dashboard-top-inner">
          <Brand small />
          <div className="dashboard-account">
            <button
              type="button"
              className="text-button"
              onClick={() => setPaletteOpen(true)}
              aria-label={t("nav.search")}
            >
              {t("nav.search")} <span className="palette-kbd">⌘K</span>
            </button>
            {role ? <span className="role-chip">{roleLabel(t, role)}</span> : null}
            <span title={`${t("nav.signedInAs")} ${merchant.email}`}>{merchant.email}</span>
            <button className="text-button" type="button" onClick={signOut}>
              {t("nav.signOut")}
            </button>
          </div>
        </div>
      </header>

      <main className="shell dashboard-layout" id="main">
        <nav className="dashboard-nav" aria-label="Dashboard">
          {GROUPS.map((group) => {
            const items = sections.filter((item) => item.group === group);
            if (items.length === 0) return null;
            return (
              <div key={group}>
                <p className="nav-group-label">{t(group)}</p>
                {items.map((item) => (
                  <button
                    key={item.id}
                    type="button"
                    aria-current={section === item.id ? "page" : undefined}
                    onClick={() => goTo(item.id)}
                  >
                    {t(item.label)}
                  </button>
                ))}
              </div>
            );
          })}
          <Link className="text-button" href="/" style={{ paddingLeft: 16 }}>
            Public site
          </Link>
        </nav>

        {/* The shell follows the page direction, but the panel copy is English
            only, so the content region stays left to right: an untranslated
            sentence in an RTL block puts its full stop on the wrong side. */}
        <div className="dashboard-main" dir="ltr">
          <PageHeader title={active.title} description={active.intro} />
          <div className="dashboard-section">
            {section === "overview" ? <HomePanel /> : null}
            {section === "transactions" ? <PaymentsPanel /> : null}
            {section === "fraud" ? <FraudReviewPanel /> : null}
            {section === "keys" ? <KeysPanel /> : null}
            {section === "webhook" ? <WebhookPanel /> : null}
            {section === "devices" ? <DevicesPanel /> : null}
            {section === "team" ? <TeamPanel role={role} /> : null}
            {section === "settings" ? <SettingsPanel role={role} /> : null}
          </div>
        </div>
      </main>

      <nav className="dashboard-bottom-nav" aria-label="Dashboard sections">
        {sections.slice(0, 5).map((item) => (
          <button
            key={item.id}
            type="button"
            aria-current={section === item.id ? "page" : undefined}
            onClick={() => goTo(item.id)}
          >
            {t(item.label)}
          </button>
        ))}
        {/* The sidebar is hidden on a phone, so the sections past the first five
            are reached through the palette, which lists all of them. */}
        <button
          type="button"
          aria-current={sections.slice(5).some((item) => item.id === section) ? "page" : undefined}
          onClick={() => setPaletteOpen(true)}
        >
          {t("nav.more")}
        </button>
      </nav>

      {paletteOpen ? (
        <CommandPalette
          section={section}
          onPick={goTo}
          onClose={() => setPaletteOpen(false)}
          onSignOut={signOut}
        />
      ) : null}
    </div>
  );
}

function roleLabel(t: ReturnType<typeof useDashboardT>, role: string): string {
  const key = `role.${role}` as DashboardKey;
  return t(key);
}

function CommandPalette({
  section,
  onPick,
  onClose,
  onSignOut,
}: {
  section: Section;
  onPick: (next: Section) => void;
  onClose: () => void;
  onSignOut: () => void;
}) {
  const t = useDashboardT();
  const [query, setQuery] = useState("");
  const [activeIndex, setActiveIndex] = useState(0);
  const inputRef = useRef<HTMLInputElement | null>(null);

  const matches = useMemo(() => {
    const needle = query.trim().toLowerCase();
    return sections.filter((item) => {
      if (!needle) return true;
      return (
        t(item.label).toLowerCase().includes(needle) ||
        t(item.group).toLowerCase().includes(needle) ||
        item.title.toLowerCase().includes(needle)
      );
    });
  }, [query, t]);

  useEffect(() => {
    inputRef.current?.focus();
    function onKey(event: KeyboardEvent) {
      if (event.key === "Escape") onClose();
    }
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, [onClose]);

  // Clamp during render instead of correcting the index in an effect, so the
  // highlight can never point past the filtered list.
  const highlighted = Math.min(activeIndex, Math.max(0, matches.length - 1));

  function onInputKey(event: React.KeyboardEvent<HTMLInputElement>) {
    if (event.key === "ArrowDown") {
      event.preventDefault();
      setActiveIndex(Math.min(highlighted + 1, matches.length - 1));
    } else if (event.key === "ArrowUp") {
      event.preventDefault();
      setActiveIndex(Math.max(highlighted - 1, 0));
    } else if (event.key === "Enter" && matches[highlighted]) {
      onPick(matches[highlighted].id);
    }
  }

  return (
    <div
      className="palette-backdrop"
      onClick={(event) => {
        if (event.target === event.currentTarget) onClose();
      }}
    >
      <div className="palette" role="dialog" aria-modal="true" aria-label={t("nav.paletteHint")}>
        <input
          ref={inputRef}
          className="palette-input"
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          onKeyDown={onInputKey}
          placeholder={t("nav.paletteHint")}
          aria-label={t("nav.search")}
        />
        {matches.length === 0 ? (
          <p className="palette-empty">{t("nav.noMatches")}</p>
        ) : (
          <ul className="palette-list">
            {matches.map((item, index) => (
              <li key={item.id}>
                <button
                  type="button"
                  className="palette-item"
                  data-active={index === highlighted}
                  onMouseEnter={() => setActiveIndex(index)}
                  onClick={() => onPick(item.id)}
                  aria-current={section === item.id ? "page" : undefined}
                >
                  <span>{t(item.label)}</span>
                  <span className="palette-group">{t(item.group)}</span>
                </button>
              </li>
            ))}
          </ul>
        )}
        <div className="palette-empty">
          <button type="button" className="text-button" onClick={onSignOut}>
            {t("nav.signOut")}
          </button>{" "}
          <span className="palette-kbd">Esc</span>
        </div>
      </div>
    </div>
  );
}