# Implementation report — monitoring, verification and fraud prevention (0.3.0)

This report describes the work delivered on branch `feat/app-lock-qr-auth-stage` for the requested
SMS-monitoring, payment-verification and fraud-prevention design. It lists what changed, every new
endpoint and migration, the security work, which tests pass, and what remains limited.

The app version moved from `0.2.0` (`versionCode` 2) to **`0.3.0`** (`versionCode` 3).

## What changed, by area

### 1. Baseline bug (the phase started from a broken baseline)

`store.CreateMerchantWithProfile` scanned nullable `merchants` text columns into non-pointer strings,
so `CreateMerchant` always failed and two DB integration tests failed with `cannot scan NULL into
*string`. Fixed with `COALESCE` in the `RETURNING` list (`server/internal/store/merchant.go`).

### 2. Schema and store layer

Migration `000004_monitoring_core` (mirrored into `supabase/migrations/`) adds `provider_catalog`,
`trusted_senders`, `sms_evidence`, `payment_orders`, `fraud_events`, `restricted_identifiers` and
`audit_logs`; extends `devices` (`platform`, `app_version`, `config_version`, `monitoring_enabled`,
`last_heartbeat_at`) and `transactions` (`state`, `risk_score`, `risk_level`, `confidence`,
`fingerprint`, `reviewed_at`, `review_note`, `review_verification_ref`); widens the `provider` checks
to include `rocket`; backfills `allowed_senders` → `trusted_senders` and `verifications` →
`payment_orders`; and adds the unique constraints and indexes for every hot path.
`000005_verify_results` widens the stored `verifications.result` set.

New store files: `trusted_sender.go`, `evidence.go`, `order.go`, `fraud.go`, `audit.go`,
`restricted.go`, `provider.go`, `monitoring.go`, `dashboard.go`.

### 3. Provider-specific parsing

`server/internal/parser` now has a per-provider registry. Every provider shares the received-clause
amount rule, the payer rule, the reference rule and the timestamp rules, and differs in its TrxID
rule: bKash `Trx ID`/`TrxID` (`^[A-Z0-9]{8,20}$`), Nagad and Rocket `Txn ID`/`TxnID`/`Trx ID`/
`Transaction ID` (`^[A-Z0-9]{6,24}$`). One provider's wording is no longer accepted for another.
Explicit errors: `ErrUnknownProvider`, `ErrSensitive`, `ErrNotReceived`, `ErrUnrecognized`,
`ErrAmountOutOfRange`. The Rust core mirrors the split and exposes `swippayParse(provider, body)`
(the old signature is kept as a wrapper).

### 4. Trust, device API and audit

Trust is canonical in `trusted_senders`, written only by a signed device request or a server
administrator or the migration. Every device write bumps `config_version` and writes an
`audit_logs` row. The website can no longer change trust (below).

### 5. Evidence, fingerprint, risk, quarantine and verify

New `server/internal/fraud` package: SHA-256 fingerprinting over provider, address, TrxID, amount,
payer, time and reference; duplicate and cross-merchant-reuse detection; order matching; an
eleven-signal risk table; and a score → level → confidence → decision pipeline. `verify/service.go`
became the state-machine decider, and `message/service.go` writes evidence and evaluates SMS that
arrives before any order exists.

### 6. Website

Shared primitives (`components/ui/Primitives.tsx`) replace ad-hoc inline styles: card/tile, badge,
risk meter, filter bar, dialog, toast, empty state. `SendersPanel` was removed. New `OverviewPanel`
and `FraudReviewPanel`; `DevicesPanel` shows a read-only trusted-sender list and the configuration
history; `TransactionsPanel` gained a detail view. Dashboard sections are deep-linkable by
`#overview`, `#devices`, `#transactions`, `#fraud`, `#keys`, `#webhook`. Colour tokens moved to a
warm-neutral off-white shared with the Android palette.

### 7. Android

`READ_SMS` plus a new inbox reader (`SenderInbox`) that projects **only** the address and date
columns — never message bodies — to produce a unique-address sender picker. New `SmsConfigScreen`
(empty state, floating `+`, permission gate, checkbox selection, "Set to Trusted List") and a
trusted-sender management screen (added date, last detected, message count, source, provider
confidence, pause/resume/remove, configuration history). `HomeScreen` became the required dashboard
fed by `GET /v1/device/summary`. The SMS receiver selects the provider parser from the trusted-sender
record for the originating address. `SwipPayPalette` moved to the same warm-neutral tokens as the web.

## New endpoints

1. `GET /v1/dashboard/summary`
2. `GET /v1/transactions/{id}`
3. `GET /v1/orders`
4. `POST /v1/orders/{id}/review`
5. `GET /v1/evidence`
6. `GET /v1/fraud/events`
7. `POST /v1/fraud/events/{id}/resolve`
8. `GET /v1/fraud/restricted`
9. `POST /v1/fraud/restricted/{id}/lift`
10. `GET /v1/audit-logs`
11. `GET /v1/providers`
12. `GET /v1/device/trusted-senders`
13. `POST /v1/device/trusted-senders`
14. `DELETE /v1/device/trusted-senders/{id}`
15. `POST /v1/device/trusted-senders/{id}/status`
16. `GET /v1/device/trusted-senders/history`
17. `GET /v1/device/provider-catalog`
18. `GET /v1/device/summary`

