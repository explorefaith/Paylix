# SwipPay API

Base URL in local development: `http://localhost:8080`. The web app proxies the API at
`/backend` on its own origin.

All request and response bodies are JSON. Send `Content-Type: application/json` when a body is
present. Unknown JSON fields are rejected. JSON bodies are limited to 64 KiB.

Money is always an integer in **paisa**: 1 taka = 100 paisa. `125000` means ৳1,250.00.

## Errors

Errors use an HTTP status and one JSON field:

```json
{ "error": "a short explanation" }
```

| Status | Meaning |
|---|---|
| 400 | Malformed JSON, failed validation, or a rejected webhook URL |
| 401 | Missing or invalid session, API key, or device signature |
| 403 | CSRF failure or disallowed origin |
| 404 | Resource not found for this merchant |
| 409 | Duplicate resource, used pairing code, or reused nonce |
| 413 | Body too large |
| 422 | Sender not allowed, or a message that looked like an OTP or PIN |
| 429 | Rate limited |
| 500 | Internal failure; the detail is logged, not returned |

## Authentication types

### Web session

Register or log in to receive two cookies:

- `swippay_session`: session token, `HttpOnly`, `SameSite=Lax`, `Secure` outside local development.
- `swippay_csrf`: the CSRF token, readable by the dashboard.

Every authenticated dashboard request that is not `GET` must send the CSRF value in
`X-CSRF-Token`. The response also includes `csrf_token` from register, login, and me. CORS
allows only the origins in `swippay_CORS_ORIGINS`.

Sessions last `swippay_SESSION_TTL_HOURS` (168 hours by default). Logout deletes the session and
clears both cookies.

### Store API key

Send the key exactly as returned by `POST /v1/api-keys`:

```http
Authorization: Bearer plx_...
```

The full key is shown once. The server stores only its SHA-256 hash. A revoked or expired key
returns 401.

There are two kinds of key, and each is refused at the other one's endpoint with 403:

| Prefix | Type | Scope | May do |
|---|---|---|---|
| `plx_` | secret | `verify` | `POST /v1/verify` from your own server |
| `pk_` | publishable | `checkout` | `POST /v1/checkout/sessions` from a page a buyer can read |

A publishable key is not a secret: it is designed to sit in a shop's HTML. It cannot verify a
payment, read a setting, touch a device or revoke anything. A leaked page key is worth exactly one
thing — the ability to open a checkout window with an amount of the leaker's choosing — and that
amount is stored against the order and compared with the payment that actually arrived, so a
doctored amount fails instead of settling.

### Paired device signature

Every device request includes:

```http
X-Device-Id: <device uuid>
X-Timestamp: <unix seconds>
X-Nonce: <16-80 URL-safe characters, unique per device request>
X-Signature: <lowercase hex HMAC-SHA256>
```

The signed string is exactly:

```text
METHOD
PATH
TIMESTAMP
NONCE
SHA256_HEX_OF_RAW_BODY
```

`METHOD` is uppercase. `PATH` is the path only, without scheme, host or query. For a GET request
with no body, hash the empty byte string. Sign with the device secret from pairing.

Requests with a timestamp more than 5 minutes from server time are rejected. A nonce is stored
per device and can be used once. Reuse returns 409. Revoked devices return 401.

Example signing input for an empty body:

```text
POST
/v1/device/heartbeat
1733500000
07d5d4843c5f4f828fdfa14f5e5e0c2d
44136fa355b3678a1146ad16f7e8649e94fb4fc21fe77e8310c060f61caaff8a
```

The last value is `SHA256("{}")`. The heartbeat body must be exactly `{}`.

## Rate limits

Limits are in memory and reset when the API restarts.

| Action | Limit |
|---|---|
| Register | 5 per hour per IP |
| Login | 30 per 15 minutes per IP and 8 per 15 minutes per email |
| Create pairing code | 20 per 10 minutes per merchant |
| Pair device | 15 per 10 minutes per IP |
| Create API key | 10 per hour per merchant |
| Device message upload | 120 per minute per device |
| Trusted sender changes | 60 per minute per device |
| Store verify | 120 per minute per merchant |
| Order review | 60 per minute per merchant |

## Auth endpoints

### POST /v1/auth/register

```json
{ "email": "seller@example.com", "password": "at-least-12-characters" }
```

201:

```json
{
  "merchant": { "id": "uuid", "email": "seller@example.com", "created_at": "2026-12-09T12:00:00Z" },
  "csrf_token": "...",
  "role": "owner",
  "email_verified": false
}
```

409 if the email already exists. Passwords are 12 to 256 bytes and are hashed with Argon2id. A new
account is unverified: a soft verification mail is sent, and nothing is gated on it.

### POST /v1/auth/login

```json
{ "email": "seller@example.com", "password": "..." }
```

200, with the same response shape as register (including the current `email_verified`). Invalid
credentials return one generic 401. `code` carries a two-factor code when the account has confirmed
TOTP.

### POST /v1/auth/logout

Requires a session and `X-CSRF-Token`. Returns 204.

### GET /v1/auth/me

Requires a session. Returns:

```json
{
  "merchant": { "id": "uuid", "email": "seller@example.com", "created_at": "..." },
  "csrf_token": "...",
  "role": "owner",
  "email_verified": false,
  "user": { "email": "seller@example.com", "role": "owner", "owner": true, "member_id": "" }
}
```

