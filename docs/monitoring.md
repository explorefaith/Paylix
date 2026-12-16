# Monitoring, payment verification and fraud prevention

This document describes how SwipPay decides whether a payment is real, where SMS monitoring is
configured, and what evidence and review surfaces exist. It is written to be honest about what is
enforced in code and what is not.

Two rules shape everything below:

1. **The Android app is the only place SMS monitoring is configured.** The website cannot add or
   remove a trusted sender.
2. **The server is the only decider of payment status.** A client can upload a message and read
   state, but it can never set a payment to `VERIFIED`.

## Trust: one source of truth

Trust lives in a canonical `trusted_senders` table (merchant, optional device, provider, sender
address, status, source, counters, last seen). It is written only by:

- a **signed device request** (`POST /v1/device/trusted-senders`, `DELETE …/{id}`, `POST …/{id}/status`), or
- a **server administrator** / the seed (source `server_admin`), or
- the one-time **migration** from `allowed_senders` (source `migrated`).

The website endpoints `POST /v1/allowed-senders` and `DELETE /v1/allowed-senders/{id}` now always
return **403** with `Sender configuration is managed from the SwipPay Android app. …` and write an
audit row `trusted_sender.web_write_refused`. `GET /v1/allowed-senders` still works and returns
`managed_by: "android_app"` alongside a read-only copy, so a rollback is safe for one release.

Sender status is `active` or `disabled`. Only `active` rows are trusted: a paused sender's messages
are treated exactly like messages from an unknown address. `provider_confidence` is `catalog` when
the address is one the provider catalog publishes, otherwise `unconfirmed`; `confirmed` is never set
by code, because no real provider sample has been verified.

**The originating address decides the provider, never the message text.** Trust is resolved by
looking up the real SMS address, and the catalog maps addresses to providers. A body that names a
different provider is not evidence of anything.

Every device write bumps `devices.config_version` and appends an `audit_logs` row
(`trusted_sender.added` / `updated` / `removed` / `enabled` / `disabled` / `disabled_unlisted`).

## Schema added in this phase

Migration `000004_monitoring_core` (mirrored into `supabase/migrations/`) adds:

| Table | Purpose | Notable constraints |
|---|---|---|
| `provider_catalog` | server-side provider data: display name, enabled, `sender_addresses`, parser version, amount range, `confirmed` | amount range check; addresses are **unverified placeholders** |
| `trusted_senders` | canonical trust list | unique `(merchant_id, provider, lower(sender_id))`; status/source/confidence checks |
| `sms_evidence` | what was claimed, in full | unique `(merchant_id, fingerprint)` where fingerprint is not null |
| `payment_orders` | the store's order intent and its state | unique `(merchant_id, order_id)`; order id shape check |
| `fraud_events` | one row per risk finding | kind/severity/state checks; dedupe unique `(merchant, kind, transaction, order)` |
| `restricted_identifiers` | keyed-hash payer restrictions plus a masked display form | unique `(merchant_id, kind, value_hash)` |
| `audit_logs` | actor, action, subject, detail | actor type check |

It also adds `platform`, `app_version`, `config_version`, `monitoring_enabled`, `last_heartbeat_at`
to `devices`; `state`, `risk_score`, `risk_level`, `confidence`, `fingerprint`, `reviewed_at`,
`review_note`, `review_verification_ref` to `transactions`; and widens the `provider` check
constraints on `messages`, `transactions`, `verifications` and `allowed_senders` to include `rocket`.

`000005_verify_results` widens the stored `verifications.result` set to include `under_review`,
`rejected` and `fraud_suspected`.

Backfills: `allowed_senders` → `trusted_senders` (source `migrated`), and `verifications` →
`payment_orders` (`verified` → `VERIFIED`, `amount_mismatch`/`already_used` → `REJECTED`, else
`PENDING`).

## State machines

Both `transactions` and `payment_orders` use the same nine states:

```
PENDING  SMS_RECEIVED  SENDER_REJECTED  VALIDATION_PENDING  PROVISIONAL_MATCH
VERIFIED  UNDER_REVIEW  REJECTED  FRAUD_SUSPECTED
```

