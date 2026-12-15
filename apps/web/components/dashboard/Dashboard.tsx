"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  Bell,
  BookOpen,
  Globe,
  HelpCircle,
  KeyRound,
  LayoutDashboard,
  LogOut,
  Moon,
  PanelLeftClose,
  PanelLeftOpen,
  QrCode,
  ReceiptText,
  ScrollText,
  Search,
  Settings as SettingsIcon,
  ShieldAlert,
  Smartphone,
  Sun,
  Users,
  WalletCards,
  Webhook,
  type LucideIcon,
} from "lucide-react";
import { Brand } from "@/components/Brand";
import { clearApiCache, useApi } from "@/lib/useApi";
import { api } from "@/lib/api";
import { useDashboardT, type DashboardKey } from "@/lib/i18n/dashboard";
import type { MerchantProfile } from "@/lib/types";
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

type GroupKey = "nav.group.workspace" | "nav.group.developer" | "nav.group.preferences";

type SectionMeta = {
  id: Section;
  group: GroupKey;
  label: DashboardKey;
  icon: LucideIcon;
  title: string;
  intro: string;
};

// The sidebar is grouped into Workspace, Developer and Preferences. Every
// working screen stays reachable; nothing is removed for the redesign.
const sections: SectionMeta[] = [
  {
    id: "overview",
    group: "nav.group.workspace",
    label: "nav.overview",
    icon: LayoutDashboard,
    title: "Overview",
    intro: "Verified payments, monitoring status and the totals from your own records.",
  },
  {
    id: "transactions",
    group: "nav.group.workspace",
    label: "nav.payments",
    icon: ReceiptText,
    title: "Transactions",
    intro: "Every payment message with its verification status, risk level and evidence.",
  },
  {
    id: "connected-phone",
    group: "nav.group.workspace",
    label: "nav.connectedPhone",
    icon: Smartphone,
    title: "Devices",
    intro: "Pause a phone you mean to bring back, revoke one for good, and see retired devices.",
  },
  {
    id: "trusted-senders",
    group: "nav.group.workspace",
    label: "nav.trustedSenders",
    icon: WalletCards,
    title: "Payment providers",
    intro: "The senders the phone watches, and every message each sender has produced.",
  },
  {
    id: "fraud",
    group: "nav.group.workspace",
    label: "nav.risk",
    icon: ShieldAlert,
    title: "Risk & alerts",
    intro: "Suspicious events, unreadable messages and restricted payers, with the reason for each.",
  },
  {
    id: "keys",
    group: "nav.group.developer",
    label: "nav.developers",
    icon: KeyRound,
    title: "API keys",
    intro: "Call the verify API from your checkout. Keys are shown once, stored as hashes, and revocable.",
  },
  {
    id: "webhook",
    group: "nav.group.developer",
    label: "nav.webhook",
    icon: Webhook,
    title: "Webhooks",
    intro: "SwipPay signs every delivery. The secret is shown once and can be rotated at any time.",
  },
  {
    id: "api-reference",
    group: "nav.group.developer",
    label: "nav.apiReference",
    icon: BookOpen,
    title: "Documentation",
    intro: "Base URL, keys, every request and response, the webhook signature, and failure handling.",
  },
  {
    id: "config-history",
    group: "nav.group.developer",
    label: "nav.configHistory",
    icon: ScrollText,
    title: "Activity log",
    intro: "The server's own record of every change to phones, senders, keys, webhooks and the team.",
  },
  {
    id: "pair-phone",
    group: "nav.group.developer",
    label: "nav.pairPhone",
    icon: QrCode,
    title: "Pair a device",
    intro: "One code, one phone. The app reads your payment messages; this page only hands it the credential.",
  },
  {
    id: "team",
    group: "nav.group.preferences",
    label: "nav.team",
    icon: Users,
    title: "Team",
    intro: "Invite a colleague with a one-time code, give them a role, and remove them when they leave.",
  },
  {
    id: "settings",
    group: "nav.group.preferences",
    label: "nav.settings",
    icon: SettingsIcon,
    title: "Settings & security",
    intro: "The business profile, your password, two-factor and the sessions that can reach this account.",
  },
];