### Account recovery

`POST /v1/auth/forgot-password`

```json
{ "email": "seller@example.com" }
```

200 with `{ "message": "If an account exists for that email, a reset link is on its way." }` for a
known account, an unknown one, a malformed address and a rate-limited one. The message is the same on
purpose: anything that varied would make this endpoint an account finder. Rate limits: 10 requests per
IP per hour, 3 per address per hour. The link is single-use and expires after an hour.

`POST /v1/auth/reset-password`

```json
{ "token": "...", "password": "at-least-12-characters" }
```

200 `{ "ok": true }`. The token is spent on success, every session for that principal is ended, and the
inbox is marked verified. 400 for a missing, spent or expired token, or a password that fails the
policy.

`POST /v1/auth/verify-email`

```json
{ "token": "..." }
```

200 `{ "ok": true, "email_verified": true }`, or 400 for a spent or expired token. A verification token
cannot be used at `/reset-password`: the token's purpose is checked when it is spent.

`POST /v1/auth/resend-verification`

Requires a session and `X-CSRF-Token`. 200 `{ "ok": true, "email_verified": false }` after sending a
fresh link (an older live one stops working), or `{ "ok": true, "email_verified": true }` when the inbox
is already proved. Rate limit: 3 per principal per hour.

## Dashboard endpoints

All of these require a web session. Mutating requests require `X-CSRF-Token`.

### GET /v1/devices

```json
{
  "devices": [
    {
      "id": "uuid",
      "name": "Shop phone",
      "platform": "android",
      "app_version": "0.3.0",
      "config_version": 3,
      "monitoring_enabled": true,
      "last_seen_at": "2026-12-09T12:00:00Z",
      "last_heartbeat_at": "2026-12-09T11:59:00Z",
      "revoked_at": null,
      "created_at": "2026-12-01T10:00:00Z",
      "trusted_sender_count": 3
    }
  ]
}
```

### POST /v1/devices/pairing

Creates a one-time 8-digit pairing code valid for 5 minutes.

201:

```json
{
  "pairing": {
    "code": "12345678",
    "uri": "swippay://pair?code=12345678",
    "expires_at": "2026-12-09T12:05:00Z"
  }
}
```

### DELETE /v1/devices/{id}

Revokes one device owned by the merchant. Returns 204.

### GET /v1/allowed-senders

Read-only. The site can no longer change the sender list; see `docs/monitoring.md`.

```json
{
  "trusted_senders": [
    {
      "id": "uuid",
      "provider": "bkash",
      "sender_id": "bKash",
      "status": "active",
      "source": "app_inbox",
      "provider_confidence": "catalog",
      "note": null,
      "device_id": "uuid",
      "device_name": "Shop phone",
      "last_seen_at": "2026-12-09T12:00:00Z",
      "message_count": 12,
      "created_at": "...",
      "updated_at": "..."
    }
  ],
  "allowed_senders": [
    { "id": "uuid", "provider": "bkash", "sender_id": "bKash", "created_at": "..." }
  ],
  "managed_by": "android_app"
}
```

`allowed_senders` is the read-only legacy list kept for one release.

`message_count` and `last_seen_at` are derived from the sender's `sms_evidence` rows rather than read
from the counters stored on the row: a counter has to be incremented on every path that stores a
message, so it drifts, and the evidence table is the record. They are what the dashboard's Trusted
senders page renders, and the page only opens a sender's history when the count is above zero. Both
fall back to `0` and `null` once retention has removed the evidence, which is the honest answer.

### POST /v1/allowed-senders

**403.** Sender configuration is managed from the SwipPay Android app; the refusal is audited.

```json
{ "error": "Sender configuration is managed from the SwipPay Android app. Open the app, choose SMS Configuration and set the trusted senders there." }
```

### DELETE /v1/allowed-senders/{id}

**403** with the same message. Use `DELETE /v1/device/trusted-senders/{id}` from the phone instead.

### GET /v1/api-keys

```json
{
  "api_keys": [
    {
      "id": "uuid",
      "name": "Main store",
      "prefix": "plx_AbCdEf",
      "scopes": ["verify"],
      "last_used_at": null,
      "created_at": "..."
    }
  ]
}
```

### POST /v1/api-keys

```json
{ "name": "Main store", "type": "secret" }
```

`type` is `secret` (the default, and what every key was before publishable keys existed) or
`publishable`. A secret key gets the `verify` scope; a publishable key gets `checkout` and nothing
else. An unknown type is a 400.

201:

```json
{
  "api_key": { "id": "uuid", "name": "Main store", "prefix": "plx_AbCdEf", "scopes": ["verify"], "...": "..." },
  "key": "plx_..."
}
```

The `key` value is shown only in this response. A publishable key's value starts with `pk_`.

### DELETE /v1/api-keys/{id}

Revokes a key owned by the merchant. Returns 204.

### GET /v1/transactions?limit=50&state=UNDER_REVIEW&provider=bkash

Returns up to 100 transactions, newest first. `state` filters by one of the nine payment states and
`provider` filters by `bkash`, `nagad` or `rocket`; an unknown value is a 400.

