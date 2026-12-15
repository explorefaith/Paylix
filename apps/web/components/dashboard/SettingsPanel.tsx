"use client";

import { ChangeEvent, FormEvent, useState } from "react";
import { api } from "@/lib/api";
import { formatDate, formatSince } from "@/lib/format";
import type { MerchantProfile, SessionSummary, TwoFactorState } from "@/lib/types";
import { useApi } from "@/lib/useApi";
import {
  Badge,
  Button,
  CopyButton,
  Dialog,
  EmptyState,
  ErrorLine,
  Field,
  Input,
  KeyValueList,
  Loading,
  Notice,
  Panel,
  Select,
  StatTile,
  Tab,
  Table,
  Tabs,
  Toast,
} from "@/components/ui/Primitives";

type TabID = "profile" | "password" | "two-factor" | "sessions" | "alerts" | "risk";

const genders = ["male", "female", "other", "prefer_not_to_say"];
const businessTypes = ["sole_proprietorship", "partnership", "limited_company", "freelancer", "other"];
const legalDocTypes = ["trade_license", "nid", "passport", "company_registration", "tax_certificate", "other"];

function roleLabel(role: string) {
  return role ? role.replace(/^\w/, (c) => c.toUpperCase()) : "Owner";
}

function pretty(value: string) {
  return value.replace(/_/g, " ").replace(/^\w/, (character) => character.toUpperCase());
}

/** Account security: the signup profile, the password, two-factor and sessions. */
export function SettingsPanel({ role }: { role: string }) {
  const [tab, setTab] = useState<TabID>("profile");
  const canEditProfile = role === "owner" || role === "admin";
  // The posture line reads the same endpoints the sections do, and useApi
  // caches them, so this is one fetch for the whole page rather than one per
  // card.
  const twoFactor = useApi<TwoFactorState>("/v1/merchant/2fa", "Could not load two-factor settings.");
  const sessions = useApi<{ sessions: SessionSummary[] }>("/v1/merchant/sessions", "Could not load your sessions.");
  const liveSessions = (sessions.data?.sessions ?? []).filter((session) => !session.current).length;

  return (
    <div className="stack">
      <div className="stat-grid">
        <StatTile label="Your role" value={roleLabel(role)} note="What you are allowed to change" />
        <StatTile
          label="Two-factor"
          value={twoFactor.data?.enabled ? "On" : "Off"}
          note={
            twoFactor.data?.enabled
              ? `${twoFactor.data.recovery_codes_remaining} recovery code(s) left`
              : "A password alone signs you in"
          }
          tone={twoFactor.data?.enabled ? "verified" : "review"}
        />
        <StatTile
          label="Other sessions"
          value={liveSessions}
          note={liveSessions === 0 ? "Only this browser is signed in" : "Browsers signed in beside this one"}
          tone={liveSessions === 0 ? "verified" : "pending"}
        />
        <StatTile
          label="Profile"
          value={canEditProfile ? "Editable" : "Read only"}
          note="Your role decides this"
          tone={canEditProfile ? "verified" : "neutral"}
        />
      </div>

      <Tabs label="Account settings">
        <Tab active={tab === "profile"} onClick={() => setTab("profile")}>
          Profile
        </Tab>
        <Tab active={tab === "password"} onClick={() => setTab("password")}>
          Password
        </Tab>
        <Tab active={tab === "two-factor"} onClick={() => setTab("two-factor")}>
          Two-factor
        </Tab>
        <Tab active={tab === "sessions"} onClick={() => setTab("sessions")}>
          Sessions
        </Tab>
        <Tab active={tab === "alerts"} onClick={() => setTab("alerts")}>
          Alerts
        </Tab>
        <Tab active={tab === "risk"} onClick={() => setTab("risk")}>
          Risk thresholds
        </Tab>
      </Tabs>

      {tab === "profile" ? <ProfileSection canEdit={canEditProfile} /> : null}
      {tab === "password" ? <PasswordSection /> : null}
      {tab === "two-factor" ? <TwoFactorSection /> : null}
      {tab === "sessions" ? <SessionsSection /> : null}
      {tab === "alerts" ? <AlertsSection canEdit={canEditProfile} /> : null}
      {tab === "risk" ? <RiskSection canEdit={canEditProfile} /> : null}
    </div>
  );
}

