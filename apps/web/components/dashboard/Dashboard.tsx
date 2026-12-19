"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useRef, useState } from "react";
import {
  BookOpen,
  ChevronRight,
  Globe,
  HelpCircle,
  KeyRound,
  LayoutDashboard,
  LogOut,
  Menu,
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
import { ConnectedDevicesPanel } from "./ConnectedDevicesPanel";
import { PairPhonePanel } from "./PairPhonePanel";
import { PaymentProvidersPanel } from "./PaymentProvidersPanel";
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
    intro: "Manage supported payment providers, trusted senders and payment message configurations.",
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

const SIDEBAR_KEY = "swippay.sidebar.collapsed";

export function Dashboard() {
  const [section, setSection] = useState<Section>("overview");
  const [mobileNavOpen, setMobileNavOpen] = useState(false);
  const [profileMenuOpen, setProfileMenuOpen] = useState(false);
  const [navQuery, setNavQuery] = useState("");
  const [collapsed, setCollapsed] = useState<boolean>(() => {
    if (typeof window === "undefined") return false;
    try {
      return window.localStorage.getItem(SIDEBAR_KEY) === "1";
    } catch {
      return false;
    }
  });
  const router = useRouter();
  const t = useDashboardT();
  const collapsedView = collapsed && !mobileNavOpen;
  const mainRef = useRef<HTMLElement | null>(null);
  const profileMenuRef = useRef<HTMLDivElement | null>(null);

  
  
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

  
  useEffect(() => {
    const root = document.documentElement;
    root.classList.add("dashboard-viewport");
    return () => root.classList.remove("dashboard-viewport");
  }, []);

  
  useEffect(() => {
    const main = mainRef.current;
    if (!main) return;
    main.scrollTop = 0;
    main.scrollLeft = 0;
  }, [section]);

  
  useEffect(() => {
    if (!profileMenuOpen) return;
    function onPointerDown(event: MouseEvent) {
      if (profileMenuRef.current && !profileMenuRef.current.contains(event.target as Node)) {
        setProfileMenuOpen(false);
      }
    }
    function onKey(event: KeyboardEvent) {
      if (event.key === "Escape") setProfileMenuOpen(false);
    }
    document.addEventListener("mousedown", onPointerDown);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("mousedown", onPointerDown);
      document.removeEventListener("keydown", onKey);
    };
  }, [profileMenuOpen]);

  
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
        
      }
      return next;
    });
  }, []);

  const goTo = useCallback((next: Section) => {
    setSection(next);
    setProfileMenuOpen(false);
    setMobileNavOpen(false);
    if (window.location.hash !== `#${next}`) {
      window.history.pushState(null, "", `#${next}`);
    }
  }, []);

  
  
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

  
  
  useEffect(() => {
    function onUnauthorized() {
      clearApiCache();
      router.replace("/login");
    }
    window.addEventListener("swippay:unauthorized", onUnauthorized);
    return () => window.removeEventListener("swippay:unauthorized", onUnauthorized);
  }, [router]);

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
  /* Pair a device is the primary sidebar action, so it is not repeated in the navigation list. */
  const navSections = sections.filter((item) => item.id !== "pair-phone");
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

        <div className="ws-profile-wrap" ref={profileMenuRef}>
          <button
            type="button"
            className="ws-profile"
            onClick={() => setProfileMenuOpen((open) => !open)}
            aria-haspopup="menu"
            aria-expanded={profileMenuOpen}
            title="Open account menu"
          >
            <span className="ws-avatar">
              {merchant.shop_logo ? (
                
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
          {profileMenuOpen ? (
            <div className="ws-profile-menu" role="menu" aria-label="Account menu">
              <button type="button" role="menuitem" onClick={() => goTo("settings")}>
                <SettingsIcon size={15} aria-hidden="true" />
                <span>Account settings</span>
              </button>
              <button type="button" role="menuitem" onClick={() => void signOut()}>
                <LogOut size={15} aria-hidden="true" />
                <span>{t("nav.signOut")}</span>
              </button>
            </div>
          ) : null}
        </div>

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
                placeholder={t("nav.search")}
                aria-label={t("nav.search")}
                maxLength={40}
              />
            </div>
          ) : null}
          {GROUPS.map((group) => {
            const needle = navQuery.trim().toLowerCase();
            const items = navSections.filter((item) => {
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
          navSections.every((item) => !t(item.label).toLowerCase().includes(navQuery.trim().toLowerCase())) &&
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
        </div>
      </aside>

      <div className="app-body">
        <header className={section === "transactions" || section === "trusted-senders" || section === "connected-phone" || section === "keys" ? "app-topbar app-topbar-compact" : "app-topbar"}>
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
            {section !== "transactions" && section !== "trusted-senders" && section !== "connected-phone" && section !== "keys" ? (
              <div className="topbar-heading-copy">
                <h1>{active.title}</h1>
                <p>{active.intro}</p>
              </div>
            ) : null}
          </div>
        </header>

        {}
        <main className="app-main" id="main" dir="ltr" ref={mainRef}>
          {}
          {meState.data?.email_verified === false ? (
            <VerifyEmailBanner onVerified={() => meState.reload()} />
          ) : null}
          <div className="dashboard-section" key={section}>
            {section === "overview" ? <HomePanel onNavigate={goTo} /> : null}
            {section === "transactions" ? <PaymentsPanel role={role} /> : null}
            {section === "fraud" ? <FraudReviewPanel /> : null}
            {section === "keys" ? <KeysPanel /> : null}
            {section === "webhook" ? <WebhookPanel /> : null}
            {section === "api-reference" ? <ApiReferencePanel /> : null}
            {section === "pair-phone" ? <PairPhonePanel /> : null}
            {section === "trusted-senders" ? <PaymentProvidersPanel /> : null}
            {section === "connected-phone" ? <ConnectedDevicesPanel /> : null}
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
        {}
        <button
          type="button"
          aria-current={sections.slice(4).some((item) => item.id === section) ? "page" : undefined}
          onClick={() => setMobileNavOpen(true)}
        >
          <Menu size={18} aria-hidden="true" />
          <span>{t("nav.more")}</span>
        </button>
      </nav>
    </div>
  );
}

function roleLabel(t: ReturnType<typeof useDashboardT>, role: string): string {
  const key = `role.${role}` as DashboardKey;
  return t(key);
}