```json
{
  "transactions": [
    {
      "id": "uuid",
      "provider": "bkash",
      "trx_id": "FAKE12345A",
      "amount_paisa": 125000,
      "sender_number": "01700000000",
      "reference": "order-8",
      "occurred_at": "2026-12-09T12:00:00Z",
      "claimed_order_id": "order-8",
      "claimed_at": "2026-12-09T12:00:02Z",
      "refunded_paisa": 0,
      "state": "VERIFIED",
      "risk_score": 0,
      "risk_level": "none",
      "confidence": "observed",
      "fingerprint": "hex",
      "reviewed_at": null,
      "review_note": null,
      "review_verification_ref": null,
      "created_at": "..."
    }
  ]
}
```

Unparsed SMS never appear here.

### Multiple webhook endpoints

A merchant can keep up to 10 webhook endpoints. Each has its own name, URL, active switch, signing
secret and delivery log, and every active endpoint gets its own signed copy of an event. A merchant
with no endpoints gets none.

- `GET /v1/webhooks` — `{ "webhooks": [ { "id", "name", "url", "active", "created_at" } ] }`.
- `POST /v1/webhooks` — body `{ "name", "url", "active" }`; returns 201 with `{ "webhook", "secret" }`.
- `PUT /v1/webhooks/{id}` — body `{ "name", "url", "active" }`; returns `{ "webhook" }`.
- `DELETE /v1/webhooks/{id}` — removes the endpoint and its deliveries.
- `POST /v1/webhooks/{id}/rotate` — returns `{ "secret" }` once and invalidates the old secret for
  that endpoint.

A name is 1 to 80 characters. When `name` is empty it becomes `Default`. The old single-webhook
calls below keep working on the merchant's first endpoint. Deleting the first endpoint makes the
next remaining endpoint the legacy target; deleting every endpoint makes `GET /v1/webhook` return
`{ "webhook": null }`, and `PUT /v1/webhook` creates a new `Default` endpoint with a fresh secret.
Deleting an endpoint also deletes its delivery log. Webhook changes share a limit of 60 per hour
per merchant, and delivery replays share a limit of 60 per hour per merchant.

### GET /v1/webhook

Returns `{ "webhook": null }` if none is configured. Otherwise:

```json
{
  "webhook": {
    "id": "uuid",
    "url": "https://example.com/swippay",
    "active": true,
    "created_at": "..."
  }
}
```

The secret is never returned here.

### PUT /v1/webhook

```json
{ "url": "https://example.com/swippay", "active": true }
```

Creates or updates the merchant's first webhook endpoint. The signing secret is generated when the webhook is
first created and returned once:

```json
{
  "webhook": { "id": "uuid", "url": "https://example.com/swippay", "active": true, "created_at": "..." },
  "secret": "..."
}
```

`secret` is omitted on later updates. HTTPS is required. Private, loopback, link-local and
unspecified addresses are blocked, including after DNS resolution at delivery time. Redirects are
not followed. Ports other than 80 and 443 are rejected.

### POST /v1/webhook/rotate

Rotates the signing secret and returns it once:

```json
{ "secret": "..." }
```

## Monitoring, orders and fraud

All of these require a web session and CSRF on writes. Every read is scoped to the session's merchant
and every statistic comes from a real query. See `docs/monitoring.md` for the state machine and the
risk signals.

### GET /v1/dashboard/summary

```json
{
  "summary": {
    "total_transactions": 12, "verified_payments": 8, "pending_payments": 1, "rejected_transactions": 2,
    "suspicious_transactions": 1, "under_review": 1, "verified_amount_paisa": 1250000,
    "trusted_senders": 3, "trusted_senders_active": 3, "devices": 1, "devices_monitoring": 1,
    "open_fraud_events": 2, "restricted_identifiers": 1, "sms_evidence_total": 30,
    "sender_rejected_evidence": 4, "unparsed_evidence": 6, "verified_orders": 8,
    "rejected_order_count": 2, "pending_order_count": 1,
    "device_monitoring_status": "monitoring", "last_device_sync_at": "2026-12-09T12:00:00Z"
  }
}
```

`device_monitoring_status` is `no_device`, `monitoring_off`, `never_synced` or `monitoring`.

### GET /v1/transactions/{id}

The full detail for one transaction.

```json
{ "transaction": { "...": "..." }, "evidence": [ "..." ], "orders": [ "..." ], "fraud_events": [ "..." ], "refunds": [ "..." ] }
```

`transaction.refunded_paisa` is the sum of the manual refund records for this payment. A payment with a
non-zero value shows as refunded in the dashboard.

404 if the transaction is not this merchant's.

### Manual refund records

A refund record says the merchant paid the customer back. It does not move money and does not change
`transaction.state`. Only a verified payment can be recorded as refunded, and the total of its
records cannot be more than the payment amount.

#### POST /v1/transactions/{id}/refunds

Requires an owner or admin session and CSRF. An operator can review payments but cannot record a refund. Rate limited to 60 records per hour per merchant.

```json
{ "amount_paisa": 125000, "reason": "Customer returned the item", "reference": "REF-1" }
```

`reference` and `reason` are required. 201 returns `{ "refund": { "id", "transaction_id", "amount_paisa", "reason", "reference", "actor_type", "actor_id", "created_at" } }`. The action is
audited as `refund.recorded`. A fully refunded TrxID cannot settle another order; a verify for a new
order answers `already_used`.

