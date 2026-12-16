# SwipPay improvement plan

Date: 2026-12-15. Status: draft, waiting for the owner's approval. No task below starts before approval.

This plan closes the gaps that code can close. Some risks cannot be fixed in code: real provider SMS
samples, a physical Android phone, legal review and an independent security audit stay with the
owner (see the last section).

## How the work runs

- Every task ships code, tests and the matching doc update (`docs/api.md`, `docs/security.md`,
  `docs/setup.md`, `docs/decisions.md`, `PROGRESS.md`).
- Every web change is checked with `tsc --noEmit`, `eslint` and `next build`, plus a Chromium pass for
  visible UI changes.
- Every API change is checked with `gofmt`, `go vet`, `go test ./...` (against PostgreSQL when the
  test needs it) and `scripts/e2e.mjs` when a public API path changes.
- Nothing is pushed or deployed without the owner's OK.
- The working tree currently holds the pending 0.4.0 work (account recovery, CI, review fixes). It is
  committed first as one separate commit so each new task has a clean diff.

## Phase 0 — Baseline (about half a day)

1. Commit the pending 0.4.0 work as one commit on `main` (no push).
2. Run the existing checks (`scripts/test.sh`, integration tests, `scripts/e2e.mjs`) and record the
   starting state in `PROGRESS.md`.
3. Create a local branch for this plan.

Done when: the baseline is green and recorded, and the tree is clean.

## Phase 1 — Quick wins (1–2 weeks)

### 1.1 Checkout and receipt in five languages

- Move the buyer-facing strings of `CheckoutClient` into `apps/web/lib/i18n` (bn, en, es, hi, ur).
- Add a language menu inside the checkout window. Default to the buyer's browser language, then
  English. A chosen language also applies to the printed receipt.
- The merchant name and the order reference come from the merchant and are not translated.
- Done when: all five dictionaries type-check (a missing key fails the build), the checkout lays out
  at 390px and 1280px, and RTL Urdu mirrors correctly.

### 1.2 Checkout expiry countdown and receipt sharing

- Show how much time is left on the session, from the session's `expires_at`. When it reaches zero,
  show the expired state without a reload.
- Keep the existing Print / Save as PDF button, and add a "Share receipt" button that uses the
  Web Share API where it exists, with copy-text as the fallback.
- Done when: countdown is driven by server time, expiry closes the form, and both buttons work in
  Chromium at phone and desktop sizes.

### 1.3 Merchant alerts by email

- Reuse the existing SMTP mailer. A merchant can turn alerts on or off in Settings.
- Send one mail when: a payment goes to `UNDER_REVIEW`, a fraud event is raised, or a device has not
  synced for 15 minutes while monitoring is expected. Device-offline mail is sent once per offline
  period, not on every check.
- Send after the response where a request triggers the mail, and from the background worker for the
  offline case, so no endpoint waits on SMTP.
- Done when: a settings toggle exists, mails are logged in development, and tests cover the trigger
  and the once-per-period rule.

### 1.4 Developer integration examples

- Add webhook signature verification samples for Node and PHP under `docs/` (and `docs/checkout.md`
  for the PHP/Node server-side session creation), then verify each sample against a live delivery.
- Done when: both samples pass against a real signed test delivery.

## Phase 2 — Security and reliability (2–3 weeks)

### 2.1 Shared rate limiter in PostgreSQL

- Replace the in-memory `rateLimiter` with a PostgreSQL-backed window counter (one row per key and
  window). Keep the same limits and keys.
- A fallback in-memory mode stays for unit tests that have no database.
- Done when: a counter survives an API restart, two API processes on one database share one limit,
  and the existing rate-limit tests pass unchanged.

### 2.2 Real client IP behind a proxy

- Add `swippay_TRUSTED_PROXIES` (comma-separated CIDRs; empty by default, which keeps today's
  behaviour).
- When the socket peer is a trusted proxy, read `X-Forwarded-For` from the right and stop at the
  first untrusted address. Ignore the header from any other peer.
- Done when: tests cover direct callers, one trusted proxy, a spoofed left-hand list, and an
  untrusted peer sending the header.

### 2.3 Nonce-based CSP for the web app

- Drop `'unsafe-inline'` from `script-src` and emit a per-request nonce from `proxy.ts`. Next.js
  picks the nonce up from the request CSP or from a response header; keep the checkout route's
  `frame-ancestors *` override while staying nonce-based.
- Keep `style-src 'unsafe-inline'` only if Tailwind/Next still needs it, and record the reason.
- Done when: the production build runs with no CSP errors in Chromium on the landing, dashboard,
  checkout and error pages.

### 2.4 Master key rotation

- Support `swippay_MASTER_KEY_PREVIOUS` so old ciphertext still decrypts after a rotation.
- Add a maintenance command (`cmd/rekey`) that re-encrypts raw SMS, device secrets and webhook
  secrets with the current key and reports counts. It is safe to run twice.
