"use client";

import { useMemo, useState } from "react";

import { formatDate, providerName } from "@/lib/format";
import type { AuditLog } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import {
  EmptyState,
  ErrorLine,
  FilterBar,
  FilterChip,
  Input,
  Loading,
  Notice,
  Panel,
  Table,
} from "@/components/ui/Primitives";

type Scope = "all" | "devices" | "senders" | "security";

/**
 * The full change log for this account.
 *
 * Every row is written by the server, not by the browser: a device write records
 * the phone as the actor, a dashboard write records the person, and neither can
 * be edited or deleted from here. The filters are a view over the same list, not
 * separate queries, so nothing can hide between them.
 */
export function ConfigHistoryPanel() {
  const history = useApi<{ audit_logs: AuditLog[] }>("/v1/audit-logs?limit=100", "Could not load the history.");
  const [scope, setScope] = useState<Scope>("all");
  const [query, setQuery] = useState("");

  // A stable identity for the list, so the filter below only recomputes when the
  // data actually changes rather than on every render.
  const entries = useMemo(() => history.data?.audit_logs ?? [], [history.data]);

  const filtered = useMemo(() => {
    const needle = query.trim().toLowerCase();
    return entries.filter((entry) => {
      if (!inScope(entry, scope)) return false;
      if (!needle) return true;
      return (
        entry.action.toLowerCase().includes(needle) ||
        entry.subject_type.toLowerCase().includes(needle) ||
        describeSubject(entry).toLowerCase().includes(needle)
      );
    });
  }, [entries, scope, query]);

  const counts = {
    all: entries.length,
    devices: entries.filter((entry) => inScope(entry, "devices")).length,
    senders: entries.filter((entry) => inScope(entry, "senders")).length,
    security: entries.filter((entry) => inScope(entry, "security")).length,
  };

  return (
    <div className="stack">
      <Notice>
        The server writes this log. Rows cannot be edited or removed from the dashboard, so it is the record of what
        happened rather than a summary of it. The newest 100 entries are shown.
      </Notice>

      <Panel
        title="Configuration history"
        description="Every change to a phone, a trusted sender, a key, a webhook or the team."
        actions={
          <FilterBar>
            <FilterChip active={scope === "all"} onClick={() => setScope("all")}>
              Everything {counts.all}
            </FilterChip>
            <FilterChip active={scope === "devices"} onClick={() => setScope("devices")}>
              Phones {counts.devices}
            </FilterChip>
            <FilterChip active={scope === "senders"} onClick={() => setScope("senders")}>
              Senders {counts.senders}
            </FilterChip>
            <FilterChip active={scope === "security"} onClick={() => setScope("security")}>
              Security {counts.security}
            </FilterChip>
          </FilterBar>
        }
      >
        <div className="inline-form">
          <label className="field-group">
            <span className="field-label">Search</span>
            <Input
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder="Action, subject or sender"
              maxLength={80}
            />
          </label>
        </div>

        <ErrorLine message={history.error} />
        {!history.data ? (
          <Loading label="Loading the history" />
        ) : filtered.length === 0 ? (
          <EmptyState title={entries.length === 0 ? "Nothing has changed yet." : "No entry matches that."}>
            {entries.length === 0
              ? "Pairing a phone, changing a trusted sender or rotating a webhook secret all appear here."
              : "Clear the search or pick another filter."}
          </EmptyState>
        ) : (
          <Table label="Configuration history">
            <thead>
              <tr>
                <th scope="col">When</th>
                <th scope="col">What</th>
                <th scope="col">Subject</th>
                <th scope="col">Who</th>
              </tr>
            </thead>
            <tbody>
              {filtered.map((entry) => (
                <tr key={entry.id}>
                  <td>{formatDate(entry.created_at)}</td>
                  <td>
                    <strong>{actionLabel(entry.action)}</strong>
                    <p className="data-meta mono">{entry.action}</p>
                  </td>
                  <td>
                    {describeSubject(entry) || entry.subject_type}
                    {entry.detail && typeof entry.detail.role === "string" ? (
                      <p className="data-meta">role {String(entry.detail.role)}</p>
                    ) : null}
                  </td>
                  <td>
                    {entry.actor_type === "device" ? "From the phone" : entry.actor_type === "user" ? "From the dashboard" : entry.actor_type}
                  </td>
                </tr>
              ))}
            </tbody>
          </Table>
        )}
      </Panel>
    </div>
  );
}

function inScope(entry: AuditLog, scope: Scope): boolean {
  if (scope === "all") return true;
  if (scope === "devices") return entry.subject_type === "device";
  if (scope === "senders") return entry.subject_type === "trusted_sender";
  // Security is everything that can lock a person or a machine out.
  return ["session", "api_key", "webhook", "merchant", "merchant_member", "member_invite", "totp_credential"].includes(
    entry.subject_type,
  );
}

function describeSubject(entry: AuditLog): string {
  const detail = entry.detail ?? {};
  const parts: string[] = [];
  if (typeof detail.sender_id === "string") parts.push(detail.sender_id);
  if (typeof detail.provider === "string") parts.push(providerName(detail.provider));
  if (typeof detail.email === "string") parts.push(detail.email);
  if (typeof detail.name === "string") parts.push(detail.name);
  return parts.join(" · ");
}

/** Plain words for the action codes, so the log reads like a sentence. */
function actionLabel(action: string): string {
  switch (action) {
    case "trusted_sender.added":
      return "Sender trusted";
    case "trusted_sender.updated":
      return "Sender updated";
    case "trusted_sender.removed":
      return "Sender removed";
    case "trusted_sender.enabled":
      return "Sender resumed";
    case "trusted_sender.disabled":
      return "Sender paused";
    case "trusted_sender.disabled_unlisted":
      return "Unlisted senders paused";
    case "device.paired":
      return "Phone paired";
    case "device.paused":
      return "Phone paused";
    case "device.resumed":
      return "Phone resumed";
    case "device.revoked":
      return "Phone revoked";
    case "device.heartbeat":
      return "Phone heartbeat";
    case "auth.password_changed":
      return "Password changed";
    case "auth.two_factor_enabled":
      return "Two-factor turned on";
    case "auth.two_factor_disabled":
      return "Two-factor turned off";
    case "auth.session_revoked":
      return "Session signed out";
    case "auth.sessions_revoked":
      return "Other sessions signed out";
    case "team.invited":
      return "Team member invited";
    case "team.joined":
      return "Team member joined";
    case "team.role_changed":
      return "Team role changed";
    case "team.member_removed":
      return "Team member removed";
    case "team.invite_revoked":
      return "Invitation revoked";
    case "api_key.created":
      return "API key created";
    case "api_key.revoked":
      return "API key revoked";
    case "webhook.saved":
      return "Webhook saved";
    case "webhook.rotated":
      return "Webhook secret rotated";
    case "webhook.test_queued":
      return "Test event queued";
    case "webhook.delivery_replayed":
      return "Delivery replayed";
    case "merchant.profile_updated":
      return "Profile updated";
    case "order.review.approve":
      return "Payment approved";
    case "order.review.reject":
      return "Payment rejected";
    default:
      return action;
  }
}