#### GET /v1/transactions/{id}/refunds

Returns `{ "refunds": [ ... ] }`, newest first. Any signed-in role may read it.

### GET /v1/evidence?parse_status=rejected&state=SENDER_REJECTED&limit=50

What each message claimed, including rejected senders and unreadable text. `parse_status` is
`parsed`, `unparsed` or `rejected`.

```json
{ "evidence": [ { "id": "uuid", "provider": "bkash", "sender_address": "01779469204", "trx_id": null, "amount_paisa": null, "parse_status": "rejected", "rejection_reason": "The sender address is not in the trusted sender list.", "sender_trusted": false, "address_provider_match": false, "risk_level": "critical", "confidence": "observed", "state": "SENDER_REJECTED", "fingerprint": null, "config_version": 3, "device_signature_verified": true, "...": "..." } ] }
```

### GET /v1/orders?state=UNDER_REVIEW&limit=50

```json
{ "orders": [ { "order_id": "order-8", "expected_amount_paisa": 125000, "reference": "order-8", "state": "UNDER_REVIEW", "matched_transaction_id": "uuid", "risk_score": 40, "risk_level": "elevated", "reviewed_at": null, "review_note": null, "review_verification_ref": null, "first_seen_at": "...", "updated_at": "..." } ] }
```

### POST /v1/orders/{id}/review

The **only** path from `UNDER_REVIEW` to `VERIFIED`.

```json
{ "decision": "approve", "note": "confirmed on the provider statement", "verification_reference": "stmt-2026-12-13-001" }
```

`decision` is `approve` or `reject`. An `approve` **must** carry a `verification_reference` of at
least four characters; without it the call is a 400. Returns `{ "order": { ... } }`, audited as
`order.review.<STATE>`. 404 for an unknown order, 400 for an invalid decision, an unknown JSON field
or malformed JSON.

### GET /v1/fraud/events?kind=untrusted_sender&state=open&limit=50

`kind` is one of `untrusted_sender`, `duplicate_transaction`, `cross_merchant_reuse`,
`invalid_format`, `amount_mismatch`, `repeated_suspicious`, `device_integrity`,
`unusual_pattern`, `restricted_identifier`. `state` is `open`, `resolved` or `dismissed`.

Events raised before the reference check was removed still carry `kind: "invalid_reference"`, so a
filter on it returns that history; nothing raises it any more.

```json
{ "fraud_events": [ { "id": "uuid", "kind": "untrusted_sender", "severity": "critical", "risk_score": 60, "confidence": "observed", "transaction_id": null, "evidence_id": "uuid", "order_id": null, "provider": "bkash", "identifier_masked": "0177*****04", "detail": { "reason": "..." }, "state": "open", "created_at": "...", "resolved_at": null, "resolution_note": null, "resolution_actor": null } ] }
```

### POST /v1/fraud/events/{id}/resolve

```json
{ "state": "resolved", "note": "customer explained it" }
```

`state` is `resolved` or `dismissed`. Returns `{ "fraud_event": { ... } }` and is audited.

### GET /v1/fraud/restricted?include_lifted=true&limit=50

Restricted payers, shown only as a masked value. Only a `value_hash` and the masked form are stored.

```json
{ "restricted_identifiers": [ { "id": "uuid", "kind": "payer_number", "value_masked": "0191*****11", "reason": "...", "severity": "high", "source_event_id": "uuid", "created_at": "...", "lifted_at": null, "lifted_by": null, "lift_note": null } ] }
```

### POST /v1/fraud/restricted/{id}/lift

```json
{ "note": "approved after the review" }
```

Returns `{ "restricted_identifier": { ... } }` and is audited. An approved review lifts the payer's
restrictions automatically.

### GET /v1/audit-logs?subject_type=trusted_sender&limit=50

```json
{ "audit_logs": [ { "id": "uuid", "actor_type": "device", "actor_id": "uuid", "action": "trusted_sender.added", "subject_type": "trusted_sender", "subject_id": "uuid", "detail": { "sender_id": "bKash", "provider": "bkash" }, "created_at": "..." } ] }
```

### GET /v1/providers

Read-only provider catalog. There is no write method (a `POST` returns 405).

```json
{ "providers": [ { "provider": "bkash", "display_name": "bKash", "enabled": true, "sender_addresses": ["bkash", "bKash"], "parser_version": "v1", "min_amount_paisa": 100, "max_amount_paisa": 10000000000, "confirmed": false, "notes": "..." } ] }
```

`confirmed` is `false` for every provider: no real provider sample has been verified, and the
published sender addresses are unverified placeholders.

### Merchant alerts, risk thresholds and daily summary

- `GET /v1/merchant/alerts` — `{ "alert_emails": true }`. New merchants default to on.
- `PUT /v1/merchant/alerts` — body `{ "enabled": true }`. Requires an owner or admin session and
  CSRF. Audited as `merchant.alerts_updated`. When on, the worker mails a payment that needs review,
  a new open fraud event, an offline monitoring phone, and one daily summary at the start of each
  Dhaka day. The daily summary has English and Bangla counts: verified count and amount, under
  review, rejected, suspicious and offline phones. It is sent once per merchant per day, and only
  to a merchant whose email address is verified. Setting changes share a limit of 30 per hour per
  merchant.
