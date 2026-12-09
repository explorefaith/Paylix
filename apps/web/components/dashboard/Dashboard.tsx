"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { Brand } from "@/components/Brand";
import { api, ApiError } from "@/lib/api";
import type { Merchant } from "@/lib/types";
import { DevicesPanel } from "./DevicesPanel";
import { KeysPanel } from "./KeysPanel";
import { SendersPanel } from "./SendersPanel";
import { TransactionsPanel } from "./TransactionsPanel";
import { WebhookPanel } from "./WebhookPanel";

type Section = "devices" | "senders" | "keys" | "transactions" | "webhook";

const sections: { id: Section; label: string; title: string; intro: string }[] = [
  {
    id: "devices",
    label: "Devices",
    title: "Phones that read payments.",
    intro: "Pair the phone that receives your payment SMS. Each device has its own secret and can be revoked.",
  },
  {
    id: "senders",
    label: "Allowed senders",
    title: "The senders you trust.",
    intro: "Only these senders can send payment messages to Paylix. Everything else stays on the phone.",
  },
  {
    id: "keys",
    label: "API keys",
    title: "Keys for your store.",
    intro: "Call the verify API from your checkout. Keys are shown once, stored as hashes, and revocable.",
  },
  {
    id: "transactions",
    label: "Transactions",
    title: "The payment ledger.",
    intro: "Parsed payment messages appear here. A claimed order is listed beside the TrxID it took.",
  },
  {
    id: "webhook",
    label: "Webhook",
    title: "Tell your system when it matches.",
    intro: "Paylix signs every delivery. The secret is shown once and can be rotated at any time.",
  },
];

export function Dashboard() {
  const [merchant, setMerchant] = useState<Merchant | null>(null);
  const [error, setError] = useState("");
  const [section, setSection] = useState<Section>("devices");
  const router = useRouter();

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

  return (
    <div className="dashboard-page">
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
      <div className="shell dashboard-layout">
        <nav className="dashboard-nav" aria-label="Dashboard">
          {sections.map((item) => (
            <button
              key={item.id}
              type="button"
              aria-current={section === item.id ? "page" : undefined}
              onClick={() => setSection(item.id)}
            >
              {item.label}
            </button>
          ))}
          <Link className="text-button" href="/" style={{ paddingLeft: 16 }}>
            Public site
          </Link>
        </nav>
        <div className="dashboard-main">
          <div className="dashboard-tabs-mobile" aria-label="Dashboard sections">
            {sections.map((item) => (
              <button
                key={item.id}
                type="button"
                aria-current={section === item.id ? "page" : undefined}
                onClick={() => setSection(item.id)}
              >
                {item.label}
              </button>
            ))}
          </div>
          <div className="dashboard-heading">
            <div>
              <h1>{active.title}</h1>
              <p>{active.intro}</p>
            </div>
          </div>
          <div className="dashboard-section">
            {section === "devices" ? <DevicesPanel /> : null}
            {section === "senders" ? <SendersPanel /> : null}
            {section === "keys" ? <KeysPanel /> : null}
            {section === "transactions" ? <TransactionsPanel /> : null}
            {section === "webhook" ? <WebhookPanel /> : null}
          </div>
        </div>
      </div>
    </div>
  );
}
