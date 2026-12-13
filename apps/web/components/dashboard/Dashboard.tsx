"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { Brand } from "@/components/Brand";
import { api, ApiError } from "@/lib/api";
import type { Merchant } from "@/lib/types";
import { DevicesPanel } from "./DevicesPanel";
import { FraudReviewPanel } from "./FraudReviewPanel";
import { KeysPanel } from "./KeysPanel";
import { OverviewPanel } from "./OverviewPanel";
import { TransactionsPanel } from "./TransactionsPanel";
import { WebhookPanel } from "./WebhookPanel";

type Section = "overview" | "devices" | "transactions" | "fraud" | "keys" | "webhook";

const sections: { id: Section; label: string; title: string; intro: string }[] = [
  {
    id: "overview",
    label: "Overview",
    title: "Your payment activity.",
    intro: "Monitoring status and the totals taken from your own payment records.",
  },
  {
    id: "devices",
    label: "Devices",
    title: "Phones that read payments.",
    intro: "Pair the phone that receives your payment messages and revoke one at any time.",
  },
  {
    id: "transactions",
    label: "Transactions",
    title: "The payment ledger.",
    intro: "Every payment message with its state, its risk level and the evidence behind it.",
  },
  {
    id: "fraud",
    label: "Fraud review",
    title: "The checks that held something back.",
    intro: "Suspicious events, unreadable messages and restricted payers, with the reason for each.",
  },
  {
    id: "keys",
    label: "API keys",
    title: "Keys for your store.",
    intro: "Call the verify API from your checkout. Keys are shown once, stored as hashes, and revocable.",
  },
  {
    id: "webhook",
    label: "Webhook",
    title: "Tell your system when it matches.",
    intro: "Paylix signs every delivery. The secret is shown once and can be rotated at any time.",
  },
];

function isSection(value: string): value is Section {
  return sections.some((item) => item.id === value);
}

export function Dashboard() {
  const [merchant, setMerchant] = useState<Merchant | null>(null);
  const [error, setError] = useState("");
  const [section, setSection] = useState<Section>("overview");
  const router = useRouter();

  // The section lives in the URL fragment, so a section can be linked to and the
  // back button works.
  useEffect(() => {
    function readHash() {
      const next = window.location.hash.replace(/^#/, "");
      if (isSection(next)) setSection(next);
    }
    readHash();
    window.addEventListener("hashchange", readHash);
    return () => window.removeEventListener("hashchange", readHash);
  }, []);

  const goTo = useCallback((next: Section) => {
    setSection(next);
    const url = `${window.location.pathname}#${next}`;
    window.history.replaceState(null, "", url);
  }, []);

  useEffect(() => {
    api<{ merchant: Merchant }>("/v1/auth/me")
      .then((data) => setMerchant(data.merchant))
      .catch((cause) => {
        if (cause instanceof ApiError && cause.status === 401) {
          router.replace("/login");
          return;
        }
        setError(cause instanceof Error ? cause.message : "Could not load your account.");
      });
  }, [router]);

  async function signOut() {
    try {
      await api("/v1/auth/logout", { method: "POST" });
    } finally {
      router.replace("/login");
      router.refresh();
    }
  }

  if (!merchant) {
    return (
      <div className="dashboard-page">
        <div className="dashboard-loading">{error || "Opening your ledger..."}</div>
      </div>
    );
  }

  const active = sections.find((item) => item.id === section) ?? sections[0];
  const sectionButtons = sections.map((item) => (
    <button key={item.id} type="button" aria-current={section === item.id ? "page" : undefined} onClick={() => goTo(item.id)}>
      {item.label}
    </button>
  ));

  return (
    <div className="dashboard-page">
      <a className="skip-link" href="#main">
        Skip to content
      </a>
      <header className="dashboard-top">
        <div className="shell dashboard-top-inner">
          <Brand small />
          <div className="dashboard-account">
            <span>{merchant.email}</span>
            <button className="text-button" type="button" onClick={signOut}>
              Sign out
            </button>
          </div>
        </div>
      </header>
      <main className="shell dashboard-layout" id="main">
        <nav className="dashboard-nav" aria-label="Dashboard">
          {sectionButtons}
          <Link className="text-button" href="/" style={{ paddingLeft: 16 }}>
            Public site
          </Link>
        </nav>
        <div className="dashboard-main">
          <div className="dashboard-tabs-mobile" role="navigation" aria-label="Dashboard sections">
            {sectionButtons}
          </div>
          <div className="dashboard-heading">
            <div>
              <h1>{active.title}</h1>
              <p>{active.intro}</p>
            </div>
          </div>
          <div className="dashboard-section">
            {section === "overview" ? <OverviewPanel /> : null}
            {section === "devices" ? <DevicesPanel /> : null}
            {section === "transactions" ? <TransactionsPanel /> : null}
            {section === "fraud" ? <FraudReviewPanel /> : null}
            {section === "keys" ? <KeysPanel /> : null}
            {section === "webhook" ? <WebhookPanel /> : null}
          </div>
        </div>
      </main>
    </div>
  );
}