- `GET /v1/merchant/risk-thresholds` — `{ "thresholds": { "review_from": "low", "quarantine_from": "high" }, "defaults": { ... } }`.
- `PUT /v1/merchant/risk-thresholds` — body `{ "review_from": "high", "quarantine_from": "critical" }`.
  `review_from` is one of `low`, `medium`, `elevated`, `high`; `quarantine_from` is one of
  `medium`, `elevated`, `high`, `critical`, and must be higher than `review_from`. The scoring table
  does not change; only the level boundaries move. Audited as
  `merchant.risk_thresholds_updated`. Requires an owner or admin session and CSRF.

## Workspace, security and developer tools

### Roles

Every signed-in identity is the owner (the account row) or a member with one of three roles.

| Role | Read | Review payments | Change settings |
|---|---|---|---|
| `owner` | yes | yes | yes |
| `admin` | yes | yes | yes |
| `operator` | yes | yes | no |
| `viewer` | yes | no | no |

"Change settings" covers the merchant profile, API keys, the webhook and the team. "Review payments" covers
`POST /v1/orders/{id}/review`, `POST /v1/fraud/events/{id}/resolve` and
`POST /v1/fraud/restricted/{id}/lift`. A write outside your role returns **403** with
`your role cannot change settings` or `your role cannot review payments`. Reading always works for every role.

### Sign-in with a role, and two-factor

`POST /v1/auth/login` now also accepts a `code`:

```json
{ "email": "seller@example.com", "password": "...", "code": "123456" }
```

`code` is a six-digit authenticator code, or a recovery code. When two-factor is enabled and the code is
missing, the response is 401 with a machine-readable hint:

```json
{ "error": "two-factor code required", "two_factor_required": true }
```

A successful sign-in (and `GET /v1/auth/me`) returns the role and the identity:

```json
{
  "merchant": { "id": "uuid", "email": "seller@example.com", "...": "..." },
  "csrf_token": "...",
  "role": "operator",
  "user": { "email": "member@example.com", "role": "operator", "member_id": "uuid", "owner": false }
}
```

A code cannot be reused inside its own thirty-second window, and each recovery code works once.

### List parameters

`GET /v1/transactions` and `GET /v1/orders` accept the shared paging parameters. Every other list keeps the
simpler `limit` behaviour.

| Parameter | Meaning |
|---|---|
| `limit` | 1 to 100, default 50 |
| `cursor` | the `next_cursor` from the previous page; omit for the first page |
| `q` | free text over the table's searchable columns (`trx_id`, `reference`, `sender_number`, `claimed_order_id` for transactions; `order_id`, `reference` for orders) |
| `from`, `to` | `YYYY-MM-DD`, inclusive days |
| `sort` | `newest` (default) or `oldest` |

The response keeps its list key and adds a paging object:

```json
{
  "transactions": [ "..." ],
  "pagination": { "next_cursor": "opaque", "has_more": true, "total": 312 }
}
```

A malformed cursor or sort is a 400. Cursors are keyset positions, so new rows arriving between pages cannot
cause a row to be skipped or repeated.

### GET /v1/dashboard/metrics?range=7d

`range` is `today`, `7d` (default), `30d`, `90d`, or `custom` with `from` and `to`. The window is a set of
inclusive UTC days and the buckets are by `occurred_at`, the moment the payment happened.

```json
{
  "metrics": {
    "from": "2026-12-07T00:00:00Z",
    "to": "2026-12-13T00:00:00Z",
    "total_transactions": 312, "verified_payments": 240, "verified_amount_paisa": 31250000,
    "rejected_transactions": 40, "under_review": 6, "suspicious_transactions": 2,
    "verification_success_rate": 0.851,
    "series": [
      { "day": "2026-12-07", "verified_count": 12, "verified_amount_paisa": 1500000,
        "received_count": 3, "rejected_count": 1, "under_review_count": 0, "suspicious_count": 0 }
    ],
    "by_provider": [ { "key": "bkash", "count": 190, "amount_paisa": 24000000, "verified": 150 } ],
    "by_state": [ { "key": "VERIFIED", "count": 240, "amount_paisa": 31250000, "verified": 240 } ]
  }
}
```

Days with no activity are present with zeroes. `verification_success_rate` is verified divided by the
payments that reached a decision (verified, rejected or suspected); pending payments are excluded because
they have not been decided.

### CSV exports

`GET /v1/transactions/export.csv` and `GET /v1/orders/export.csv` stream a download that follows the same
`state`, `provider`, `q`, `from` and `to` filters as their list endpoints. Amounts appear both in paisa and
as taka with two decimals. An export is capped at 10,000 rows and always starts from the first row.

### Team

`GET /v1/team` returns the owner, the members, the invitations and the assignable roles.

```json
{
  "owner": { "id": "uuid", "email": "owner@example.com", "role": "owner" },
  "members": [ { "id": "uuid", "email": "member@example.com", "role": "operator", "status": "active", "last_login_at": "...", "created_at": "..." } ],
  "invites": [ { "id": "uuid", "email": "new@example.com", "role": "viewer", "expires_at": "...", "accepted_at": null, "revoked_at": null, "created_at": "..." } ],
  "roles": ["admin", "operator", "viewer"]
}
```

