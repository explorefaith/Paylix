"use client";

import { FormEvent, useState } from "react";
import { api } from "@/lib/api";
import { formatDate } from "@/lib/format";
import type { TeamMember, TeamSnapshot } from "@/lib/types";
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
  Loading,
  Notice,
  Panel,
  Select,
  Table,
  Toast,
} from "@/components/ui/Primitives";

const roleCopy: Record<string, string> = {
  owner: "Owner",
  admin: "Admin",
  operator: "Operator",
  viewer: "Viewer",
};

function roleLabel(role: string) {
  return roleCopy[role] ?? role;
}

function statusTone(status: string): "verified" | "pending" | "rejected" | "neutral" {
  switch (status) {
    case "active":
      return "verified";
    case "invited":
      return "pending";
    case "revoked":
      return "rejected";
    default:
      return "neutral";
  }
}

/**
 * The team: the owner, the accepted members and the pending one-time
 * invitations. Only an owner or an admin may invite, change a role or remove a
 * member; every role may read the team, and the server enforces the same rule.
 */
export function TeamPanel({ role }: { role: string }) {
  const { data, error, setError, reload } = useApi<TeamSnapshot>("/v1/team", "Could not load the team.");
  const canManage = role === "owner" || role === "admin";

  const [email, setEmail] = useState("");
  const [inviteRole, setInviteRole] = useState("viewer");
  const [busy, setBusy] = useState("");
  const [issued, setIssued] = useState<{ email: string; code: string; expiresAt: string } | null>(null);
  const [removing, setRemoving] = useState<TeamMember | null>(null);
  const [toast, setToast] = useState("");

  if (!data) {
    return error ? <ErrorLine message={error} /> : <Loading label="Loading the team" />;
  }

  async function invite(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy("invite");
    setError("");
    try {
      const result = await api<{ invite: { email: string; expires_at: string }; code: string }>(
        "/v1/team/invites",
        { method: "POST", body: { email, role: inviteRole } },
      );
      setIssued({ email: result.invite.email, code: result.code, expiresAt: result.invite.expires_at });
      setEmail("");
      reload();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not create the invitation.");
    } finally {
      setBusy("");
    }
  }

  async function changeRole(member: TeamMember, nextRole: string) {
    setBusy(`role:${member.id}`);
    setError("");
    try {
      await api(`/v1/team/members/${member.id}/role`, { method: "POST", body: { role: nextRole } });
      setToast(`${member.email} is now ${roleLabel(nextRole).toLowerCase()}.`);
      reload();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not change the role.");
    } finally {
      setBusy("");
    }
  }

  async function remove() {
    if (!removing) return;
    setBusy(`remove:${removing.id}`);
    setError("");
    try {
      await api(`/v1/team/members/${removing.id}`, { method: "DELETE" });
      setToast(`${removing.email} was removed and their sessions ended.`);
      setRemoving(null);
      reload();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not remove the member.");
    } finally {
      setBusy("");
    }
  }

  async function revokeInvite(id: string, invitedEmail: string) {
    setBusy(`revoke:${id}`);
    setError("");
    try {
      await api(`/v1/team/invites/${id}`, { method: "DELETE" });
      setToast(`The invitation for ${invitedEmail} was revoked.`);
      reload();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not revoke the invitation.");
    } finally {
      setBusy("");
    }
  }

  const pending = data.invites.filter((invite) => !invite.accepted_at && !invite.revoked_at);

  return (
    <div className="stack">
      <ErrorLine message={error} />

      <Panel
        title="Invite someone"
        description="There is no mailer, so SwipPay mints a one-time code you pass to them yourself. It lasts seven days and works once."
      >
        {canManage ? (
          <form className="inline-form" onSubmit={invite}>
            <Field label="Email address">
              <Input
                type="email"
                value={email}
                onChange={(event) => setEmail(event.target.value)}
                placeholder="colleague@example.com"
                autoComplete="email"
                required
              />
            </Field>
            <Field label="Role">
              <Select
                value={inviteRole}
                onChange={(event) => setInviteRole(event.target.value)}
                aria-label="Role for the invitation"
              >
                {data.roles.map((value) => (
                  <option key={value} value={value}>
                    {roleLabel(value)}
                  </option>
                ))}
              </Select>
            </Field>
            <Button type="submit" disabled={busy === "invite"}>
              {busy === "invite" ? "Creating..." : "Create invitation"}
            </Button>
          </form>
        ) : (
          <Notice>Only the owner and admins can invite people. You can still see who is on the team.</Notice>
        )}

        {issued ? (
          <div className="secret-reveal">
            <p>
              <strong>Pass this code to {issued.email}.</strong> It is shown once and expires{" "}
              {formatDate(issued.expiresAt)}.
            </p>
            <code>{issued.code}</code>
            <div className="actions-row">
              <CopyButton value={issued.code} label="Copy code" />
              <Button variant="quiet" size="sm" onClick={() => setIssued(null)}>
                Done
              </Button>
            </div>
          </div>
        ) : null}
      </Panel>

      <Panel title="Members" description="Everyone who can sign in to this workspace.">
        <Table label="Team members">
          <thead>
            <tr>
              <th scope="col">Member</th>
              <th scope="col">Role</th>
              <th scope="col">Status</th>
              <th scope="col">Last sign-in</th>
              <th scope="col">Actions</th>
            </tr>
          </thead>
          <tbody>
            <tr>
              <td>
                <strong>{data.owner.email}</strong>
                <p className="data-meta">The account that created the workspace.</p>
              </td>
              <td>
                <Badge tone="neutral">{roleLabel(data.owner.role)}</Badge>
              </td>
              <td>
                <Badge tone="verified">Active</Badge>
              </td>
              <td>{formatDate(data.owner.last_login_at)}</td>
              <td>
                <span className="data-meta">Cannot be removed</span>
              </td>
            </tr>
            {data.members.map((member) => (
              <tr key={member.id}>
                <td>
                  <strong>{member.email}</strong>
                </td>
                <td>
                  {canManage ? (
                    <Select
                      value={member.role}
                      onChange={(event) => changeRole(member, event.target.value)}
                      disabled={busy === `role:${member.id}`}
                      aria-label={`Role for ${member.email}`}
                    >
                      {data.roles.map((value) => (
                        <option key={value} value={value}>
                          {roleLabel(value)}
                        </option>
                      ))}
                    </Select>
                  ) : (
                    <Badge tone="neutral">{roleLabel(member.role)}</Badge>
                  )}
                </td>
                <td>
                  <Badge tone={statusTone(member.status)}>{member.status}</Badge>
                </td>
                <td>{formatDate(member.last_login_at)}</td>
                <td>
                  {canManage ? (
                    <Button variant="danger" size="sm" onClick={() => setRemoving(member)}>
                      Remove
                    </Button>
                  ) : (
                    <span className="data-meta">—</span>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </Table>
        {data.members.length === 0 ? (
          <p className="data-meta" style={{ marginTop: 12 }}>
            No teammates yet. Invite a colleague above; until they accept, they cannot sign in.
          </p>
        ) : null}
      </Panel>

      <Panel title="Pending invitations" description="Codes that have not been used yet.">
        {pending.length === 0 ? (
          <EmptyState title="No pending invitations." />
        ) : (
          <div className="data-list">
            {pending.map((invite) => (
              <div className="data-row" key={invite.id}>
                <div>
                  <strong>{invite.email}</strong>
                  <p className="data-meta">Invited {formatDate(invite.created_at)}</p>
                </div>
                <div className="data-meta">
                  <p>Role: {roleLabel(invite.role)}</p>
                  <p>Expires: {formatDate(invite.expires_at)}</p>
                </div>
                <div className="data-actions">
                  {canManage ? (
                    <Button
                      variant="quiet"
                      size="sm"
                      onClick={() => revokeInvite(invite.id, invite.email)}
                      disabled={busy === `revoke:${invite.id}`}
                    >
                      Revoke
                    </Button>
                  ) : (
                    <span className="data-meta">—</span>
                  )}
                </div>
              </div>
            ))}
          </div>
        )}
      </Panel>

      <Dialog
        open={removing !== null}
        title="Remove this member?"
        onClose={() => setRemoving(null)}
        actions={
          <>
            <Button variant="secondary" onClick={() => setRemoving(null)} disabled={busy !== ""}>
              Keep them
            </Button>
            <Button variant="danger" onClick={remove} disabled={busy !== ""}>
              {busy.startsWith("remove:") ? "Removing..." : "Remove the member"}
            </Button>
          </>
        }
      >
        <p>
          {removing?.email} will lose access straight away, and every session they have open ends with the
          membership.
        </p>
      </Dialog>

      {toast ? <Toast message={toast} tone="success" /> : null}
    </div>
  );
}