function isSection(value: string): value is Section {
  return sections.some((item) => item.id === value);
}

const GROUPS: GroupKey[] = [
  "nav.group.workspace",
  "nav.group.developer",
  "nav.group.preferences",
];

const SIDEBAR_KEY = "paylix.sidebar.collapsed";
const THEME_KEY = "paylix.theme";

export function Dashboard() {
  const [section, setSection] = useState<Section>("overview");
  const [paletteOpen, setPaletteOpen] = useState(false);
  const [navQuery, setNavQuery] = useState("");
  const [collapsed, setCollapsed] = useState<boolean>(() => {
    if (typeof window === "undefined") return false;
    try {
      return window.localStorage.getItem(SIDEBAR_KEY) === "1";
    } catch {
      return false;
    }
  });
  const [theme, setTheme] = useState<"light" | "dark">(() => {
    if (typeof window === "undefined") return "light";
    try {
      return window.localStorage.getItem(THEME_KEY) === "dark" ? "dark" : "light";
    } catch {
      return "light";
    }
  });
  const [today] = useState(() =>
    new Intl.DateTimeFormat("en-GB", {
      weekday: "short",
      day: "numeric",
      month: "short",
      year: "numeric",
    }).format(new Date()),
  );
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

  // Apply the optional theme token set to the document root.
  useEffect(() => {
    document.documentElement.dataset.theme = theme;
  }, [theme]);

  const toggleCollapsed = useCallback(() => {
    setCollapsed((value) => {
      const next = !value;
      try {
        window.localStorage.setItem(SIDEBAR_KEY, next ? "1" : "0");
      } catch {
        // Ignore storage errors.
      }
      return next;
    });
  }, []);

  const toggleTheme = useCallback(() => {
    setTheme((value) => {
      const next = value === "dark" ? "light" : "dark";
      document.documentElement.dataset.theme = next;
      try {
        window.localStorage.setItem(THEME_KEY, next);
      } catch {
        // Ignore storage errors.
      }
      return next;
    });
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
  const meState = useApi<{ merchant: MerchantProfile; role: string; email_verified?: boolean }>(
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
  const storeName = merchant?.business_name?.trim() || merchant?.email?.split("@")[0] || "SwipPay";
  const storeInitial = storeName.slice(0, 1).toUpperCase();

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
    <div className="dashboard-page" data-collapsed={collapsed ? "true" : "false"}>
      <a className="skip-link" href="#main">
        Skip to content
      </a>

      <aside className="app-rail" aria-label="Sidebar">
        <div className="app-rail-brand">
          <Brand small />
          <button
            type="button"
            className="rail-collapse"
            onClick={toggleCollapsed}
            aria-label={collapsed ? t("nav.expand") : t("nav.collapse")}
            title={collapsed ? t("nav.expand") : t("nav.collapse")}
          >
            {collapsed ? <PanelLeftOpen size={16} /> : <PanelLeftClose size={16} />}
          </button>
        </div>

        <nav className="dashboard-nav" aria-label="Dashboard">
          {!collapsed ? (
            <div className="nav-search">
              <input
                value={navQuery}
                onChange={(event) => setNavQuery(event.target.value)}
                placeholder={t("nav.filter")}
                aria-label={t("nav.filter")}
                maxLength={40}
              />
            </div>
          ) : null}
          {GROUPS.map((group) => {
            const needle = navQuery.trim().toLowerCase();
            const items = sections.filter((item) => {
              if (item.group !== group) return false;
              if (!needle) return true;
              return t(item.label).toLowerCase().includes(needle) || t(group).toLowerCase().includes(needle);
            });
            if (items.length === 0) return null;
            return (
              <div key={group} className="nav-group">
                <p className="nav-group-label">{t(group)}</p>
                {items.map((item) => {
                  const Icon = item.icon;
                  const label = t(item.label);
                  return (
                    <button
                      key={item.id}
                      type="button"
                      className="nav-item"
                      aria-current={section === item.id ? "page" : undefined}
                      aria-label={collapsed ? label : undefined}
                      title={collapsed ? label : undefined}
                      onClick={() => goTo(item.id)}
                    >
                      <Icon size={18} aria-hidden="true" />
                      <span>{label}</span>
                    </button>
                  );
                })}
              </div>
            );
          })}
          {!collapsed &&
          navQuery.trim() &&
          sections.every((item) => !t(item.label).toLowerCase().includes(navQuery.trim().toLowerCase())) &&
          !GROUPS.some((group) => t(group).toLowerCase().includes(navQuery.trim().toLowerCase())) ? (
            <p className="nav-empty">{t("nav.noMatches")}</p>
          ) : null}
        </nav>

        <div className="app-rail-foot">
          <div className="rail-store" title={storeName}>
            <span className="rail-avatar">
              {merchant.shop_logo ? (
                // eslint-disable-next-line @next/next/no-img-element
                <img src={merchant.shop_logo} alt="" />
              ) : (
                storeInitial
              )}
            </span>
            <span className="rail-store-text">
              <strong>{storeName}</strong>
              <span>{merchant.email}</span>
            </span>
          </div>
          <a className="rail-foot-link" href="#api-reference" onClick={() => goTo("api-reference")}>
            <HelpCircle size={16} aria-hidden="true" />
            <span>{t("nav.help")}</span>
          </a>
          <Link className="rail-foot-link" href="/">
            <Globe size={16} aria-hidden="true" />
            <span>Public site</span>
          </Link>
        </div>
      </aside>

      <div className="app-body">
        <header className="app-topbar">
          <div className="app-topbar-brand">
            <Brand small />
          </div>
          <div className="topbar-context">
            <strong>{storeName}</strong>
            <span>{today || active.title}</span>
          </div>
          <div className="topbar-actions">
            <button
              type="button"
              className="topbar-search"
              onClick={() => setPaletteOpen(true)}
              aria-label={t("nav.search")}
            >
              <Search size={16} aria-hidden="true" />
              <span>{t("nav.search")}</span>
              <span className="palette-kbd">⌘K</span>
            </button>
            <Link className="topbar-icon-btn" href="#fraud" onClick={() => goTo("fraud")} aria-label="Risk & alerts" title="Risk & alerts">
              <Bell size={17} aria-hidden="true" />
            </Link>
            <button
              type="button"
              className="topbar-icon-btn"
              onClick={toggleTheme}
              aria-label={t("nav.theme")}
              title={t("nav.theme")}
            >
              {theme === "dark" ? <Sun size={17} aria-hidden="true" /> : <Moon size={17} aria-hidden="true" />}
            </button>
            <div className="dashboard-account">
              {role ? <span className="role-chip">{roleLabel(t, role)}</span> : null}
              <span title={`${t("nav.signedInAs")} ${merchant.email}`}>{merchant.email}</span>
              <button className="text-button" type="button" onClick={signOut}>
                <LogOut size={14} aria-hidden="true" />
                {t("nav.signOut")}
              </button>
            </div>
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
        {sections.slice(0, 4).map((item) => {
          const Icon = item.icon;
          return (
            <button
              key={item.id}
              type="button"
              aria-current={section === item.id ? "page" : undefined}
              onClick={() => goTo(item.id)}
            >
              <Icon size={18} aria-hidden="true" />
              <span>{t(item.label)}</span>
            </button>
          );
        })}
        {/* The sidebar is hidden on a phone, so the remaining sections are
            reached through the palette, which lists all of them. */}
        <button
          type="button"
          aria-current={sections.slice(4).some((item) => item.id === section) ? "page" : undefined}
          onClick={() => setPaletteOpen(true)}
        >
          <LayoutDashboard size={18} aria-hidden="true" />
          <span>{t("nav.more")}</span>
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
            {matches.map((item, index) => {
              const Icon = item.icon;
              return (
                <li key={item.id}>
                  <button
                    type="button"
                    className="palette-item"
                    data-active={index === highlighted}
                    onMouseEnter={() => setActiveIndex(index)}
                    onClick={() => onPick(item.id)}
                    aria-current={section === item.id ? "page" : undefined}
                  >
                    <span style={{ display: "inline-flex", alignItems: "center", gap: 10 }}>
                      <Icon size={17} aria-hidden="true" />
                      {t(item.label)}
                    </span>
                    <span className="palette-group">{t(item.group)}</span>
                  </button>
                </li>
              );
            })}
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