/** Email alerts for the events a seller needs to act on. */
function AlertsSection({ canEdit }: { canEdit: boolean }) {
  const { data, error, setError, reload } = useApi<{ alert_emails: boolean }>(
    "/v1/merchant/alerts",
    "Could not load alert settings.",
  );
  const [busy, setBusy] = useState(false);
  const [toast, setToast] = useState("");

  if (!data) {
    return error ? <ErrorLine message={error} /> : <Loading label="Loading alert settings" />;
  }

  async function toggle() {
    if (!data) return;
    setBusy(true);
    setError("");
    try {
      await api("/v1/merchant/alerts", { method: "PUT", body: { enabled: !data.alert_emails } });
      setToast(data.alert_emails ? "Alert emails are off." : "Alert emails are on.");
      reload();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not save the alert setting.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <Panel
      title="Email alerts"
      description="SwipPay mails the account address when something needs a look. Each event is sent once."
    >
      <KeyValueList
        items={[
          {
            label: "Alert emails",
            value: data.alert_emails ? <Badge tone="verified">On</Badge> : <Badge tone="neutral">Off</Badge>,
          },
          { label: "Sent when", value: "A payment goes to review, a fraud event opens, or a phone stops syncing for 15 minutes" },
        ]}
      />
      {!canEdit ? <Notice>Your role can read this setting but not change it.</Notice> : null}
      {canEdit ? (
        <div className="actions-row">
          <Button variant="secondary" onClick={toggle} disabled={busy}>
            {busy ? "Saving..." : data.alert_emails ? "Turn alert emails off" : "Turn alert emails on"}
          </Button>
        </div>
      ) : null}
      <ErrorLine message={error} />
      {toast ? <Toast message={toast} tone="success" /> : null}
    </Panel>
  );
}

function ProfileSection({ canEdit }: { canEdit: boolean }) {
  const { data, error, setError } = useApi<{ merchant: MerchantProfile; role: string }>(
    "/v1/merchant/profile",
    "Could not load your profile.",
  );

  if (!data) {
    return error ? <ErrorLine message={error} /> : <Loading label="Loading your profile" />;
  }

  return <ProfileForm initial={data.merchant} canEdit={canEdit} error={error} onError={setError} />;
}

function ProfileForm({
  initial,
  canEdit,
  error,
  onError,
}: {
  initial: MerchantProfile;
  canEdit: boolean;
  error: string;
  onError: (message: string) => void;
}) {
  const [form, setForm] = useState({
    full_name: initial.full_name ?? "",
    username: initial.username ?? "",
    dob: initial.dob ? initial.dob.slice(0, 10) : "",
    gender: initial.gender ?? "",
    business_type: initial.business_type ?? "",
    business_name: initial.business_name ?? "",
    shop_logo: initial.shop_logo ?? "",
    whatsapp_number: initial.whatsapp_number ?? "",
    phone_number: initial.phone_number ?? "",
    country: initial.country ?? "",
    city: initial.city ?? "",
    address: initial.address ?? "",
    website: initial.website ?? "",
    tax_id: initial.tax_id ?? "",
    legal_document_name: initial.legal_document_name ?? "",
    legal_document_type: initial.legal_document_type ?? "",
  });
  const [busy, setBusy] = useState(false);
  const [toast, setToast] = useState("");

  function set(field: keyof typeof form, value: string) {
    setForm((previous) => ({ ...previous, [field]: value }));
  }

  // The logo is kept as a small data URL so the checkout and receipt can show it
  // without a separate file host. Same rules as the server: PNG, JPEG or WebP,
  // up to 300 KB.
  function chooseLogo(event: ChangeEvent<HTMLInputElement>) {
    const input = event.target;
    const file = input.files?.[0];
    if (!file) return;
    onError("");
    if (!["image/png", "image/jpeg", "image/webp"].includes(file.type)) {
      onError("Shop logo must be a PNG, JPEG or WebP image.");
      input.value = "";
      return;
    }
    if (file.size > 300 * 1024) {
      onError("Shop logo is too large; use an image up to 300 KB.");
      input.value = "";
      return;
    }
    const reader = new FileReader();
    reader.onload = () => {
      if (typeof reader.result === "string") set("shop_logo", reader.result);
    };
    reader.onerror = () => onError("Could not read the logo file. Try another image.");
    reader.readAsDataURL(file);
    input.value = "";
  }

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    onError("");
    try {
      await api("/v1/merchant/profile", { method: "PUT", body: form });
      setToast("Profile saved.");
    } catch (cause) {
      onError(cause instanceof Error ? cause.message : "Could not save the profile.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <Panel
      title="Business profile"
      description="The same details signup collects. Your email is the sign-in identity and is not edited here."
    >
      {!canEdit ? (
        <Notice>Your role can read the profile but not change it. An owner or admin can edit these fields.</Notice>
      ) : null}
      <form className="stack" onSubmit={save}>
        <fieldset disabled={!canEdit} style={{ border: 0, padding: 0, margin: 0 }}>
          <div className="field-row">
            <Field label="Full name">
              <Input value={form.full_name} onChange={(event) => set("full_name", event.target.value)} maxLength={120} />
            </Field>
            <Field label="Username" hint="3-30 letters, numbers, dots, underscores or hyphens.">
              <Input
                value={form.username}
                onChange={(event) => set("username", event.target.value)}
                maxLength={30}
                autoComplete="username"
              />
            </Field>
          </div>
          <div className="field-row">
            <Field label="Shop name" hint="Shown at the top of the checkout window and on the invoice.">
              <Input
                value={form.business_name}
                onChange={(event) => set("business_name", event.target.value)}
                maxLength={160}
              />
            </Field>
            <Field label="Business type">
              <Select value={form.business_type} onChange={(event) => set("business_type", event.target.value)}>
                <option value="">Not set</option>
                {businessTypes.map((value) => (
                  <option key={value} value={value}>
                    {pretty(value)}
                  </option>
                ))}
              </Select>
            </Field>
          </div>
          <Field label="Shop logo" hint="PNG, JPEG or WebP, up to 300 KB. Shown on the checkout window and invoice.">
            <div className="shop-logo-field">
              {form.shop_logo ? (
                // eslint-disable-next-line @next/next/no-img-element
                <img src={form.shop_logo} alt="Shop logo preview" className="shop-logo-preview" />
              ) : (
                <span className="shop-logo-placeholder" aria-hidden="true">
                  {(form.business_name || form.full_name || "S").trim().charAt(0).toUpperCase()}
                </span>
              )}
              <div className="shop-logo-actions">
                <input
                  id="shop-logo-upload"
                  type="file"
                  accept="image/png,image/jpeg,image/webp"
                  onChange={chooseLogo}
                />
                {form.shop_logo ? (
                  <Button variant="quiet" size="sm" type="button" onClick={() => set("shop_logo", "")}>
                    Remove logo
                  </Button>
                ) : null}
              </div>
            </div>
          </Field>
          <div className="field-row">
            <Field label="Date of birth">
              <Input type="date" value={form.dob} onChange={(event) => set("dob", event.target.value)} />
            </Field>
            <Field label="Gender">
              <Select value={form.gender} onChange={(event) => set("gender", event.target.value)}>
                <option value="">Not set</option>
                {genders.map((value) => (
                  <option key={value} value={value}>
                    {pretty(value)}
                  </option>
                ))}
              </Select>
            </Field>
          </div>
          <div className="field-row">
            <Field label="Phone number" hint="Digits with optional spaces, dashes or brackets.">
              <Input
                value={form.phone_number}
                onChange={(event) => set("phone_number", event.target.value)}
                maxLength={20}
                autoComplete="tel"
              />
            </Field>
            <Field label="WhatsApp number">
              <Input
                value={form.whatsapp_number}
                onChange={(event) => set("whatsapp_number", event.target.value)}
                maxLength={20}
              />
            </Field>
          </div>
          <div className="field-row">
            <Field label="Country">
              <Input value={form.country} onChange={(event) => set("country", event.target.value)} maxLength={60} />
            </Field>
            <Field label="City">
              <Input value={form.city} onChange={(event) => set("city", event.target.value)} maxLength={80} />
            </Field>
          </div>
          <Field label="Address">
            <Input value={form.address} onChange={(event) => set("address", event.target.value)} maxLength={300} />
          </Field>
          <div className="field-row">
            <Field label="Website">
              <Input value={form.website} onChange={(event) => set("website", event.target.value)} maxLength={200} />
            </Field>
            <Field label="Tax ID">
              <Input value={form.tax_id} onChange={(event) => set("tax_id", event.target.value)} maxLength={60} />
            </Field>
          </div>
          <div className="field-row">
            <Field label="Legal document name">
              <Input
                value={form.legal_document_name}
                onChange={(event) => set("legal_document_name", event.target.value)}
                maxLength={200}
              />
            </Field>
            <Field label="Legal document type">
              <Select
                value={form.legal_document_type}
                onChange={(event) => set("legal_document_type", event.target.value)}
              >
                <option value="">Not set</option>
                {legalDocTypes.map((value) => (
                  <option key={value} value={value}>
                    {pretty(value)}
                  </option>
                ))}
              </Select>
            </Field>
          </div>
        </fieldset>

        <ErrorLine message={error} />
        {canEdit ? (
          <div className="actions-row">
            <Button type="submit" disabled={busy}>
              {busy ? "Saving..." : "Save profile"}
            </Button>
          </div>
        ) : null}
      </form>
      {toast ? <Toast message={toast} tone="success" /> : null}
    </Panel>
  );
}

function PasswordSection() {
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [confirm, setConfirm] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [toast, setToast] = useState("");

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    if (next !== confirm) {
      setError("The two new passwords do not match.");
      return;
    }
    setBusy(true);
    try {
      const result = await api<{ sessions_revoked: number }>("/v1/merchant/password", {
        method: "POST",
        body: { current_password: current, new_password: next },
      });
      setCurrent("");
      setNext("");
      setConfirm("");
      setToast(
        result.sessions_revoked === 0
          ? "Password changed."
          : `Password changed and ${result.sessions_revoked} other session${
              result.sessions_revoked === 1 ? "" : "s"
            } signed out.`,
      );
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not change the password.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <Panel
      title="Change password"
      description="The current password is required, and every other session is signed out so a stolen one cannot outlive it."
    >
      <form className="stack" onSubmit={submit}>
        <Field label="Current password">
          <Input
            type="password"
            value={current}
            onChange={(event) => setCurrent(event.target.value)}
            autoComplete="current-password"
            required
          />
        </Field>
        <div className="field-row">
          <Field label="New password" hint="At least 12 characters.">
            <Input
              type="password"
              value={next}
              onChange={(event) => setNext(event.target.value)}
              autoComplete="new-password"
              minLength={12}
              required
            />
          </Field>
          <Field label="Repeat the new password">
            <Input
              type="password"
              value={confirm}
              onChange={(event) => setConfirm(event.target.value)}
              autoComplete="new-password"
              minLength={12}
              required
            />
          </Field>
        </div>
        <ErrorLine message={error} />
        <div className="actions-row">
          <Button type="submit" disabled={busy}>
            {busy ? "Changing..." : "Change password"}
          </Button>
        </div>
      </form>
      {toast ? <Toast message={toast} tone="success" /> : null}
    </Panel>
  );
}

function TwoFactorSection() {
  const { data, error, setError, reload } = useApi<TwoFactorState>(
    "/v1/merchant/2fa",
    "Could not load two-factor settings.",
  );
  const [enrolment, setEnrolment] = useState<{ secret: string; uri: string } | null>(null);
  const [recoveryCodes, setRecoveryCodes] = useState<string[]>([]);
  const [code, setCode] = useState("");
  const [disableCode, setDisableCode] = useState("");
  const [busy, setBusy] = useState("");
  const [toast, setToast] = useState("");

  if (!data) {
    return error ? <ErrorLine message={error} /> : <Loading label="Loading two-factor settings" />;
  }

  async function startSetup() {
    setBusy("setup");
    setError("");
    setRecoveryCodes([]);
    try {
      const result = await api<{ secret: string; provisioning_uri: string }>("/v1/merchant/2fa/setup", {
        method: "POST",
      });
      setEnrolment({ secret: result.secret, uri: result.provisioning_uri });
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not start two-factor setup.");
    } finally {
      setBusy("");
    }
  }

  async function confirm(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy("confirm");
    setError("");
    try {
      const result = await api<{ recovery_codes: string[] }>("/v1/merchant/2fa/confirm", {
        method: "POST",
        body: { code },
      });
      setRecoveryCodes(result.recovery_codes);
      setEnrolment(null);
      setCode("");
      setToast("Two-factor is on.");
      reload();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "That code was not accepted.");
    } finally {
      setBusy("");
    }
  }

  async function disable(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy("disable");
    setError("");
    try {
      await api("/v1/merchant/2fa/disable", { method: "POST", body: { code: disableCode } });
      setDisableCode("");
      setRecoveryCodes([]);
      setToast("Two-factor is off.");
      reload();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "That code was not accepted.");
    } finally {
      setBusy("");
    }
  }

  return (
    <div className="stack">
      <Panel
        title="Authenticator"
        description="A six-digit code from an authenticator app, on top of your password, at every sign-in."
      >
        <KeyValueList
          items={[
            {
              label: "Status",
              value: data.enabled ? <Badge tone="verified">On</Badge> : <Badge tone="neutral">Off</Badge>,
            },
            { label: "Recovery codes left", value: String(data.recovery_codes_remaining) },
            { label: "Enabled", value: data.confirmed_at ? formatDate(data.confirmed_at) : "—" },
          ]}
        />

        {recoveryCodes.length > 0 ? (
          <div className="secret-reveal">
            <p>
              <strong>Store these recovery codes somewhere safe.</strong> Each works once, and they are the
              only way in if you lose the authenticator. They will not be shown again.
            </p>
            <code style={{ whiteSpace: "pre-line" }}>{recoveryCodes.join("\n")}</code>
            <div className="actions-row">
              <CopyButton value={recoveryCodes.join("\n")} label="Copy codes" />
            </div>
          </div>
        ) : null}

        {!data.enabled && !enrolment ? (
          <div className="actions-row">
            <Button onClick={startSetup} disabled={busy === "setup"}>
              {busy === "setup" ? "Starting..." : "Set up two-factor"}
            </Button>
          </div>
        ) : null}

        {enrolment ? (
          <div className="stack-tight">
            <Notice>
              Add this secret to your authenticator app, then enter the six-digit code it shows. The secret is
              shown once.
            </Notice>
            <KeyValueList
              items={[
                { label: "Secret", value: <code className="mono">{enrolment.secret}</code> },
                { label: "Provisioning URI", value: <code className="mono">{enrolment.uri}</code> },
              ]}
            />
            <div className="actions-row">
              <CopyButton value={enrolment.secret} label="Copy secret" />
            </div>
            <form className="inline-form" onSubmit={confirm}>
              <Field label="Six-digit code">
                <Input
                  value={code}
                  onChange={(event) => setCode(event.target.value.replace(/\D/g, "").slice(0, 6))}
                  inputMode="numeric"
                  autoComplete="one-time-code"
                  placeholder="123456"
                  required
                />
              </Field>
              <Button type="submit" disabled={busy === "confirm" || code.length !== 6}>
                {busy === "confirm" ? "Checking..." : "Confirm and turn on"}
              </Button>
            </form>
          </div>
        ) : null}

        {data.enabled ? (
          <form className="inline-form" onSubmit={disable}>
            <Field label="Turn off with a code" hint="A live code or one unused recovery code.">
              <Input
                value={disableCode}
                onChange={(event) => setDisableCode(event.target.value.trim())}
                autoComplete="one-time-code"
                placeholder="123456"
                required
              />
            </Field>
            <Button variant="danger" type="submit" disabled={busy === "disable"}>
              {busy === "disable" ? "Turning off..." : "Turn off two-factor"}
            </Button>
          </form>
        ) : null}

        <ErrorLine message={error} />
      </Panel>
      {toast ? <Toast message={toast} tone="success" /> : null}
    </div>
  );
}