- Document the three-step rotation in `docs/setup.md`.
- Done when: tests prove a value encrypted with the old key decrypts, re-encrypts, and the old key
  can then be removed.

### 2.5 Monitoring, backup scripts and operator recovery

- Extend `/health` with a database ping and the worker's last successful tick. Add an internal
  ops view or command that reports webhook queue depth, failing deliveries and unmatched SMS.
- Add `scripts/backup.sh` (a `pg_dump` to a timestamped file, pruned by age) and
  `scripts/restore-check.sh` (restore into a scratch database and count tables).
- Add `cmd/swippay-admin`: list a merchant's members, force-verify an email, revoke sessions, reset
  TOTP. Every action prints what it did and writes an audit row. This is the documented path for a
  seller who lost the password and the second factor.
- Done when: scripts run on the dev database, the admin tool is documented in `docs/setup.md`, and
  audit rows are verified in a test.

### 2.6 Security docs and regression test pass

- Update `docs/security.md` to reflect 2.1–2.5 and remove the entries those changes close.
- Add a focused test for any existing gap found in the pass.

## Phase 3 — Product features (3–4 weeks)

### 3.1 Multiple webhook endpoints per merchant

- Migration: drop the one-row-per-merchant rule, add name and active state per endpoint; each
  endpoint has its own signing secret and delivery log.
- API: list, create, update, rotate, delete endpoints. Existing `/v1/webhook` calls keep working
  for the first endpoint so current integrations do not break.
- Dashboard: the Webhook panel manages a list instead of one form.
- Done when: one event delivers to every active endpoint, replay is per endpoint, and the e2e
  scenario still passes with the old single-webhook path.

### 3.2 Per-merchant risk thresholds

- Store the risk levels for allow / review / quarantine as merchant settings, with the current
  values as the default.
- The scoring table stays fixed; only the thresholds move. Every change is audited.
- Settings UI shows the thresholds with a short explanation of what each level does.
- Done when: changing a threshold changes the decision for a test payment and the audit row is
  written.

### 3.3 Manual refund and cancel records

- Add a `refunds` record (payment, amount, reason, reference, actor, time). It does not move money
  and does not change `transactions.state`.
- A verified payment with a refund record shows a "Refunded" badge in Payments and in the order
  timeline; a full refund blocks the same TrxID from settling a new order.
- Done when: the dashboard can record a refund with a required reference, the badge shows, and a
  test proves the TrxID cannot be claimed again after a full refund.

### 3.4 WooCommerce plugin

- Add `integrations/woocommerce/` with a small PHP plugin: settings for API base and publishable
  key, a checkout button that opens the hosted checkout, and an order-status update on the
  `verified` result.
- Keep it dependency-free and loaded only in WordPress.
- Done when: the plugin lints with `php -l`, its JS passes syntax checks, and a manual walk-through
  against a local WordPress is recorded in `PROGRESS.md` (or noted as not done if no WordPress is
  available here).

### 3.5 Daily summary

- Add an optional daily email per merchant with counted totals from real queries: verified count
  and amount, under review, rejected, suspicious, and offline devices.
- Reuse the alert settings and the existing mailer.
- Done when: the summary renders in English and Bangla and is sent by the worker once per day.

## Phase 4 — Owner actions that code cannot finish

These are launch blockers that need things only the owner can provide:

1. **Real, anonymized bKash, Nagad and Rocket SMS samples.** Add them to
   `server/testdata/corpus/cases.json` with `"source": "real"`, confirm the sender addresses in the
   provider catalog, and re-confirm every parser. Without this the parser stays unconfirmed.
2. **A physical Android phone test** of the release APK: SMS reception, background kill, battery
   optimisation, boot restart, pairing QR, app lock.
3. **A real SMTP relay test** with the production credentials (development only logs mail).
4. **Legal review** of the policy and service model by a Bangladesh-qualified lawyer.
5. **An independent security audit** of the API, web app, webhook worker and Android app.
6. **Play Integrity / device attestation** if wanted: needs a Google Play Console account, a
   release signing key and a real device, so it is planned only after the owner decides.
7. **A new provider such as Upay** only after real samples exist for it.
8. **Production alerting service** (email to the owner is added in 2.5; a paging service needs an
   account).
9. **A decision on whether email verification becomes mandatory** before taking payments.

## Suggested order and rough size

| Order | Item | Size |
|---|---|---|
| 0 | Baseline and commit pending 0.4.0 work | S |
| 1 | Checkout translation and countdown/receipt sharing | M |
| 2 | Merchant email alerts and developer samples | M |
| 3 | Shared rate limiter, trusted proxy IP | M |
| 4 | Nonce CSP | M |
| 5 | Master key rotation | M |
| 6 | Monitoring, backup scripts, admin recovery tool | M |
| 7 | Multiple webhook endpoints | L |
| 8 | Per-merchant risk thresholds | M |
| 9 | Refund and cancel records | L |
| 10 | WooCommerce plugin and daily summary | L |

S = under a day, M = a few days, L = a week or more. Phase 4 runs in parallel as the owner provides
the inputs.
