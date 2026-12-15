"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Brand } from "@/components/Brand";
import { clearApiCache, useApi } from "@/lib/useApi";
import { api } from "@/lib/api";
import { useDashboardT, type DashboardKey } from "@/lib/i18n/dashboard";
import type { Merchant } from "@/lib/types";
import { Button, Notice, PageHeader, Skeleton } from "@/components/ui/Primitives";

import { FraudReviewPanel } from "./FraudReviewPanel";
import { HomePanel } from "./HomePanel";
import { KeysPanel } from "./KeysPanel";
import { PaymentsPanel } from "./PaymentsPanel";
import { SettingsPanel } from "./SettingsPanel";
import { TeamPanel } from "./TeamPanel";
import { WebhookPanel } from "./WebhookPanel";
import { ApiReferencePanel } from "./ApiReferencePanel";
import { ConfigHistoryPanel } from "./ConfigHistoryPanel";
import { ConnectedPhonePanel } from "./ConnectedPhonePanel";
import { PairPhonePanel } from "./PairPhonePanel";
import { TrustedSendersPanel } from "./TrustedSendersPanel";
import { VerifyEmailBanner } from "./VerifyEmailBanner";

type Section =
  | "overview"
  | "transactions"
  | "fraud"
  | "keys"
  | "webhook"
  | "api-reference"
  | "pair-phone"
  | "trusted-senders"
  | "connected-phone"
  | "config-history"
  | "team"
  | "settings";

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
    id: "api-reference",
    group: "nav.group.developers",
    label: "nav.apiReference",
    title: "The verify API, end to end.",
    intro: "Base URL, keys, every request and response, the webhook signature, and what to do when something fails.",
  },
  {
    id: "pair-phone",
    group: "nav.group.devices",
    label: "nav.pairPhone",
    title: "Pair a phone.",
    intro: "One code, one phone. The app reads your payment messages; this page only hands it the credential.",
  },
  {
    id: "trusted-senders",
    group: "nav.group.devices",
    label: "nav.trustedSenders",
    title: "The senders you trust.",
    intro: "What the phone is watching, and every message each sender has produced, newest first.",
  },
  {
    id: "connected-phone",
    group: "nav.group.devices",
    label: "nav.connectedPhone",
    title: "Everything you have paired.",
    intro: "Pause a phone you mean to bring back, revoke one for good, and see the ones you have already retired.",
  },
  {
    id: "config-history",
    group: "nav.group.devices",
    label: "nav.configHistory",
    title: "What changed, and when.",
    intro: "The server's own record of every change to phones, senders, keys, webhooks and the team.",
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
  "nav.group.devices",
  "nav.group.developers",
  "nav.group.workspace",
];

export function Dashboard() {

  const [section, setSection] = useState<Section>("overview");
  const [paletteOpen, setPaletteOpen] = useState(false);
  const [navQuery, setNavQuery] = useState("");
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

  // The account is the shell's only own request. It goes through the shared
  // cache so a login that just seeded it paints instantly, then refreshes.
  // Merchant, role and error are derived from that state during render.
  const meState = useApi<{ merchant: Merchant; role: string; email_verified?: boolean }>(
    "/v1/auth/me",
    "Could not load your account.",
  );
  const merchant = meState.data?.merchant ?? null;
  const role = meState.data?.role ?? "";
  const error = meState.error;
  useEffect(() => {
    if (meState.errorStatus === 401) router.replace("/login");
  }, [meState.errorStatus, router]);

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

      {/* An application shell: the rail is pinned to the left edge and runs the
          full height, and the content starts immediately beside it. Nothing is
          centred, so wide screens use their width for the data. */}
      <aside className="app-rail">
        <div className="app-rail-brand">
          <Brand small />
        </div>
        <nav className="dashboard-nav" aria-label="Dashboard">
          {/* A filter over the same list, so a long sidebar stays navigable
              without inventing a second set of destinations. */}
          <div className="nav-search">
            <input
              value={navQuery}
              onChange={(event) => setNavQuery(event.target.value)}
              placeholder={t("nav.filter")}
              aria-label={t("nav.filter")}
              maxLength={40}
            />
          </div>
          {GROUPS.map((group) => {
            const needle = navQuery.trim().toLowerCase();
            const items = sections.filter((item) => {
              if (item.group !== group) return false;
              if (!needle) return true;
              return t(item.label).toLowerCase().includes(needle) || t(group).toLowerCase().includes(needle);
            });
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
          {navQuery.trim() &&
          sections.every((item) => !t(item.label).toLowerCase().includes(navQuery.trim().toLowerCase())) &&
          !GROUPS.some((group) => t(group).toLowerCase().includes(navQuery.trim().toLowerCase())) ? (
            <p className="nav-empty">{t("nav.noMatches")}</p>
          ) : null}
        </nav>
        <div className="app-rail-foot">
          <Link href="/">Public site</Link>
        </div>
      </aside>

      <div className="app-body">
        <header className="app-topbar">
          <div className="app-topbar-brand">
            <Brand small />
          </div>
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
        </header>

        {/* The shell follows the page direction, but the panel copy is English
            only, so the content region stays left to right: an untranslated
            sentence in an RTL block puts its full stop on the wrong side. */}
        <main className="app-main" id="main" dir="ltr">
          {/* Soft verification: only once the account answered, and only while the
              server says the inbox is unproven. A refresh after verifying (or the
              resend button's own answer) takes it away. */}
          {meState.data?.email_verified === false ? (
            <VerifyEmailBanner onVerified={() => meState.reload()} />
          ) : null}
          <PageHeader title={active.title} description={active.intro} />
          <div className="dashboard-section">
            {section === "overview" ? <HomePanel /> : null}
            {section === "transactions" ? <PaymentsPanel role={role} /> : null}
            {section === "fraud" ? <FraudReviewPanel /> : null}
            {section === "keys" ? <KeysPanel /> : null}
            {section === "webhook" ? <WebhookPanel /> : null}
            {section === "api-reference" ? <ApiReferencePanel /> : null}
            {section === "pair-phone" ? <PairPhonePanel /> : null}
            {section === "trusted-senders" ? <TrustedSendersPanel /> : null}
            {section === "connected-phone" ? <ConnectedPhonePanel /> : null}
            {section === "config-history" ? <ConfigHistoryPanel /> : null}
            {section === "team" ? <TeamPanel role={role} /> : null}
            {section === "settings" ? <SettingsPanel role={role} /> : null}
          </div>
        </main>
      </div>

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