function SessionsSection() {
  const { data, error, setError, reload } = useApi<{ sessions: SessionSummary[] }>(
    "/v1/merchant/sessions",
    "Could not load your sessions.",
  );
  const [busy, setBusy] = useState("");
  const [confirming, setConfirming] = useState(false);
  const [toast, setToast] = useState("");

  if (!data) {
    return error ? <ErrorLine message={error} /> : <Loading label="Loading your sessions" />;
  }

  const others = data.sessions.filter((session) => !session.current);

  async function revoke(id: string) {
    setBusy(`revoke:${id}`);
    setError("");
    try {
      await api(`/v1/merchant/sessions/${id}`, { method: "DELETE" });
      setToast("That session was signed out.");
      reload();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not end the session.");
    } finally {
      setBusy("");
    }
  }

  async function revokeOthers() {
    setBusy("others");
    setError("");
    try {
      const result = await api<{ sessions_revoked: number }>("/v1/merchant/sessions/revoke-others", {
        method: "POST",
      });
      setConfirming(false);
      setToast(`${result.sessions_revoked} other session${result.sessions_revoked === 1 ? "" : "s"} signed out.`);
      reload();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not end the other sessions.");
    } finally {
      setBusy("");
    }
  }

  return (
    <Panel
      title="Where you are signed in"
      description="Every live session for this account. End one you do not recognise, or sign out everywhere else."
    >
      <ErrorLine message={error} />
      {data.sessions.length === 0 ? (
        <EmptyState title="No live sessions." />
      ) : (
        <Table label="Live sessions">
          <thead>
            <tr>
              <th scope="col">Where</th>
              <th scope="col">Role</th>
              <th scope="col">Address</th>
              <th scope="col">Last seen</th>
              <th scope="col">Expires</th>
              <th scope="col">Actions</th>
            </tr>
          </thead>
          <tbody>
            {data.sessions.map((session) => (
              <tr key={session.id}>
                <td>
                  <strong>{session.current ? "This session" : session.email}</strong>
                  <p className="data-meta">{session.user_agent || "Unknown browser"}</p>
                </td>
                <td>
                  <Badge tone="neutral">{pretty(session.role)}</Badge>
                </td>
                <td className="mono">{session.ip || "—"}</td>
                <td>{formatSince(session.last_seen_at ?? session.created_at)}</td>
                <td>{formatDate(session.expires_at)}</td>
                <td>
                  {session.current ? (
                    <span className="data-meta">In use</span>
                  ) : (
                    <Button
                      variant="quiet"
                      size="sm"
                      onClick={() => revoke(session.id)}
                      disabled={busy === `revoke:${session.id}`}
                    >
                      Sign out
                    </Button>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </Table>
      )}

      <div className="actions-row">
        <Button variant="secondary" onClick={() => setConfirming(true)} disabled={others.length === 0}>
          Sign out every other session
        </Button>
      </div>

      <Dialog
        open={confirming}
        title="Sign out everywhere else?"
        onClose={() => setConfirming(false)}
        actions={
          <>
            <Button variant="secondary" onClick={() => setConfirming(false)} disabled={busy !== ""}>
              Keep them
            </Button>
            <Button variant="danger" onClick={revokeOthers} disabled={busy !== ""}>
              {busy === "others" ? "Signing out..." : "Sign out the others"}
            </Button>
          </>
        }
      >
        <p>
          {others.length} other session{others.length === 1 ? "" : "s"} will need to sign in again. This session
          stays signed in.
        </p>
      </Dialog>

      {toast ? <Toast message={toast} tone="success" /> : null}
    </Panel>
  );
}
type RiskThresholdValues = { review_from: string; quarantine_from: string };

const reviewLevels = ["low", "medium", "elevated", "high"];
const quarantineLevels = ["medium", "elevated", "high", "critical"];
const levelOrder = ["low", "medium", "elevated", "high", "critical"];

function RiskSection({ canEdit }: { canEdit: boolean }) {
  const { data, error, setError, reload } = useApi<{ thresholds: RiskThresholdValues }>(
    "/v1/merchant/risk-thresholds",
    "Could not load risk thresholds.",
  );
  const [toast, setToast] = useState("");

  return (
    <Panel
      title="Risk thresholds"
      description="Choose which risk levels hold a payment for review and which are quarantined. The score for each payment does not change."
    >
      {!data ? (
        error ? <ErrorLine message={error} /> : <Loading label="Loading risk thresholds" />
      ) : (
        <RiskThresholdForm
          key={`${data.thresholds.review_from}|${data.thresholds.quarantine_from}`}
          initial={data.thresholds}
          canEdit={canEdit}
          onError={setError}
          onSaved={() => {
            setToast("Risk thresholds saved.");
            reload();
          }}
        />
      )}
      <ErrorLine message={error} />
      <Notice>
        Under the default settings, any suspicious signal sends a payment to review and a high risk (or worse) is
        quarantined. Raising the thresholds lets more low-risk payments verify automatically; lowering them reviews or
        holds more payments. Review is always lower than quarantine. Payments with no signal are always verified.
      </Notice>
      {toast ? <Toast message={toast} tone="success" /> : null}
    </Panel>
  );
}

function RiskThresholdForm({
  initial,
  canEdit,
  onError,
  onSaved,
}: {
  initial: RiskThresholdValues;
  canEdit: boolean;
  onError: (message: string) => void;
  onSaved: () => void;
}) {
  const [reviewFrom, setReviewFrom] = useState(initial.review_from || "low");
  const [quarantineFrom, setQuarantineFrom] = useState(initial.quarantine_from || "high");
  const [busy, setBusy] = useState(false);
  const valid = levelOrder.indexOf(quarantineFrom) > levelOrder.indexOf(reviewFrom);

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    onError("");
    try {
      await api<{ thresholds: RiskThresholdValues }>("/v1/merchant/risk-thresholds", {
        method: "PUT",
        body: { review_from: reviewFrom, quarantine_from: quarantineFrom },
      });
      onSaved();
    } catch (cause) {
      onError(cause instanceof Error ? cause.message : "Could not save the risk thresholds.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <form className="auth-form" onSubmit={save}>
      <Field label="Send to review from">
        <Select
          value={reviewFrom}
          onChange={(event) => setReviewFrom(event.target.value)}
          disabled={!canEdit || busy}
        >
          {reviewLevels.map((level) => (
            <option key={level} value={level}>
              {pretty(level)}
            </option>
          ))}
        </Select>
      </Field>
      <Field label="Quarantine from">
        <Select
          value={quarantineFrom}
          onChange={(event) => setQuarantineFrom(event.target.value)}
          disabled={!canEdit || busy}
        >
          {quarantineLevels.map((level) => (
            <option key={level} value={level}>
              {pretty(level)}
            </option>
          ))}
        </Select>
      </Field>
      {!valid ? <ErrorLine message="Quarantine must be a higher level than review." /> : null}
      {canEdit ? (
        <div className="actions-row">
          <Button type="submit" disabled={busy || !valid}>
            {busy ? "Saving..." : "Save thresholds"}
          </Button>
        </div>
      ) : (
        <Notice>Only an owner or admin can change risk thresholds.</Notice>
      )}
    </form>
  );
}