`POST /v1/team/invites` with `{ "email", "role" }` mints a one-time 8-digit code. There is no mailer, so the
code is returned once in the response and the owner passes it on. The email must not already belong to an
account or a member (409). Invitations last seven days.

`POST /v1/team/invites/accept` is **public**: the code is the credential. It sets the member's password and
signs them in.

```json
{ "code": "12345678", "password": "at-least-12-characters" }
```

Also: `DELETE /v1/team/invites/{id}` revokes an invitation, `DELETE /v1/team/members/{id}` removes a member
(their sessions end with them), and `POST /v1/team/members/{id}/role` with `{ "role" }` changes a role.

### Merchant profile, password and sessions

- `GET /v1/merchant/profile` — the merchant with its profile fields and your role.
- `PUT /v1/merchant/profile` — updates the profile fields signup collects, with the same validation.
- `POST /v1/merchant/password` with `{ "current_password", "new_password" }` — verifies the current password,
  sets the new one, and ends every **other** session (`{ "sessions_revoked": 1 }`).
- `GET /v1/merchant/sessions` — live sessions with email, role, user agent, address, last seen and a
  `current` flag.
- `DELETE /v1/merchant/sessions/{id}` — ends one session (400 for the session you are using; sign out instead).
- `POST /v1/merchant/sessions/revoke-others` — signs out every other session.

### Two-factor

- `GET /v1/merchant/2fa` — `{ "enabled", "confirmed", "recovery_codes_remaining", "confirmed_at" }`.
- `POST /v1/merchant/2fa/setup` — returns a new `secret` and the `provisioning_uri` for an authenticator app.
  It stays unconfirmed until a code proves the app works.
- `POST /v1/merchant/2fa/confirm` with `{ "code" }` — confirms enrolment and returns ten `recovery_codes`
  once; only their hashes are stored.
- `POST /v1/merchant/2fa/disable` with `{ "code" }` — requires a live code or a recovery code, so a stolen
  session cannot switch the second factor off.

### Webhook delivery log

- `GET /v1/webhook/deliveries?limit=50` — `{ "deliveries": [ { "id", "event", "status_code", "attempt", "delivered", "response_body", "error", "replayed_from", "next_attempt_at", "delivered_at", "created_at" } ] }`.
- `POST /v1/webhook/deliveries/{id}/replay` — queues a fresh attempt for an existing delivery and returns 202
  with the new row; the original stays as the record of what happened.
- `POST /v1/webhook/test` — queues a synthetic `webhook.test` event with the same shape as a real one, so a
  receiver can prove its signature check before a payment depends on it. Returns 202.

## Device endpoints

### POST /v1/pair

No auth. Uses the one-time code. Rate limited by IP.

```json
{ "code": "12345678", "device_name": "Shop phone" }
```

201:

```json
{
  "device": {
    "id": "uuid",
    "name": "Shop phone",
    "last_seen_at": null,
    "revoked_at": null,
    "created_at": "..."
  },
  "secret": "..."
}
```

The code is consumed on success. The secret is returned only in this response. A used, expired or
unknown code returns 401 with one generic message.

### GET /v1/device/senders and GET /v1/device/trusted-senders

Signed device request. Returns the merchant's trusted senders so the app can filter SMS on the phone
and show the list to the seller. The server always rechecks the list, so a modified local config
cannot add trust.

```json
{
  "trusted_senders": [
    { "id": "uuid", "provider": "bkash", "sender_id": "bKash", "status": "active", "source": "app_inbox", "provider_confidence": "catalog", "device_id": "uuid", "last_seen_at": "...", "message_count": 12, "created_at": "...", "updated_at": "..." }
  ],
  "allowed_senders": [ { "id": "uuid", "provider": "bkash", "sender_id": "bKash", "created_at": "..." } ],
  "config_version": 3
}
```

### POST /v1/device/trusted-senders

Signed device request. The only way to write trust. Every call bumps `config_version` and writes an
audit row.

```json
{
  "mode": "replace",
  "senders": [
    { "provider": "bkash", "sender_id": "bKash", "source": "app_inbox", "note": "shop phone" }
  ]
}
```

`mode` is `add` (default) or `replace`; `replace` disables active rows for this device that are not
in the new list, except `server_admin` rows. At most 50 senders per call. `source` is `app_inbox` or
`app_manual`. The server derives the provider from the address and refuses an address that belongs to
a different provider (`this sender address belongs to <x>, not <y>`).

```json
{ "trusted_senders": [ "..." ], "allowed_senders": [ "..." ], "config_version": 4, "unconfirmed_count": 0 }
```

### DELETE /v1/device/trusted-senders/{id}

Signed device request. Removes one sender for this device. Returns
`{ "removed": "uuid", "config_version": 5 }`. 404 if the sender is unknown.

### POST /v1/device/trusted-senders/{id}/status

Signed device request. Pauses or resumes a sender.

```json
{ "status": "disabled" }
```

`status` is `active` or `disabled`. A disabled sender stops being trusted. Returns
`{ "trusted_sender": { ... }, "config_version": 6 }`.

### GET /v1/device/trusted-senders/history

Signed device request. Returns `{ "history": [ { "id": "uuid", "actor_type": "device", "action": "trusted_sender.added", "detail": { "sender_id": "bKash", "provider": "bkash" }, "created_at": "..." } ] }`.

### GET /v1/device/provider-catalog

