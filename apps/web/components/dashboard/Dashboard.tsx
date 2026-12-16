"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  Bell,
  BookOpen,
  ChevronRight,
  Globe,
  HelpCircle,
  KeyRound,
  LayoutDashboard,
  LogOut,
  Menu,
  Moon,
  PanelLeftClose,
  PanelLeftOpen,
  Plus,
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
  X,
  type LucideIcon,
} from "lucide-react";
import { Brand } from "@/components/Brand";
import { clearApiCache, useApi } from "@/lib/useApi";
import { api } from "@/lib/api";
import { useDashboardT, type DashboardKey } from "@/lib/i18n/dashboard";
import type { MerchantProfile } from "@/lib/types";
import { Button, Notice, Skeleton } from "@/components/ui/Primitives";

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

type GroupKey =
  | "nav.group.overview"
  | "nav.group.financial"
  | "nav.group.paymentManagement"
  | "nav.group.banking"
  | "nav.group.integrations"
  | "nav.group.workspace";

type SectionMeta = {
  id: Section;
  group: GroupKey;
  label: DashboardKey;
  icon: LucideIcon;
  title: string;
  intro: string;
};

// Every working SwipPay screen stays reachable. The reference groups are mapped
// to real features instead of adding empty destinations.
const sections: SectionMeta[] = [
  {
    id: "overview",
    group: "nav.group.overview",
    label: "nav.overview",
    icon: LayoutDashboard,
    title: "Dashboard",
    intro: "Manage and verify your business payments from one place.",
  },
  {
    id: "transactions",
    group: "nav.group.financial",
    label: "nav.payments",
    icon: ReceiptText,
    title: "Transactions",
    intro: "Every payment message with its verification status, risk level and evidence.",
  },
  {
    id: "fraud",
    group: "nav.group.paymentManagement",
    label: "nav.risk",
    icon: ShieldAlert,
    title: "Risk & alerts",
    intro: "Suspicious events, unreadable messages and restricted payers, with the reason for each.",
  },
  {
    id: "trusted-senders",
    group: "nav.group.paymentManagement",
    label: "nav.trustedSenders",
    icon: WalletCards,
    title: "Payment providers",
    intro: "The senders the phone watches, and every message each sender has produced.",
  },
  {
    id: "connected-phone",
    group: "nav.group.banking",
    label: "nav.connectedPhone",
    icon: Smartphone,
    title: "Connected devices",
    intro: "Pause a phone you mean to bring back, revoke one for good, and see retired devices.",
  },
  {
    id: "pair-phone",
    group: "nav.group.banking",
    label: "nav.pairPhone",
    icon: QrCode,
    title: "Pair a device",
    intro: "One code, one phone. The app reads your payment messages; this page only hands it the credential.",
  },
  {
    id: "keys",
    group: "nav.group.integrations",
    label: "nav.developers",
    icon: KeyRound,
    title: "API keys",
    intro: "Call the verify API from your checkout. Keys are shown once, stored as hashes, and revocable.",
  },
  {
    id: "webhook",
    group: "nav.group.integrations",
    label: "nav.webhook",
    icon: Webhook,
    title: "Webhooks",
    intro: "SwipPay signs every delivery. The secret is shown once and can be rotated at any time.",
  },
  {
    id: "api-reference",
    group: "nav.group.integrations",
    label: "nav.apiReference",
    icon: BookOpen,
    title: "Documentation",
    intro: "Base URL, keys, every request and response, the webhook signature, and failure handling.",
  },
  {
    id: "config-history",
    group: "nav.group.workspace",
    label: "nav.configHistory",
    icon: ScrollText,
    title: "Activity log",
    intro: "The server's own record of every change to phones, senders, keys, webhooks and the team.",
  },
  {
    id: "team",
    group: "nav.group.workspace",
    label: "nav.team",
    icon: Users,
    title: "Team",
    intro: "Invite a colleague with a one-time code, give them a role, and remove them when they leave.",
  },
  {
    id: "settings",
    group: "nav.group.workspace",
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
  "nav.group.overview",
  "nav.group.financial",
  "nav.group.paymentManagement",
  "nav.group.banking",
  "nav.group.integrations",
  "nav.group.workspace",
];

const SIDEBAR_KEY = "paylix.sidebar.collapsed";
const THEME_KEY = "paylix.theme";

export function Dashboard() {
  const [section, setSection] = useState<Section>("overview");
  const [paletteOpen, setPaletteOpen] = useState(false);
  const [mobileNavOpen, setMobileNavOpen] = useState(false);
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
  const router = useRouter();
  const t = useDashboardT();
  const collapsedView = collapsed && !mobileNavOpen;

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

  // The mobile drawer closes with Escape and stops the page behind it scrolling.
  useEffect(() => {
    if (!mobileNavOpen) return;
    function onKey(event: KeyboardEvent) {
      if (event.key === "Escape") setMobileNavOpen(false);
    }
    document.addEventListener("keydown", onKey);
    const previousOverflow = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    return () => {
      document.removeEventListener("keydown", onKey);
      document.body.style.overflow = previousOverflow;
    };
  }, [mobileNavOpen]);

  // A resize back to desktop closes the mobile drawer.
  useEffect(() => {
    const query = window.matchMedia("(min-width: 861px)");
    function onChange(event: MediaQueryListEvent) {
      if (event.matches) setMobileNavOpen(false);
    }
    query.addEventListener("change", onChange);
    return () => query.removeEventListener("change", onChange);
  }, []);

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
    setMobileNavOpen(false);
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
  const profileName = merchant?.business_name?.trim() || merchant?.full_name?.trim() || storeName;
  const storeInitial = profileName.slice(0, 1).toUpperCase();

  if (!merchant) {
    return (
      <div className="dashboard-page">
        <div className="ws-loading">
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
    <div className="dashboard-page" data-collapsed={collapsedView ? "true" : "false"}>
      <a className="skip-link" href="#main">
        Skip to content
      </a>

      {mobileNavOpen ? (
        <button
          type="button"
          className="nav-drawer-scrim"
          aria-label="Close navigation"
          onClick={() => setMobileNavOpen(false)}
        />
      ) : null}

      <aside className="app-rail" aria-label="Sidebar" data-mobile-open={mobileNavOpen ? "true" : "false"}>
        <div className="app-rail-brand">
          <Brand small />
          <button
            type="button"
            className="rail-collapse"
            onClick={toggleCollapsed}
            aria-label={collapsedView ? t("nav.expand") : t("nav.collapse")}
            title={collapsedView ? t("nav.expand") : t("nav.collapse")}
          >
            {collapsedView ? <PanelLeftOpen size={16} /> : <PanelLeftClose size={16} />}
          </button>
          <button
            type="button"
            className="rail-close"
            onClick={() => setMobileNavOpen(false)}
            aria-label="Close navigation"
          >
            <X size={18} />
          </button>
        </div>

        <button
          type="button"
          className="ws-profile"
          onClick={() => goTo("settings")}
          title="Open account settings"
        >
          <span className="ws-avatar">
            {merchant.shop_logo ? (
              // eslint-disable-next-line @next/next/no-img-element
              <img src={merchant.shop_logo} alt={`${profileName} profile`} />
            ) : (
              storeInitial
            )}
          </span>
          <span className="ws-profile-text">
            <strong>{profileName}</strong>
            <span>{merchant.email}</span>
            {role ? <span className="ws-profile-role">{roleLabel(t, role)}</span> : null}
          </span>
          <ChevronRight className="ws-profile-chevron" size={16} aria-hidden="true" />
        </button>

        <button type="button" className="ws-connect" onClick={() => goTo("pair-phone")}>
          <Plus size={17} aria-hidden="true" />
          <span>Pair a new device</span>
        </button>

        <nav className="dashboard-nav" aria-label="Dashboard">
          {!collapsedView ? (
            <div className="nav-search ws-search">
              <Search size={15} aria-hidden="true" />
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
                      aria-label={collapsedView ? label : undefined}
                      title={collapsedView ? label : undefined}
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
          {!collapsedView &&
          navQuery.trim() &&
          sections.every((item) => !t(item.label).toLowerCase().includes(navQuery.trim().toLowerCase())) &&
          !GROUPS.some((group) => t(group).toLowerCase().includes(navQuery.trim().toLowerCase())) ? (
            <p className="nav-empty">{t("nav.noMatches")}</p>
          ) : null}
        </nav>

        <div className="app-rail-foot">
          <button type="button" className="rail-foot-link" onClick={() => goTo("api-reference")}>
            <HelpCircle size={16} aria-hidden="true" />
            <span>{t("nav.help")}</span>
          </button>
          <Link className="rail-foot-link" href="/">
            <Globe size={16} aria-hidden="true" />
            <span>Public site</span>
          </Link>
          <button type="button" className="rail-foot-link rail-foot-signout" onClick={signOut}>
            <LogOut size={16} aria-hidden="true" />
            <span>{t("nav.signOut")}</span>
          </button>
        </div>
      </aside>

      <div className="app-body">
        <header className="app-topbar">
          <div className="topbar-heading">
            <button
              type="button"
              className="mobile-menu-btn"
              onClick={() => setMobileNavOpen(true)}
              aria-label="Open navigation"
              aria-expanded={mobileNavOpen}
            >
              <Menu size={19} aria-hidden="true" />
            </button>
            <div className="topbar-brand-mobile">
              <Brand small />
            </div>
            <div className="topbar-heading-copy">
              <h1>{active.title}</h1>
              <p>{active.intro}</p>
            </div>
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
            <button
              type="button"
              className="topbar-icon-btn"
              onClick={() => goTo("fraud")}
              aria-label="Risk & alerts"
              title="Risk & alerts"
            >
              <Bell size={17} aria-hidden="true" />
            </button>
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
              <button
                className="text-button topbar-signout"
                type="button"
                onClick={signOut}
                aria-label={t("nav.signOut")}
                title={t("nav.signOut")}
              >
                <LogOut size={15} aria-hidden="true" />
                <span>{t("nav.signOut")}</span>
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
          <div className="dashboard-section" key={section}>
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