## Changed endpoints

1. `GET /v1/transactions` — added `state` and `provider` filters.
2. `GET /v1/device/senders` — now also returns `trusted_senders` and `config_version`.
3. `GET /v1/allowed-senders` — now returns `trusted_senders` and `managed_by: "android_app"`.
4. `POST /v1/allowed-senders` — now **403** (was a write), audited.
5. `DELETE /v1/allowed-senders/{id}` — now **403**, audited.
6. `POST /v1/verify` — additive `state`, `risk_level`, `risk_score`, `confidence`, `reasons`, and new
   results `under_review`, `rejected`, `fraud_suspected`.

## Migrations

- `server/migrations/000004_monitoring_core.{up,down}.sql`
- `server/migrations/000005_verify_results.{up,down}.sql`
- `supabase/migrations/20261213000000_monitoring_core.sql` (the Supabase mirror)

## Security work

- The website cannot widen payment trust; refusals are audited (`trusted_sender.web_write_refused`).
- No endpoint sets a payment state. Manual review is the only path out of `UNDER_REVIEW`, and an
  approval needs an independent verification reference of at least four characters.
- Evidence is written before any status, recording the device config version, signature and trust
  decisions, fingerprint and parse result.
- A `critical`/`high` quarantine restricts the payer; only a keyed hash and a masked form are stored.
- Fingerprints stop duplicate claims and cross-merchant reuse without leaking another merchant's data.
- An untrusted sender's message text is never stored; the refusal is recorded as evidence and a
  fraud event.
- Dashboard writes are merchant-scoped, CSRF-protected, validated (unknown JSON fields refused) and
  audited; `READ_SMS` is used for address listing only.

## Bugs found and fixed in this pass

1. **The Android SMS receiver dropped Rocket messages.** It accepted only `bkash` and `nagad`, so a
   trusted Rocket sender's messages were discarded before parsing. It now accepts every provider the
   catalog and parsers know.
2. **The About/More screen hardcoded "Version 0.1.0".** Both now use `AppInfo.VERSION_LABEL`
   (`0.3.0`), which is the same version reported to the server.
3. **The website could still add senders.** `POST/DELETE /v1/allowed-senders` are now 403 and audited
   (this was the point of the phase, not a regression).
4. **An identical phone retry could look like fraud.** The evidence fingerprint is unique per
   merchant and an identical retry is now idempotent.

## Verification performed

| Check | Command | Result |
|---|---|---|
| Go format + vet | `gofmt -l .`, `go vet ./...` | clean |
| Go unit tests | `go test ./...` | pass (all packages) |
| DB integration tests | `swippay_TEST_DATABASE_URL=… go test ./internal/store ./internal/integration -count=1` | pass |
| End-to-end | `node scripts/e2e.mjs` | **27/27 scenarios, two consecutive runs** |
| Rust core | `cargo test` | 13 pass |
| Web lint + build | `npm run lint`, `npm run build` | clean |
| Android | `./gradlew :app:assembleDebug` | BUILD SUCCESSFUL |

The end-to-end suite (`scripts/e2e.mjs`) drives a running API against real PostgreSQL 16 and covers:
registration and session, the website sender refusal (403 + audit), pairing and code reuse, unsigned
and malformed device requests, device-owned trust with version bumps, a trusted bKash payment and its
idempotent replay, concurrent claims, amount mismatch, not found, the untrusted lookalike,
provider-from-address, identical retry vs changed duplicate, one-transaction-one-order, Nagad and
Rocket parsing and verification, unreadable messages, OTP refusal, nonce replay, pausing and resuming
a sender, a reference mismatch that restricts the payer, the restricted-payer review flow (approve
refused without a reference, verified with one, restriction lifted, audited), merchant isolation,
cross-merchant fingerprint reuse, the dashboard/evidence/order/fraud read surfaces, the read-only
provider catalog, review and payload validation, and webhook validation/save/rotate.

## Limitations (reported, not hidden)

- **No real provider sample exists.** Every sender address and `sender_addresses` entry is fake or an
  unverified placeholder, so all three parsers stay **unconfirmed**.
- **`READ_SMS` is Play-restricted**, so distribution is expected to be a sideload or an enterprise
  install.
- **No device attestation.** A modified client can upload arbitrary text and declare trust for itself;
  the evidence chain records that limitation instead of hiding it.
- **No physical phone.** Real SMS reception, the inbox scan and biometric unlock were only exercised
  in an emulator at best; the emulated camera cannot decode a QR code.
- **No Docker on this machine**, so `docker compose up` was not run; the API was verified against a
  local PostgreSQL 16 instance.
- **Rate limits are in-process** and do not coordinate across instances.
- An independent security audit and a Bangladesh legal review remain outstanding.