Signed device request. Returns `{ "providers": [ ... ] }` with the same shape as `GET /v1/providers`.

### GET /v1/device/summary

Signed device request. The phone's own dashboard, from real queries.

```json
{
  "summary": {
    "device": { "id": "uuid", "name": "Shop phone", "config_version": 3, "last_seen_at": "..." },
    "merchant_email": "seller@example.com",
    "trusted_senders": 3, "active_senders": 3,
    "sms_total": 30, "sms_parsed": 20, "sms_unparsed": 6, "sender_rejected": 4,
    "verified_payments": 8, "verified_amount_paisa": 1250000, "pending_payments": 1,
    "rejected_payments": 2, "under_review": 1, "fraud_suspected": 0, "open_fraud_events": 2,
    "monitoring_state": "monitoring", "recent": [ "..." ]
  },
  "server_time": "2026-12-09T12:00:00Z"
}
```

### POST /v1/device/messages

Signed device request.

```json
{
  "provider": "bkash",
  "sender_id": "bKash",
  "body": "You have received Tk 1,250.00 from 01700000000. TrxID FAKE12345A. Reference: order-8.",
  "received_at": "2026-12-09T12:00:00Z",
  "config_version": 3,
  "app_version": "0.3.0"
}
```

`received_at` must be RFC3339, not more than 5 minutes in the future, and not older than
`swippay_MESSAGE_MAX_AGE_DAYS` (default 31). The past bound exists because the app imports the
messages a sender already sent when it is trusted, and those carry their original timestamp; an
import lookback longer than this window is refused on arrival, so keep the two in step.
`config_version` and `app_version` are optional and are recorded with the evidence.

A message that is uploaded twice keeps one row: evidence is unique on
`(merchant_id, fingerprint)`, so a retry after a timeout is idempotent.

201:

```json
{
  "message_id": "uuid",
  "status": "parsed",
  "state": "SMS_RECEIVED",
  "risk_level": "none",
  "risk_score": 0,
  "confidence": "observed",
  "transaction_id": "uuid",
  "evidence_id": "uuid",
  "reasons": []
}
```

`status` is `parsed`, `unparsed` or `rejected`. `transaction_id` is omitted for unparsed messages.
Unparsed messages are stored encrypted for the retention window but can never verify a payment. An
identical retry (same body and received time) is idempotent. The provider is taken from the address,
never the body.

422 with a **receipt** (not the usual error envelope) when the sender is not trusted:

```json
{ "message_id": "uuid", "status": "rejected", "state": "SENDER_REJECTED", "risk_level": "critical", "risk_score": 60, "confidence": "observed", "evidence_id": "uuid", "reasons": ["..."] }
```

The message text is **not stored**, and a `fraud_events` row is written. The same 422 applies to an
OTP or PIN message (`message looks like an OTP or PIN and was dropped`) and to a provider that is not
enabled. Other parse failures become `unparsed`; they are not errors.

### POST /v1/device/heartbeat

Signed device request.

```json
{ "monitoring_enabled": true, "config_version": 3, "app_version": "0.3.0" }
```

Every field is optional; `config_version` is raised to the reported value, never lowered.

```json
{ "ok": true, "server_time": "2026-12-09T12:00:00Z", "config_version": 3 }
```

## Store verification

### POST /v1/verify

Requires `Authorization: Bearer plx_...`.

```json
{
  "provider": "bkash",
  "trx_id": "FAKE12345A",
  "amount": 125000,
  "order_id": "order-8"
}
```

200:

```json
{
  "result": "verified",
  "provider": "bkash",
  "trx_id": "FAKE12345A",
  "amount_paisa": 125000,
  "order_id": "order-8",
  "state": "VERIFIED",
  "risk_level": "none",
  "risk_score": 0,
  "confidence": "observed",
  "reasons": []
}
```

`result` is one of:

| Result | Meaning |
|---|---|
| `verified` | TrxID exists, amount matches, and this order claimed it |
| `not_found` | No transaction with this provider and TrxID exists yet |
| `amount_mismatch` | The TrxID exists but the requested amount is different |
| `already_used` | Another order already claimed this TrxID |
| `under_review` | The payment needs a merchant review before it can be approved |
| `rejected` | The transaction was already rejected |
| `fraud_suspected` | The monitoring checks quarantined this payment |

The claim is atomic. When two orders claim one TrxID at the same time, exactly one gets
`verified` and the other gets `already_used`.

An order's `reference` is stored as metadata and is **not** compared with the reference inside the
SMS. The two are unrelated identifiers — the order id is yours, the receipt reference is the
provider's — so a differing reference changes nothing about the result.

`state` is one of the nine payment states, `risk_level` is `none`, `low`, `medium`, `elevated`,
`high` or `critical`, and `confidence` is `observed`, `derived`, `inferred` or `unconfirmed`.
A payment that is `under_review` or `fraud_suspected` is never approved automatically: an approval
needs `POST /v1/orders/{id}/review` with an independent verification reference. See
`docs/monitoring.md`.

An order ID is idempotent. A repeat request with the same `order_id` returns the first stored
decision, even if the body changed. `not_found` is the one exception: it is provisional, not a
decision, so an order that was asked about before its payment arrived verifies normally on a later
attempt. That is the path a real buyer takes — the merchant's page asks once as soon as the buyer
types the TrxID, and the phone may not have uploaded the SMS yet. A refusal such as
`amount_mismatch` or `already_used` is a decision and is never replaced.