`PROVISIONAL_MATCH` is reserved in the schema but no code path writes it yet.

Transitions are server-side only:

- **Ingest** (`POST /v1/device/messages`) creates a transaction at `SMS_RECEIVED`, or refuses the
  sender (`SENDER_REJECTED`), or marks unreadable text `VALIDATION_PENDING`, or quarantines
  (`FRAUD_SUSPECTED`), or sends to `UNDER_REVIEW`.
- **Verify** (`POST /v1/verify`) may reach `VERIFIED` only by claiming the transaction atomically.
  A restricted payer or any non-allow risk decision goes to `UNDER_REVIEW`. A
  settled transaction cannot be moved: `UpdateTransactionState` refuses anything already `VERIFIED`
  or `REJECTED`, and `risk_score` only ever increases.
- **Manual review** is the **only** path from `UNDER_REVIEW` to `VERIFIED`
  (`POST /v1/orders/{id}/review`). An approval **must** carry an independent verification reference
  of at least four characters — the merchant's word alone is not enough to mark a payment verified.
  A rejection is always allowed. The order and its matched transaction are updated together.

There is no endpoint that writes a payment state directly; `POST /v1/transactions/{id}` and
`POST /v1/transactions` return `405`/`404`.

## Evidence and fingerprinting

Before any status is decided, an `sms_evidence` row records what was actually claimed: device,
`config_version`, whether the device signature was verified, the sender-trust and
address/provider-match decisions, the fingerprint, and the parse result.

The fingerprint is a SHA-256 over: provider, normalized sender address, upper-cased TrxID, amount in
paisa, payer digits, the message's own timestamp and normalized reference. It is unique per merchant,
so:

- an **identical retry** is idempotent — no second evidence row, no second transaction, no fraud
  event, however long the phone waited before retrying (the upload's receive time is not part of the
  identity);
- a **changed claim** for the same TrxID is a duplicate and is quarantined;
- the **same fingerprint under a second merchant** is flagged as cross-merchant reuse.

The time in the fingerprint is the one the message itself carried. A message with no date of its own
is fingerprinted without one: using the moment it arrived made every retry a different payment, so
an identical retry that crossed a second boundary stored a second evidence row, and cross-merchant
reuse could never fire for the messages that most often lack a date.

A `not_found` verification is provisional in the same spirit. The order keeps waiting, and the
first real outcome — `verified`, `amount_mismatch` or `already_used` — replaces it. Without that, a
merchant or a checkout that asked once before the SMS arrived could never settle the order at all.

## Risk signals

`internal/fraud` evaluates ten signals and returns a score, a level, a confidence and a decision:

| Signal kind | Severity | Score | Confidence | Raised when |
|---|---|---|---|---|
| `untrusted_sender` | critical | 60 | observed | the sender is not trusted |
| `invalid_format` | elevated | 20 | derived | trusted, but the address is not this provider's |
| `invalid_format` | high | 35 | derived | the text is unparsed or unstructured |
| `duplicate_transaction` | critical | 55 | observed | the fingerprint duplicates another claim |
| `cross_merchant_reuse` | critical | 60 | observed | the fingerprint exists under another merchant |
| `restricted_identifier` | critical | 55 | observed | the payer is restricted |
| `amount_mismatch` | high | 35 | derived | the order amount and the message amount both exist and differ |
| `repeated_suspicious` | high | 30 | observed | three or more recent fraud events for this payer |
| `unusual_pattern` | medium | 12 | inferred | one or two recent fraud events |
| `device_integrity` | elevated | 20 | inferred | the device signature was not verified |

- **Score** is the sum, capped at 100.
- **Level** is `none`, `low`, `medium`, `elevated`, `high` or `critical`, from the score
  (`≥80` critical, `≥60` high, `≥40` elevated, `≥20` medium, `>0` low) and floored at the highest
  signal severity.
- **Confidence** is `observed`, `derived` or `inferred` (the schema also allows `unconfirmed`).
- **Decision** is `allow`, `review` or `quarantine`: `critical` always quarantines; `high`
  quarantines when the confidence is observed or derived, otherwise it reviews; `elevated`, `medium`
  and `low` review; `none` allows.