## Hosted checkout

A checkout session is the server-side answer to "this merchant expects this amount for this order".
It exists so that a buyer's browser never states the amount: the browser holds a token that stands
for one amount and one order, and the only thing it can send back is a TrxID.

### POST /v1/checkout/orders

Requires a secret key (`Authorization: Bearer plx_...`), called from the merchant's own server.
It registers one order and amount before any publishable key may open a checkout for it.
Registering the same order with a different amount returns `409`.

Request: `{ "order_id": "A-7001", "amount": 30000 }` (amount in paisa). Response `201`:
`{ "order_id": "A-7001", "amount_paisa": 30000, "expires_at": "..." }`.

### POST /v1/checkout/sessions

Requires a publishable key (`Authorization: Bearer pk_...`). The order must already be registered with `POST /v1/checkout/orders`; otherwise the request is `403`. The amount and the order come from
your server, never from the browser.

```json
{ "order_id": "A-1021", "amount": 125000 }
```

`amount` is in paisa, like everywhere else (৳1,250.00 is `125000`). Both fields are validated with
the same rules `POST /v1/verify` uses.

201:

```json
{
  "session": {
    "reference": "PLX-A45C1F8D",
    "order_id": "A-1021",
    "amount_paisa": 125000,
    "state": "OPEN",
    "merchant": "Dhaka Threads",
    "merchant_phone": "01711000000",
    "merchant_logo": "data:image/png;base64,...",
    "merchant_address": "12 Dhanmondi, Dhaka",
    "merchant_website": "https://dhakathreads.example",
    "created_at": "...",
    "expires_at": "..."
  },
  "token": "…",
  "checkout_url": "https://swippay.example/checkout/…",
  "expires_at": "..."
}
```

The link stays usable for `swippay_CHECKOUT_TTL_MINUTES` (default 30). Only a hash of the token is
stored, so a database read cannot replay a live checkout.

### GET /v1/checkout/sessions/{token}

Public: no key and no cookie. The token is the credential. Returns the same `session` shape plus
the providers a buyer may choose from:

```json
{
  "session": { "order_id": "A-1021", "amount_paisa": 125000, "state": "OPEN", "merchant": "Dhaka Threads", "...": "..." },
  "providers": [
    { "provider": "bkash", "display_name": "bKash" },
    { "provider": "nagad", "display_name": "Nagad" },
    { "provider": "rocket", "display_name": "Rocket (DBBL)" }
  ]
}
```

A decided session still reads back, so reloading the page shows the receipt: it carries `state`,
`result`, `provider`, `provider_name`, `trx_id`, `payer` (masked), `completed_at` and the
`reference` a buyer and a merchant can both quote.

404 for an unknown token, 410 once the link has expired.

### POST /v1/checkout/sessions/{token}/verify

Public: the buyer sends the two things they know.

```json
{ "provider": "bkash", "trx_id": "FAKE12345A" }
```

This runs the same decision as `POST /v1/verify` — there is no second verification path — with the
session's order and amount. The session's `state` then says what happened:

| State | Meaning | Retryable |
|---|---|---|
| `OPEN` | Waiting for the buyer (`result: not_found` means the payment has not arrived yet) | yes |
| `VERIFIED` | The payment was approved; `transaction_id` names it | no |
| `REVIEW` | Real, but held for a merchant review | no |
| `FAILED` | A terminal refusal: wrong amount, an already-used TrxID, or a rejected payment | no |
| `EXPIRED` | The window closed before a decision | no |

200 with the decision, or with `result: not_found` and the session still `OPEN`. 409 once the
session has been decided: the body names the decision instead of letting the request change it.
410 when the link expired, in the same words the read uses.

## Webhooks

SwipPay queues a delivery when a verify call returns `verified`:

```json
{
  "event": "verification.verified",
  "created_at": "2026-12-09T12:00:00Z",
  "data": {
    "result": "verified",
    "provider": "bkash",
    "trx_id": "FAKE12345A",
    "amount_paisa": 125000,
    "order_id": "order-8"
  }
}
```

Headers:

```http
X-SwipPay-Event: verification.verified
X-SwipPay-Delivery: <delivery uuid>
X-SwipPay-Timestamp: 1733500000
X-SwipPay-Signature: t=1733500000,v1=<hex hmac>
```

Verify the signature by computing HMAC-SHA256 over:

```text
timestamp + "." + raw_request_body
```

using the signing secret. Compare in constant time. Reject old timestamps. A 2xx response marks the
delivery done. Failed deliveries retry after 1 minute, 5 minutes, 15 minutes, and 1 hour. The
worker stops after five attempts. Delivery is at-least-once; use `X-SwipPay-Delivery` to
deduplicate. Replaying a verified order can queue another delivery.

## Health

### GET /health

```json
{
  "status": "ok",
  "database": "ok",
  "workers": {
    "webhooks_last_tick": "2026-12-15T12:00:00Z",
    "alerts_last_tick": "2026-12-15T12:00:00Z",
    "retention_last_tick": "2026-12-15T12:00:00Z"
  }
}
```

Each worker tick is `null` until that worker has run once. Returns 503 with `status: "degraded"` if
the database is unavailable.