There is deliberately no reference signal. Verification used to store the merchant's own order id as
the order reference and compare it with the reference written inside the SMS. Those are two unrelated
identifiers — a checkout's `CHECKOUT-…` order id never appears in a provider's receipt — so the
comparison fired on genuine payments, holding them for review and, because the signal was `high`,
restricting the payer. What decides a payment now is the TrxID, the amount, the sender's trust, the
parser's reading and the signals above.

A quarantine sends the payment and its order to `UNDER_REVIEW` and, for a `critical` or `high`
event, **restricts the payer identifier** so it cannot be approved automatically again. Restriction
stores a keyed hash and a masked form (for example `0191*****11`), never the number itself. An
approved review lifts the restriction.

An **untrusted sender** is refused at ingest: the device call returns **422** with a receipt
(`state: SENDER_REJECTED`, `risk_level: critical`), the message text is **not stored**, a
`fraud_events` row is written, and the fabricated TrxID can never verify.

## Provider-specific parsing

Parsers are per provider (`server/internal/parser`, mirrored in `rust/src/parser.rs` and exposed to
the app as `swippayParse(provider, body)`). All three share the received-clause amount rule, the payer
rule, the reference rule and the timestamp rules; only the TrxID rule differs:

- **bkash** — `Trx ID` / `TrxID`, shape `^[A-Z0-9]{8,20}$`
- **nagad** — `Txn ID` / `TxnID` / `Trx ID` / `Transaction ID`, shape `^[A-Z0-9]{6,24}$`
- **rocket** — same markers and shape as Nagad

Because each provider has its own rules, one provider's wording is **not** accepted for another.
Errors are explicit: `ErrUnknownProvider`, `ErrSensitive`, `ErrNotReceived`, `ErrUnrecognized`,
`ErrAmountOutOfRange`. The amount is anchored to the received clause so a balance cannot be mistaken
for a payment. A message timestamp is read and normalised to UTC (Bangladesh time, +6), but an
implausible time falls back to the phone's receive time.

## Device and dashboard API

New signed device endpoints: `GET/POST /v1/device/trusted-senders`,
`DELETE /v1/device/trusted-senders/{id}`, `POST /v1/device/trusted-senders/{id}/status`,
`GET /v1/device/trusted-senders/history`, `GET /v1/device/provider-catalog` and
`GET /v1/device/summary`. `GET /v1/device/senders` remains as an alias and now returns
`trusted_senders` alongside the legacy list and the `config_version`.

`POST /v1/verify` is additive and backward compatible: it keeps `verified`, `not_found`,
`amount_mismatch` and `already_used`, and adds `under_review`, `rejected` and `fraud_suspected`
plus `state`, `risk_level`, `risk_score`, `confidence` and `reasons`.

New session-authenticated writes are CSRF-protected, validated and audited:
`GET /v1/dashboard/summary`, `GET /v1/transactions/{id}`, `GET /v1/orders`,
`POST /v1/orders/{id}/review`, `GET /v1/evidence`, `GET /v1/fraud/events`,
`POST /v1/fraud/events/{id}/resolve`, `GET /v1/fraud/restricted`,
`POST /v1/fraud/restricted/{id}/lift`, `GET /v1/audit-logs` and `GET /v1/providers`. Every statistic
comes from a real query; no number is hardcoded.

## The Android app

- `READ_SMS` is requested for two purposes. **Listing**: showing the addresses that have sent a
  message, so the seller can pick the payment senders to trust — that reader projects **only** the
  address and date columns. **Importing**: handing over what a sender already sent, which happens
  only for the senders the seller has just trusted, and only because a message that arrived before
  that moment exists nowhere else. The import reads the address column first, so an address the
  seller did not trust never has its text loaded, and it drops anything that looks like a credential
  through the same filter the live receiver uses. Google Play restricts `READ_SMS`, so distribution
  is expected to be a sideload or an enterprise install.
- `SmsConfigScreen` shows a clean empty state, a floating `+`, the permission gate, checkbox sender
  selection and a **Set to Trusted List** button that sends the chosen `provider: address` pairs with
  source `app_inbox` (or `app_manual` for a hand-typed sender).
- The provider for a sender is never guessed. When the server's catalog names the address, that
  provider is used; when it does not — a real shortcode the catalog holds no entry for — the picker
  asks the seller to choose one per address and keeps **Set to Trusted List** disabled until every
  address has an answer. Silently defaulting to bKash would trust a Nagad sender as bKash, and the
  bKash parser then refuses every one of that sender's messages.
- `TrustedSendersScreen` shows each sender's added date, last detected message, message count,
  source and provider confidence, and offers pause, resume and remove. It also shows the
  configuration-change history and an **Import again** control: the automatic import after trusting a
  sender can come up short (a full queue, a busy phone, a permission granted later), so it has to be
  runnable a second time.
- Trusting a sender starts an import of what that sender has already sent.
  `SenderInbox.importRecent` reads the last `SenderInbox.importLookbackDays` (30) days for exactly
  those addresses, refuses anything that looks like a credential, and queues the rest into the same
  `QueueStore` the live receiver writes to — so an imported message takes the same upload path, the
  same retry and the same backoff, and is not a second way into the server. The server accepts a
  `received_at` up to `swippay_MESSAGE_MAX_AGE_DAYS` (default 31) old for that reason; keep it at or
  above the app's lookback and at least the retention window, or imported evidence is refused on
  arrival.
- The Kotlin client signs the path the **server** sees, and retries a transient failure twice: the API
  runs on a free host that sleeps when idle, so the first trust write of the day can take the better
  part of a minute, and a fifteen second timeout turned that into a silent failure. Every retried
  endpoint is safe to repeat — the sender write is an upsert on
  `(merchant_id, provider, lower(sender_id))`, and a delete or a status change states the end state
  rather than a delta.
- The `SmsReceiver` selects the provider from the **trusted-sender record for the originating
  address** (never the body), confirms the provider is one the parsers know (`bkash`, `nagad`,
  `rocket`) and drops OTP/PIN messages before queueing. Uploads carry the device configuration
  version.

## How this is verified

- Go unit tests: provider corpus and error cases, fraudulent dedupe, validation.
- PostgreSQL integration tests: the full monitoring flow — a trusted bKash and Nagad payment, an
  untrusted lookalike, provider-from-address, idempotent retries, changed duplicates, one
  transaction one order, an amount mismatch and a differing reference that no longer blocks,
  merchant isolation, a restricted payer and the review gate, cross-merchant reuse, unreadable
  messages, encryption at rest, and config-version evidence.
- `scripts/e2e.mjs` drives 37 scenarios against a running API on a real database, covering the
  website refusal (403 + audit), pairing, signed device requests, device-owned trust, pausing and
  resuming a sender, all three providers, verify and its new results, concurrent claims, the
  lookalike and provider-mismatch refusals, duplicates, OTP, nonce replay, restricted payers and
  review, cross-merchant reuse, the dashboard/evidence/order/fraud reads and webhook handling. It
  also covers the workspace surface: cursor paging, search, sorting and date windows, the metrics
  buckets, CSV export, team invitations with the role gate on writes, two-factor enrolment and
  single-use codes, password change with session revocation, and the webhook delivery log and
  replay.

## Limitations

- **No real provider sample exists.** Every sender address, message format and `sender_addresses`
  entry is fake or an unverified placeholder, so all three parsers stay **unconfirmed**.
- **Free-text search is a leading-wildcard `ILIKE`** over the merchant's own rows (`trx_id`,
  `reference`, `sender_number`, `claimed_order_id`), so it cannot use a btree index and scans that
  merchant's rows. Cursor paging is keyset-based and exact, and the last page is never duplicated;
  at this size the scan is acceptable, and a trigram index is the next step if a table grows.
- **`READ_SMS` is Play-restricted**, so Play distribution is likely to be refused.
- **No device attestation.** A modified client can still upload text; the evidence chain records that
  limitation rather than hiding it. The device is trusted for SMS content and for a timestamp inside
  the accepted window.
- **Rate limits are in-process** and do not coordinate across instances.
- **No physical phone**, so real SMS reception and the inbox scan are only exercised in an emulator
  at best.
- An independent security audit and a Bangladesh legal review remain outstanding.
