# SwipPay progress

## Plan

1. Scaffold folders, Docker Compose, env examples, migrations and demo seed.
2. Build auth, sessions, CSRF, API keys and device pairing.
3. Add signed device uploads, sender allowlists, the SMS parser and parser tests.
4. Add the verify API with atomic claims, webhooks, retention jobs and tests.
5. Build the Next.js site: landing, policy, auth and dashboard.
6. Build the native Kotlin/Compose app (Rust core) with SMS receiver and foreground service.
7. Review security, fix findings, write docs and run the full verification.

## Status

- Phase 1: complete. Docker Compose, environment examples, schema, migration and demo seed.
- Phase 2: complete. Auth, sessions, CSRF, API keys and one-time device pairing.
- Phase 3: complete. Signed device API, sender allowlists, parser, fake testdata and tests.
- Phase 4: complete. Atomic verify, concurrent claim test, webhook queue, retention job and limits.
- Phase 5: complete. Landing page, policy, auth pages and dashboard, including pairing QR.
- Phase 6: complete. Native Kotlin/Compose screens, Rust core, Android SMS receiver, visible foreground service, encrypted
  offline queue, signed uploads and retry. The app locks itself with the phone's own fingerprint or face (the phone's
  screen lock is the fallback on Android 11+, and an optional 4-digit app PIN is offered too), pairs by scanning the
  dashboard QR code, and adapts its layout to compact, regular and expanded width classes.
- Phase 7: complete. Security review and fixes, docs, screenshots and verification.
- Phase 8: complete. Monitoring, verification and fraud prevention (0.3.0); see the next section.
- Phase 9: the workspace, roles, two-factor and payment dashboard are complete and verified locally. The hosted-API
  repair needs the Render and Supabase accounts, so it is still outstanding. See the workspace section.
- Phase 10: complete. Trusted senders reach the site, a sender's existing messages are imported from the phone when it
  is trusted, and the real provider marks are installed. See the 0.3.3 section.
- Phase 11: complete. Payment verification no longer compares the order reference with the one in the SMS, so a correct
  payment is no longer held for review. See the section below it.
- Phase 12: complete. The hosted checkout: a publishable key, a server-decided amount, a buyer-facing window and a
  printable receipt, embedded with one script tag. Two verification bugs on that path were found and fixed. See
  "Hosted checkout and printable receipt".
- Phase 13: complete locally. Account recovery (email verification and password reset) on a real SMTP mailer, a
  0.4.0 self-review that hardened webhooks, release signing and CI, and a parser corpus. See "Account recovery and
  the 0.4.0 review pass". Six defects were found and fixed while verifying it.

## Monitoring, verification and fraud prevention (0.3.0)

The requested design: the Android app is the only place SMS monitoring is configured, the server is the only decider of
payment status, and evidence, fingerprinting, risk scoring, quarantine, a device and fraud-review surface and real tests
are added. Full detail is in `docs/implementation-report-0.3.0.md` and `docs/monitoring.md`.

- Phase 0: complete. Fixed a pre-existing bug: nullable `merchants` profile columns were scanned into non-pointer strings,
  so `CreateMerchant` always failed and two DB integration tests failed. They pass now.
- Phase 1: complete. `000004_monitoring_core` (mirrored into Supabase) adds `provider_catalog`, `trusted_senders`,
  `sms_evidence`, `payment_orders`, `fraud_events`, `restricted_identifiers` and `audit_logs`; extends `devices` and
  `transactions`; widens the provider checks to include `rocket`; and backfills from `allowed_senders` and
  `verifications`. `000005_verify_results` widens the stored result set.
- Phase 2: complete. A per-provider parser registry for bKash, Nagad and Rocket, in Go and in the Rust core
  (`swippayParse(provider, body)`); one provider's wording is refused for another.
- Phase 3: complete. Trust is canonical in `trusted_senders`, written only by a signed device request or a server
  administrator. `POST`/`DELETE /v1/allowed-senders` now return 403 and are audited, and every device write bumps
  `config_version` and appends an `audit_logs` row.
- Phase 4: complete. `internal/fraud` fingerprints payments, detects duplicates and cross-merchant reuse, matches orders
  and scores eleven risk signals into allow / review / quarantine. `verify` became the state-machine decider and
  `message` writes evidence for SMS that arrives before any order exists.
- Phase 5: complete. Dashboard summary, transaction detail, orders, review, evidence, fraud events, restricted
  identifiers, audit logs and the provider catalog. Every statistic comes from a real query.
- Phase 6: complete. Shared web primitives, Overview and Fraud review panels, a read-only trusted sender list with the
  configuration history, a transaction detail view, deep-linkable sections and the warm-neutral token shift.
- Phase 7: complete. A `READ_SMS` inbox reader that projects only the address and date columns, the sender picker with
  "Set to Trusted List", a trusted-sender management screen, the device-summary home screen, and the provider parser
  chosen from the originating address.
- Phase 8: complete. Go unit and DB integration tests, 27 end-to-end scenarios, `docs/monitoring.md`, updated
  `docs/api.md`, `docs/security.md` and `docs/decisions.md`, and the implementation report.

### Verification performed (0.3.0)

- `gofmt -l .` and `go vet ./...` are clean, and `go test ./...` passes.
- The PostgreSQL-backed store and integration tests pass with `swippay_TEST_DATABASE_URL` set. `scripts/test.sh` now
  runs them instead of only the two originally named tests.
- `scripts/e2e.mjs` passes **27/27 scenarios** against a running API on real PostgreSQL 16.4, twice in a row and again
  after the database was recreated. It covers the website sender refusal (403 plus audit row), pairing and code reuse,
  unsigned and malformed device requests, device-owned trust with version bumps, a trusted bKash payment and its
  idempotent replay, concurrent claims, amount mismatch, not found, the untrusted lookalike, provider-from-address,
  identical retry versus changed duplicate, one-transaction-one-order, Nagad and Rocket, unreadable messages, OTP
  refusal, nonce replay, pausing and resuming a sender, a reference mismatch that restricts the payer, the
  restricted-payer review gate (approval refused without an independent reference), merchant isolation, cross-merchant
  reuse, the dashboard/evidence/order/fraud reads, the read-only provider catalog, review and payload validation, and
  webhook validation, saving and rotation.
- `npm run lint` and `npm run build` pass, `cargo test` passes (13 tests), and `./gradlew :app:assembleDebug` builds.

### Bugs fixed in this pass

- The Android SMS receiver accepted only `bkash` and `nagad`, so a trusted Rocket sender's messages were silently
  dropped before parsing. It now accepts every provider the catalog and parsers know.
- The About and More screens hardcoded "Version 0.1.0"; both now use `AppInfo.VERSION_LABEL` (`0.3.0`).

### Release (0.3.0)

- The signed release APK (versionCode 3, versionName 0.3.0, signed with the release key `CN=SwipPay`) is published as
  `SwipPay 0.3.0`, with the asset named `swippay.apk` (46,397,261 bytes,
  sha256 `d3b6bac00765c91ad29755aae6f87f8414d27d6ffe0dee6f4a3b0d26ccb957ae`).
  `https://github.com/explorefaith/SwipPay/releases/latest/download/swippay.apk` returns it as `swippay.apk`, so the
  website's download link now resolves to 0.3.0.
- The site already points at that URL (`apps/web/next.config.ts` and `vercel.json` redirect `/download/swippay.apk`), so no
  web change was needed for the release.
- The site is hosted on Vercel (`https://swippay.vercel.app`) and already serves the release:
  `https://swippay.vercel.app/download/swippay.apk` returns `307` to the `latest` release asset, which is the
  0.3.0 `swippay.apk`. A separate `freebuff.site` deployment of an earlier build was answering 404; it is not the
  public site and its configuration and build output have been removed from the project.

## Workspace, roles, two-factor and the payment dashboard

The requested design: a Stripe-quality post-login workspace for a business owner. SwipPay stays
verification-only — it never holds or moves money — so there are no plans, invoices or payouts. Full API
detail is in `docs/api.md`; the search/paging limitation is in `docs/monitoring.md`.

- Phase 1: complete. `000006_workspace` (mirrored into Supabase) adds `merchant_members`, one-time
  `member_invites`, `totp_credentials`, session metadata (`member_id`, `role`, `user_agent`, `ip`,
  last-seen/revoked) and the webhook delivery-log columns. `000007_workspace_queries` adds API key
  scopes/expiry columns and the search and paging indexes. Existing owners, devices, keys and sessions are
  unchanged; a session with no member is the owner.
- Phase 2: complete. Login resolves the owner or a member, sessions carry a role, and writes go through
  `webSettings` (profile, keys, webhook, team) and `webReview` (review, fraud resolution, restriction lift).
  Team invitations are 8-digit one-time codes (SHA-256, seven days); accepting sets the password and signs
  the member in. Two-factor is TOTP (SHA-1, six digits, 30 seconds, one step of skew), refuses a replayed
  step, and issues ten single-use recovery codes. Changing a password ends every other session.
- Phase 3: complete. The dashboard shell has a grouped sidebar, a mobile bottom nav with a **More** entry,
  a ⌘K/Ctrl-K command palette, hash deep links with real history entries, a role chip, and a session guard
  in `proxy.ts`. `useApi` gained an abort, a stale-while-revalidate cache, two cold-start retries and a
  401 redirect. The shared primitives now include Button, Input, Select, Tabs, Table, Drawer, Dialog with a
  focus trap and scroll lock, a Toast that dismisses itself, Pagination, CopyButton and RiskMeter.
- Phase 4: complete. **Home** (range selector, volume/count trends, per-provider and per-state breakdowns,
  success rate, alerts), **Payments** (search, filters, sort, cursor paging, CSV export, a detail drawer
  with the evidence timeline), **Risk review**, **API keys**, **Webhook** (delivery log, replay, test
  event), **Devices**, **Team** (members, roles, invite by one-time code, remove) and **Settings**
  (profile, password, two-factor, sessions). Every number comes from a real query.
- Phase 5: **outstanding.** The hosted API on Render needs its environment checked against
  `.env.production.example` and its migrations confirmed against Supabase, which needs account access.
- Deliberately deferred: API key scopes and expiry exist as columns defaulting to `verify`, but the key API
  does not set or enforce them yet; the Android app is untouched, because devices still bind to the
  merchant; and there is no customer directory, so payer identifiers stay masked rather than browsable.

### Verification performed (workspace)

- `gofmt -l .`, `go vet ./...` and `go test ./...` are clean. The PostgreSQL-backed tests pass with
  `swippay_TEST_DATABASE_URL` set, including the new role, invite, session, TOTP, metrics, paging, CSV,
  team, password, 2FA and delivery-log cases.
- `scripts/e2e.mjs` passes **34/34 scenarios** against a live API on PostgreSQL 16.4: the original 27 plus
  cursor paging/search/sort/date windows, the metrics buckets and their totals, the CSV exports, an invite
  with viewer role denial and removal, two-factor enrolment with single-use codes, password change with
  session revocation, and the webhook delivery log and replay. Its header notes that registration is
  limited to five per IP per hour in memory, so a repeat run needs a fresh API process.
- `npm run lint` and `npm run build` pass. A Playwright pass at 1280, 390 and 360 passes **50/50 checks**:
  every section and settings tab, the 2FA setup/confirm/disable flow driven with real TOTP codes, the
  palette and Back, the drawer's focus trap and scroll lock, the mobile More entry, and Urdu RTL with no
  horizontal overflow. Screenshots were reviewed.

### Bugs fixed in this pass

- `useApi.setError("")` cleared the cached data as well as the message, so a panel that cleared an error
  before a mutation blanked to a skeleton and never refetched; saving the webhook and starting 2FA both hit
  it. It now keeps the loaded data.
- A `.stack` grid item defaulted to `min-width: auto`, so the nowrap payment and team tables widened the
  whole page on a phone instead of scrolling inside `.table-wrap`.
- The payment drawer put several children straight into the `.timeline` row, which pushed them into the
  12px marker column; each row now holds its single `.timeline-body` cell.
- Removed the unused `OverviewPanel`, which `HomePanel` replaced.

### Release (0.3.1)

The 0.3.0 app could not pair a real phone. That commit set `ApiConfig.DEFAULT_URL` to
`http://10.0.2.2:8080`, which is how an emulator reaches the developer's own machine: a physical phone
cannot reach it, the pairing screen had no field to change it, and the failure surfaced as the app's
generic "Could not pair this phone. Check the server connection." No phone could upload an SMS
afterwards either, so `/v1/verify` answered `not_found` for every real payment. The two Honor X9C
pairings on the live account date from the 0.2.0 build and are both revoked, which is why the dashboard
reported `no_device`.

- `ApiConfig.DEFAULT_URL` is the production proxy, `https://swippay.vercel.app/backend` again, and
  the emulator address is a separate `ApiConfig.EMULATOR_URL` used only for local work.
- The pairing screen shows the address under **Server address** and validates it, so a wrong or moved
  server is fixable from the app instead of needing another build.
- Published as **SwipPay 0.3.1** (versionCode 4, versionName 0.3.1) with the asset named `swippay.apk`,
  46,397,261 bytes, sha256 `be4f52f8ef635414879d9980020dc72a1d5266bd7e5867676534c562445d613b`, signed
  with the same `CN=SwipPay` key as 0.3.0, so it installs as a normal update. It is the latest release, so
  `https://swippay.vercel.app/download/swippay.apk` serves it.
- `docs/setup.md` now records how release signing actually works (`android/key.properties` when present,
  otherwise the debug key) and that `10.0.2.2` must never be a release default.

### Release (0.3.2)

0.3.1 fixed pairing, but the trust list still refused every change with "device signature is invalid".
The Kotlin client signed the whole URL path, so through the site it signed
`/backend/v1/device/trusted-senders`, while the Next proxy strips `/backend` and the server checks
`/v1/device/trusted-senders`. A throwaway device signed three ways proved it:

| signed path | endpoint | result |
|---|---|---|
| `/v1/device/trusted-senders` | the API directly | 200 |
| `/backend/v1/device/trusted-senders` | through the site proxy | 401 device signature is invalid |
| `/v1/device/trusted-senders` | through the site proxy | 200 |

Every app call that goes through the Kotlin client was affected (adding a sender, the sender list, the
device summary). The Rust upload path already signed the path explicitly, so SMS uploads and heartbeats
were never affected — which is why only the trust list looked broken. The emulator address hid this during
development, because `http://10.0.2.2:8080` carries no prefix, so the signed path matched the server's by
accident.

- The Kotlin client now signs the path after the configured base.
- The device middleware logs which check failed while keeping the reply deliberately vague, because a wrong
  clock and a wrong signed path are indistinguishable from the app.
- Published as **SwipPay 0.3.2** (versionCode 5), signed with the same key, sha256
  `24306d323bdab21daff9199b214cb627ea4a13989824642dd699202052ab287c`.

## Sender sync, the inbox import and the provider marks (0.3.3)

The report was: a sender trusted in the app does not appear on the website, its messages never sync —
especially the ones already on the phone — and the provider marks are wrong. Reading the code found
five separate causes rather than one.

- The mark was missing twice over. `ProviderLogo` asked for `/brands/<provider>.svg`, but
  `public/brands/` held only its README, so every mark took the `onError` path and rendered a coloured
  initial. The repository named in the report ships the artwork as both PNG and SVG; the SVG files are
  1.6–5.6 MB autotraces and Next's image optimiser refuses SVG unless `dangerouslyAllowSVG` is set, so
  they could not have been used even had they been installed. The PNG set is now in `public/brands/`,
  the component asks for `.png`, and a provider it does not know still falls back to the initial. The
  orphaned duplicate copy under `public/logos/` is removed.
- `trusted_senders.message_count` and `last_seen_at` were never written. `TouchTrustedSender` had no
  caller anywhere, so every row reported **0** messages and a null last-seen, and the dashboard's
  sender page refuses to open a history whose count is zero — so a sender looked permanently empty
  while its messages were stored. Both are now derived from the sender's `sms_evidence` rows, so the
  number on the page is the number of messages that exist. The dead function is gone; the columns stay
  in the schema but are no longer read.
- The trust write was timing out. The Kotlin client allowed fifteen seconds while the API's free host
  takes the better part of a minute to wake and the site proxy in front of it budgets sixty. That path
  had no retry at all, and the failure was rendered on the screen *behind* the open sheet, so a failed
  save looked like a save that did nothing. The client now allows 75 seconds to read, retries a
  transient failure twice (each attempt signing itself, so a retry carries a fresh nonce), reports the
  real HTTP status when a gateway answers with HTML, and shows the error inside the sheet with a
  **Try again**.
- The provider was guessed. `SenderInbox.providerForAddress` matches an address against
  `provider_catalog.sender_addresses`, which the migration itself labels unverified placeholders
  (`ARRAY['bkash','bKash']`); a real shortcode such as `16247` never matches, so the picker silently
  fell back to a default of bKash. A Nagad sender would then be trusted as bKash and every one of its
  messages refused by the bKash parser. The default is gone: an address the catalog cannot name is
  listed as *needs your provider choice*, and **Set to Trusted List** stays disabled until every such
  address has an answer.
- Nothing ever read the phone's older messages. SMS entered only through the `SMS_RECEIVED` broadcast
  and the inbox reader projects the address and date columns alone, so a message that arrived before
  its sender was trusted existed only on the phone. Trusting a sender now imports the last
  `SenderInbox.importLookbackDays` (30) days for exactly those addresses. The address column is read
  first, so an address the merchant did not trust never has its text loaded; a message that looks like
  a credential is dropped by the same shared `PaymentParsing.SENSITIVE` pattern the live receiver uses;
  and what survives is queued into the same `QueueStore`, so an imported message takes the same upload
  path, retry and backoff rather than a second way in. `TrustedSendersScreen` shows the result and
  offers **Import again**, because an automatic import that comes up short has to be runnable twice.

The server accepts a `received_at` up to `swippay_MESSAGE_MAX_AGE_DAYS` (default 31) old so an imported
message is not refused on arrival. The old bound was a hardcoded 30 days, which rejected a message at
exactly the app's lookback edge by a few milliseconds.

### Verification performed (0.3.3)

- `gofmt -l`, `go vet ./...` and `go test ./...` are clean. The PostgreSQL-backed suites pass against a
  local PostgreSQL 16.4 (`scripts/dev-postgres.sh`), including the new
  `TestTrustedSenderCountsComeFromEvidence` (two messages for one address count 2; another address,
  another provider and another merchant do not), `TestDeviceMessageAgeWindow` (an hour old and the full
  30 days are accepted; 32 days and ten minutes in the future are refused) and
  `TestDeviceMessageAgeWindowIsConfigurable`.
- `scripts/e2e.mjs` passes **37/37** on a live API and PostgreSQL, up from 34: a retried trust write
  does not duplicate the row, a message thirty days old is accepted while forty is refused, and the
  sender list reports the messages a sender produced — including that an idle sender reports zero and a
  null last-seen. Run against the pre-change binary, those two new data scenarios failed there, which
  is what they are for.
- `npm run lint` and `npm run build` pass. The site was then driven in a real browser against a local
  API: the marks load (`naturalWidth` 32, `complete` true, served through the optimiser at 471 bytes
  where the SVG path used to be refused), the trusted-sender table shows `bKash 3 / 3 min ago` and
  `Nagad 0 / Never`, and opening bKash lists all three messages with their amounts, one of them thirty
  days old.
- The Android app was run on an API 35 x86_64 emulator against the local API. It paired by typing the
  eight-digit code and the server address, granted its permissions, listed the inbox senders, marked
  the addresses the catalog does not know as *needs your provider choice*, kept the save disabled until
  one was chosen, then trusted `16247` and — with no further input — read the two messages already in
  the inbox and uploaded them (`POST /v1/device/messages 201` twice, 41–62 ms). The site's page then
  showed that sender with **2 messages, 25 min ago**, both TrxIDs listed under it.

### Bugs fixed in this pass

- The picker never re-read the inbox after the permission was granted from inside it, so the address
  list stayed empty until the sheet was closed and reopened — which reads as "there are no senders".
  It now scans as soon as the permission is granted.
- The picker sheet could not scroll. Adding the per-address provider choices made its content taller
  than a phone and pushed **Set to Trusted List** off the screen with no way to reach it.
- The inbox row kept saying *needs your provider choice* after the merchant had chosen one.

## Payment verification without a reference match

Verification compared the order's reference with the reference inside the SMS, and a difference was a
`high` signal worth 30 points: it sent the payment to `UNDER_REVIEW` and, because a high signal
quarantines, **restricted the payer**. Reading what the two values actually were shows the check
could not work: `verify` stores the merchant's own `order_id` as the order reference
(`UpsertOrder`, `service.go`), while the message reference is whatever the provider wrote in the
receipt. A checkout's `CHECKOUT-…` order id never appears in a bKash SMS, so genuine, correct
payments were being held — which is exactly what the seller reported while testing the checkout page.

The comparison is gone. The amount check is untouched and is still enforced twice, in the decision
switch and inside `ClaimVerification`'s transaction, so a Tk 1 payment still cannot settle a
Tk 10,000 order.

- `internal/fraud`: removed the `invalid_reference` signal and `referenceMatches`, and removed the
  `OrderReference`/`Reference` inputs so the comparison cannot come back by accident. `normalize` stays
  — `Fingerprint` uses it.
- `internal/verify`: stops passing the two references. The order still stores its `reference` as
  metadata; nothing reads it for a decision.
- `store.FraudInvalidReference` stays because events written before this change still carry the value
  and the dashboard lists them.
- The reference signal was also the only automatic trigger that restricted a payer from a single
  payment. `repeated_suspicious` (three or more recent events for the payer) still quarantines and
  restricts, and the e2e suite now proves that path instead of the one that was removed.

### Verification performed

- `gofmt -l`, `go vet ./...` and `go test ./...` pass against PostgreSQL 16.4. The rewritten
  `TestDifferentReferenceStillVerifies` asserts `verified` with no fraud event and no restriction;
  `TestAmountMismatchGoesToReview` and `TestAmountMismatchIsRejected` still hold the amount line.
- `scripts/e2e.mjs` passes **37/37**: a differing reference now verifies, three flagged payments
  restrict the payer, the review gate still refuses an approval without an independent reference, and
  the restriction is lifted after the approval.
- The checkout demo no longer sends the first twelve characters of the live API key to the browser
  through `/api/config`; it was never used by the page and contradicted the file's own header.

## Hosted checkout and printable receipt

The second half of the checkout work: a shop can now put SwipPay's own payment window on its page,
instead of collecting the TrxID itself. The buyer pays, types the TrxID from the SMS into SwipPay's
window, and gets a receipt they can print or save as a PDF.

The security model is one new idea: **a publishable key**. Until now every `plx_` key was
effectively full-power because `api_keys.scopes` existed but nothing read it (`000007`). A
publishable key (`pk_`) carries `checkout` and nothing else, so the key a merchant embeds in their
shop can open a checkout window and cannot verify a payment, read a setting or touch a device. A
secret key is refused at the checkout endpoint with 403, so a server key that ends up in HTML does
not silently work.

The second idea is that the **browser never states the amount**. `POST /v1/checkout/sessions` takes
the order and the amount from the merchant's server, stores them, and answers with a token that
stands for exactly that pair. The popup only ever sends a TrxID back. Editing the page, or typing
into the console, cannot ask for a cheaper payment: the amount is compared with the payment that
actually arrived, and a mismatch closes the session as `FAILED`.

- `000009_checkout` (mirrored into `supabase/`) adds `checkout` to the scope vocabulary and the
  `checkout_sessions` table. Only the SHA-256 of a token is stored, so a database read cannot replay
  a live checkout link.
- `middleware.go` now enforces scopes: `plx_` needs `verify` on `POST /v1/verify`, `pk_` needs
  `checkout` on `POST /v1/checkout/sessions`. Both are refused at the other's endpoint.
- `store/checkout.go` and `httpx/checkout_handlers.go` implement create, public read and the buyer's
  verify. The verify reuses `verify.Service` — there is no second decision path — so the amount and
  the TrxID rules apply unchanged.
- `apps/web/app/checkout/[token]` is the public page: amount, provider choice, one TrxID field, then
  the outcome and the receipt. `@media print` prints the receipt alone, through the browser's own
  print-to-PDF, with no PDF library.
- `apps/web/public/swippay.js` is the embed snippet: `SwipPayCheckout.open({ key, amount, orderId })`,
  a modal by default or a popup, with `onResult`, `onOpen`, `onError`, `autoClose` and a `close()`
  handle. A blocked popup falls back to the modal.
- `next.config.ts` overrides two headers for `/checkout/*` only: `frame-ancestors *` and
  `Cross-Origin-Opener-Policy: unsafe-none`. `X-Frame-Options` left the site-wide list because it
  cannot be overridden per route and CSP's `frame-ancestors` supersedes it; `frame-ancestors 'none'`
  remains for every other page.
- `app/backend/[...path]/route.ts` answers the one cross-origin preflight a shop's page needs. Only
  `POST /v1/checkout/sessions` is open to any origin, it sends no credentials, and every other path
  still refuses an OPTIONS request.
- The dashboard's **API keys** panel creates either kind of key and names what each one may do.

### Two verification bugs found on the way

Both sat directly on the checkout's path, and both were found by writing the test that should have
passed and watching it fail.

1. **A `not_found` order could never verify afterwards.** The first ask before the SMS arrived stored
   a `not_found` result, and `ClaimVerification` then short-circuited on it for ever — returning
   `not_found` while setting the order to `REJECTED`. A real buyer reaches this constantly: they type
   the TrxID as soon as they have paid, and the phone may not have uploaded the SMS yet.
   `not_found` is now provisional: `RecordVerification` lets the first real outcome replace it,
   `VerificationResult` treats it as absent, and `ClaimVerification` ignores it under its lock.
2. **An identical retry that crossed a second boundary looked like a new payment.** The fingerprint
   included `occurred_at`, which falls back to the moment of receipt when the message has no date of
   its own — so the phone's ordinary retry stored a second evidence row, and cross-merchant reuse
   could never fire for exactly the messages that lack a timestamp. The receive time is no longer
   part of the identity; a timestamp the message itself states still is. The e2e suite caught the
   flip side too: it hard-coded one Rocket TrxID (`1234ABCD`), so a second run was legitimately the
   same payment claimed by another account. The test now uses a unique TrxID, which is what it meant.

### Verification performed

- `gofmt -l`, `go vet ./...`, `go test ./...` pass against PostgreSQL 16.4, including the new
  `TestCheckoutScopesAreEnforced`, `TestCheckoutSessionLifecycle`,
  `TestCheckoutAmountMismatchFailsTheSession`, `TestExpiredCheckoutSessionIsRefused`,
  `TestUnknownCheckoutTokenIsNotFound`, `TestOrderVerifiesAfterTheMessageArrives`,
  `TestAmountMismatchReplacesAnEarlierNotFound` and `TestIdenticalRetryIsIdempotentAcrossTime`.
- `scripts/e2e.mjs` passes **39/39**, adding two scenarios: a publishable key opens a session while
  both keys are refused at each other's endpoint, and a buyer's TrxID goes `not_found` → `verified`
  → receipt, with a replay answered 409 and a wrong amount closed as `FAILED`.
- The web app passes `tsc --noEmit`, `eslint` and `next build`.
- Real Chromium, driven over CDP: the wrong TrxID shows "we have not received a payment yet" and
  leaves the session open; the right one shows `Payment verified` with the receipt (payer masked);
  a reload still shows the receipt; at 390×844 the form and the receipt lay out for a phone; with
  print media emulated only the receipt is printed; and on a page served from a second origin the
  snippet opened the modal in an iframe, the buyer verified inside it, the parent page received
  `status: "verified"` through `postMessage`, and the modal closed itself.
- `~/Desktop/swippay-checkout` gained a `/hosted` page that drives the same snippet, so the phone test
  can use the hosted path once the site deployment carries it.

### Deployed

Pushed to `main` and both hosts rebuilt. Checked on the live site and API without writing anything:
`POST /v1/checkout/sessions` answers 401 (the route is there, no key was sent) instead of the old
404; `GET /v1/checkout/sessions/<unknown>` answers 404 rather than 500, which is only possible if the
API's startup migration created `checkout_sessions`; `/checkout/<token>` is served with
`frame-ancestors *` and `Cross-Origin-Opener-Policy: unsafe-none` while the rest of the site still
sends `frame-ancestors 'none'`; the snippet's preflight answers 204; and `/swippay.js` is served.

The one step left is the phone test from the plan, which needs a real publishable key: create one in
the dashboard's **API keys** panel, put it in `~/Desktop/swippay-checkout/.swippay-publishable-key`, and
open `/hosted` on the phone against the live site.

## Sign-in and sign-up without the wait

Signing in could take close to a minute, and almost none of it was the sign-in. The API runs on a
free host that sleeps when idle, so the first request after a quiet period paid for the host to wake
— up to a minute in the proxy's own `maxDuration` — while the password check itself is about a second
(Argon2id at m=64MiB, t=2). Two smaller waits sat behind it: the dashboard asked "who am I?" again
after login had just answered it, and the submit button sat silent, showing only "Working...", while
either of those ran.

- `lib/warm.ts` pings `/backend/health` once per page load, fire-and-forget, from `ApiWarmup` in the
  root layout. A visitor spends far longer reading the landing page and typing than the server takes
  to wake, so the cold start is now paid in the background, before the click.
- Intent warms harder: hovering, focusing or touching a sign-in / create-account link (`WarmLink`,
  `SiteHeader`), opening an auth form, and typing (`warmOnIntent` on the form) all start the same
  ping. The auth submit also calls it, with `keepalive` so the ping survives the navigation that
  follows a successful sign-in.
- If a request still runs longer than 1.2 seconds, the button says "Starting the server…" instead of
  spinning silently. It clears the moment the request settles, success or failure.
- Login and register return the signed-in account. `seedApiCache("/v1/auth/me", ...)` stores it, and
  the dashboard reads merchant, role and error from that shared cache during render — so the shell
  paints instantly and only refreshes in the background. The three overview requests are prefetched
  while the navigation is in flight.
- The register wizard warms the API on the last steps and prefetches `/v1/auth/me`, which is the
  moment a visitor is about to create the account.

### Verification performed

- `tsc --noEmit`, `eslint` and `next build` pass.
- Real Chromium, warm API: submit to a visible dashboard is **638 ms**, and the network log shows
  **zero** `/v1/auth/me` requests during sign-in — the account came from the login response.
- A cold API is still slow on the very first hit (that is the host waking, not the code), but the
  warm-up starts that wake on page open and on link intent, before the visitor has typed anything.

## Error pages

A mistyped address or an old bookmark used to land on Next's unstyled default, which on a payments
site is the worst place to leave someone: their first thought is that something happened to their
money. There are now three boundaries, all drawing the same card:

- `app/not-found.tsx` for a missing route. It is a Server Component, so the words arrive in the
  visitor's own language without shipping a dictionary to the browser.
- `app/error.tsx` for a page that throws while rendering. It shows the digest when Next provides one,
  because that is the only thing that lets a report be matched to the server's log, and it offers
  `retry`.
- `app/global-error.tsx` for a failure in the root layout itself. It brings its own `<html>`, `<body>`
  and inline styles, and stays in English, because the provider that would translate it is what
  broke.

The card says what did *not* happen — nothing was charged, nothing was lost — and carries its own
navigation (front page, dashboard, sign in, policy), since the reader who typed the wrong address has
no idea where else to go. It follows the site's paper metaphor: one red margin rule down the page, the
code in the pen colour with a hand-drawn underline, and the aside in the handwriting face.

The strings are in all five languages; `error.*` keys were added to every dictionary, and the type of
`DictKey` makes a missing translation a compile error. Urdu is the RTL check: the margin rule, the
alignment and the handwritten note's tilt all flip, which the stylesheet does with logical properties
plus one `html[dir="rtl"]` rule for the rotation origin.

### Verification performed

- `tsc --noEmit`, `eslint` and a clean `next build` pass; `/nope` answers 404 with the new page.
- Real Chromium at 1280×900 and 390×844, in English, Bangla and Urdu: the card lays out, stacks its
  buttons on a phone, and mirrors in RTL.
- A temporary throwing route proved the error boundary renders (it was removed before the commit).
  The digest, the reference line and the note appear in the right order — the note used to say "quote
  the reference above" while the reference sat below it.

## Account recovery and the 0.4.0 review pass

A forgotten password used to be the end of an account, its devices and its payment history: there was no
verification, no reset and no mailer. This pass adds the way back in, then reads the rest of the code the
way an attacker would and fixes what it finds.

### Account recovery

- `000010_account_recovery` (mirrored into Supabase) adds `email_verified_at` to `merchants` and
  `merchant_members`, and `auth_tokens`: SHA-256 of the token only, single-use, expiring, and bound to
  a purpose. A verification token cannot reset a password because the purpose is part of the consume
  query, not a hint the caller passes along.
- `POST /v1/auth/forgot-password` answers identically for a known account, an unknown one, a malformed
  address and a rate-limited one, and sends one mail only when there is something to send.
- `POST /v1/auth/reset-password` sets the password, ends every session for that principal (owner or
  member, not the whole merchant), and marks the inbox verified because receiving the link proved it.
- `POST /v1/auth/verify-email` spends a verification token; `POST /v1/auth/resend-verification` needs a
  session and CSRF and supersedes any older live link.
- `internal/mailer` speaks plain SMTP with the standard library: port 465 uses implicit TLS, anything
  else negotiates STARTTLS, a relay that will not do TLS is refused rather than sent a password, and TLS
  1.2 is the floor. In development the link is logged instead of sent, which is what made the browser
  test below possible without a mailbox.
- Verification is soft. The account and payments work; the dashboard shows a dismissible strip that can
  resend the link, and it disappears when `/v1/auth/me` (or the login response) says the inbox is proved.
- The web app has `/forgot-password`, `/reset-password` and `/verify-email`, a "Forgot password?" link
  on sign-in, and the banner. All strings are in the five dictionaries; `DictKey` makes a missing one a
  compile error.

### Review pass (the P0s)

- Webhook SSRF became an `IsGlobalUnicast` allowlist instead of a denylist of ranges that looked
  internal, so carrier-grade NAT (`100.64.0.0/10`), the documentation and benchmarking ranges and
  `240.0.0.0/4` are refused. The stored URL is checked again immediately before the request, and the
  relay connection has a TLS 1.2 floor.
- A delivery that cannot succeed (undecryptable secret, unbuildable request, URL that no longer passes)
  is finished as failed rather than left due, so the worker cannot spin on it for ever.
- Release builds fail closed without `key.properties` instead of quietly falling back to the debug key,
  and `scripts/verify-apk-signature.sh` checks the signer against the expected certificate before an
  APK can be published. The emulator's cleartext exception moved to `src/debug`, so release builds have
  no cleartext exception at all.
- `.gitignore` now covers keystores and generic environment files, not just the exact `key.properties`
  path. `.github/workflows/ci.yml` runs formatting, vet, unit tests, PostgreSQL integration tests,
  `govulncheck`, the web typecheck/lint/build and a history secret scan; Dependabot is configured.
- `docs/security.md` was corrected where it claimed `READ_SMS` never reads a body (the trusted-sender
  import does, which is what that feature is for) and now records the review findings.
- `server/testdata/corpus/cases.json` and `TestCorpus` give the bKash, Nagad and Rocket patterns one
  place where wording is pinned; `docs/parser-corpus.md` says how a real, anonymized message is added
  and why a case is not evidence until it is `"source": "real"`.

### Defects found and fixed while verifying

1. **The login response lacked `email_verified`.** The dashboard seeds its account cache from that
   response, so a freshly signed-in, unverified account showed no banner until a full reload — the
   exact user the banner exists for. The field is now in the login response, and
   `TestLoginReportsEmailVerification` pins both states.
2. **Expired recovery tokens were never cleaned up.** Every forgot/resend request added a row that
   stayed for ever. The retention job now removes tokens expired for more than a week (a short grace
   for investigating an incident) and reports the count. The existing retention test now covers both
   an old and a recently expired token.
3. **The fail-closed keystore check broke every debug build.** The check lived in the release signing
   config, which Gradle evaluates for every variant, so `assembleDebug` — including `scripts/test.sh`
   and CI — failed on a machine with no release key. It is now a check task wired into the release
   packaging tasks only: debug builds configure and run without a key, and a release build stops with
   the setup instructions before producing anything.
4. **`verify-apk-signature.sh` could not run `java`.** It exported `JAVA_HOME` but apksigner's launcher
   execs `java` by name, so the check failed with "java: not found" on a machine where Java is only
   reachable through `JAVA_HOME`. `$JAVA_HOME/bin` is now on `PATH`; the script was then run against
   the existing release APK and reported the documented certificate.
5. **Forgot-password had a timing oracle.** The handler sent the mail inside the request, so an
   existing account waited for SMTP while an unknown one returned at once — a slow relay made the
   difference seconds long, and the comment above the handler claimed the opposite. The token is still
   created in the request, but the response is written first and the mail is sent from a detached
   goroutine. Registration's verification mail got the same treatment, so sign-up does not wait for a
   relay either. The tests now poll a locked capture mailer instead of assuming a synchronous send.
6. **`MAIL FROM` carried the display name.** The setup docs recommend
   `swippay_MAIL_FROM=SwipPay <you@gmail.com>` so the From header reads well, but the mailer passed the
   same string to `MAIL FROM`, producing `MAIL FROM:<SwipPay <you@gmail.com>>` — a malformed command a
   relay rejects. The header keeps the name; the envelope now unwraps the bare address, with a test
   for the documented forms.

`docs/setup.md` was also corrected: it still promised the debug-key fallback and said the release
network config allowed cleartext, both of which this pass changed. `key.properties.example` and the
setup docs now include `expectedCertSha256`, without which the new publish check refuses the APK.

### Verification performed

- `gofmt -l` and `go vet ./...` are clean, and `scripts/test.sh` (Go, web build and the Android debug
  build, Rust tests) passes end to end.
- `go test ./... -count=1` passes with
  `swippay_TEST_DATABASE_URL` against PostgreSQL 16.4, including the new recovery, forgot-password
  enumeration, member-reset, resend and login-flag tests, and the extended retention test. The
  recovery tests also pass under `go test -race`, which the detached sends made worth running; the
  capture mailer is locked for the same reason.
- `tsc --noEmit`, `eslint` and `next build` pass; the three new routes are in the build output.
- `scripts/e2e.mjs` passes **40/40** against a live API on the same database, adding a scenario that
  proves known, unknown and malformed addresses get the same answer, that a new account is flagged
  unverified, that resend needs a session, and that rubbish tokens are refused.
- Real Chromium, against the dev server and live API: forgot-password gives the conditional answer;
  the logged reset link opens, sets a new password, and the old password stops working; signing in with
  the new one reaches the dashboard; an unverified account shows the banner after login (this is where
  defect 1 surfaced), the resend answers "Sent", the verification link flips the page to "verified",
  and the banner is gone back on the dashboard.
- Gradle 8.9 with Java 21: `assembleDebug --dry-run` and configuration succeed with no key; the release
  keystore check fails with the instructions and no key; `assembleRelease --dry-run` succeeds with the
  key, and the check task is in the release graph. The app now reports `0.4.0` (versionCode 7), and the
  merged debug manifest was checked to confirm it.
- `scripts/verify-apk-signature.sh` ran against the existing `app-release.apk` and reported
  `075dff52…3df5` — the certificate `docs/setup.md` records — so the check works on a real artifact,
  not only on the no-key failure path.
- Not verified: a real SMTP relay (development logs the mail), a real provider message in the corpus,
  and the APK build/device run (unchanged from the environment limitations below).

## Verification performed

- Go formatting and `go vet` pass.
- Go unit tests pass.
- A real PostgreSQL 16 instance was started with a standalone embedded PostgreSQL test tool.
- The PostgreSQL concurrency test passed three consecutive runs: one verified, one already_used.
- The PostgreSQL retention test passed: an expired raw SMS row was deleted and a fresh row remained.
- The API was built and run on `127.0.0.1:8080` against real PostgreSQL.
- `scripts/e2e.mjs` passed: register, session, allowed sender, case-insensitive duplicate sender,
  API key, pairing, signed fake SMS upload, verify, repeat verify, two simultaneous claims, amount
  mismatch, not found, pairing-code reuse, OTP rejection, nonce replay, invalid device ID, private
  webhook rejection, webhook save and secret rotation.
- Raw message rows were checked as ciphertext and did not contain the uploaded SMS text.
- Next.js ESLint passes and the production build succeeds.
- The site was checked with Playwright at 1280px, 390px and 360px. No horizontal document overflow was
  found. The landing, notebook, policy, auth and dashboard were visually reviewed.
- Registration and login worked through the browser form. An empty account reached the dashboard
  and signed out. All dashboard sections worked through the Next.js API proxy.
- A review pass replaced repeated dashboard fetching with one hook, removed unused fields and
  methods, rejected malformed device IDs, made sender uniqueness case-insensitive, and checked the
  webhook form again in the browser. No console errors or horizontal overflow appeared.
- `scripts/webhook-e2e.mjs` passed against a temporary public HTTPS receiver: both signatures
  verified, the first `500` retried after 84 seconds, both attempts used one delivery ID, and the
  database recorded attempt 2 with status `200` and a delivery time.
- `npm audit --omit=dev` reports zero vulnerabilities on the installed web dependencies.

### Runtime pass (desktop browser and Android emulator)

- `npm run build` passes for the web app.
- The register flow was driven in a real browser: an empty step is rejected, optional steps can be skipped, the password
  reveal button switches the field between `password` and `text` with matching `aria-label`/`aria-pressed`, going back
  keeps the entered values, and the page has no horizontal overflow at 390px.
- The Android debug APK was built and installed on an x86_64 API 35 emulator with a seeded device:
  - PIN setup asks for the same 4-digit code twice, the app opens locked after a restart, five wrong codes start the
    30-second lockout with a live countdown, and the correct PIN unlocks once the lockout ends. Failed attempts persist
    between attempts.
  - With a fingerprint enrolled on the emulator, first launch offers the phone's own biometric instead of a PIN. Enabling
    it shows the system prompt titled "Unlock SwipPay", a simulated fingerprint unlocks, and after a restart the gate
    prompts by itself. Cancelling the prompt leaves "Use PIN instead"; with an app PIN added, the keypad unlocks and
    offers "Use fingerprint or face".
  - The adaptive layout was checked at 320dp (compact, stacked actions) and 411dp (regular, inline actions).
  - Runtime permissions: the onboarding request for SMS and notifications and the scanner request for the camera both
    show the system dialog, return the result to the app and leave it running. The QR scanner screen shows the camera
    preview with its viewfinder and hint.
- Bugs found and fixed in this pass:
  - Runtime permission requests crashed with `Can only use lower 16 bits for requestCode`: `FragmentActivity` rejects
    the request codes generated by the activity-result registry. Permissions now go through
    `ActivityCompat.requestPermissions` with a small fixed code.
  - The PIN keypad jumped down when an error or lockout line appeared; the message now sits in a fixed slot.
  - A failed PIN check could leave the keypad permanently disabled; the busy flag is now cleared in `finally`.
- `androidx.appcompat` is declared explicitly because the launch themes inherit from `Theme.AppCompat`.
- Release 0.2.0 is published on GitHub with the signed APK attached as `swippay.apk`, and the site's
  `/download/swippay.apk` redirects to the latest release asset (checked locally: `307` to the release URL). The APK is
  about 46 MB, so it is served from the release rather than bundled with the site.

## Environment limitations

- Docker is not installed on this machine, so `docker compose up` was not run here.
- The mobile app was not run on a physical phone. The Android SDK was used to build the APK, and
  real SMS reception was not tested.
- The runtime checks used an x86_64 API 35 emulator. A fingerprint was enrolled there and used for the lock gate; face
  unlock and a real device sensor were not tested. The emulated camera cannot see a QR code, so an actual QR decode was
  not exercised.
- No real bKash or Nagad SMS sample was available. All parser data is fake.
- The local test PostgreSQL is a standalone instance (binaries in `/tmp/pgbin`, data in `/tmp/pgdata`, port 5433) started
  by hand rather than a service, and it lives under `/tmp`. A temporary-file cleanup removed it during this work, so it
  was recreated; its `swippay` database is not durable either.
- The bundled PostgreSQL package ships no client tools (`psql`, `createdb`), so the database was created with a small
  throwaway Go program rather than a client.

## Remaining launch risks

- Legal review of the policy and of this service model.
- Real, anonymized bKash, Nagad and Rocket messages for the parser, and a verified provider address list; the catalog
  addresses are still unverified placeholders and every parser stays unconfirmed.
- A separate security audit, including the Android app and webhook worker.
- Shared rate limiting. The per-IP and per-email limits live in the process, so a second API instance counts on its
  own; email verification, password reset and TOTP two-factor exist now (phases 12 and 13).
- A real Android release build and device testing.
- `READ_SMS` is a Play-restricted permission, so distribution is expected to be a sideload or an enterprise install.
- No device attestation, so a modified client can upload text and declare trust for itself.

## Improvement plan pass (0.5.0 work, branch `improvements`)

All phases of `docs/improvement-plan.md` that code can finish were implemented and committed on the
local `improvements` branch (not pushed, not deployed).

- **1.1–1.3 Checkout and alerts.** Checkout copy is translated for all five locales with a language
  picker. The expiry countdown uses the API `server_time`. Receipts can be shared or copied.
  Merchant email alerts cover review-needed payments, new fraud events, offline phones and an
  optional daily summary. Settings → Alerts turns them on or off (default on).
- **1.4 Integration samples.** `docs/integrations/node-verify-webhook.mjs` and
  `docs/integrations/php-verify-webhook.php` verify `X-SwipPay-Signature`. `docs/checkout.md` now has
  Node and PHP server-side checkout session samples. The Node sample was checked against a signed
  test delivery with the same HMAC construction as the server: valid delivery accepted, wrong
  signature rejected, stale timestamp rejected. PHP is not installed here, so the PHP sample was not
  run.
- **2.1–2.2 Shared rate limits and trusted proxies.** Fixed-window counters moved to PostgreSQL with
  an in-memory fallback for tests. `swippay_TRUSTED_PROXIES` limits which proxy forwarding headers
  are believed.
- **2.3 Nonce CSP.** The web proxy sets a per-request nonce CSP; the checkout route keeps
  `frame-ancestors *`. Checked with curl against `next start`: all script tags carried the nonce and
  the header was present.
- **2.4 Key rotation.** Keyring encryptor, `swippay_MASTER_KEY_PREVIOUS`, `cmd/rekey` with
  verify-only and idempotent runs. Identifier-hash caveat documented in `docs/setup.md` and
  `docs/decisions.md`.
- **2.5 Reliability tools.** `/health` now reports database status and worker ticks.
  `scripts/backup.sh` and `scripts/restore-check.sh` were added (shell syntax checked; not run
  because `pg_dump`/`pg_restore` are absent here). `cmd/swippay-admin` adds `ops`, `list-members`,
  `verify-email`, `revoke-sessions` and `reset-totp`, audited as `admin`.
- **2.6 Docs.** `docs/security.md`, `docs/setup.md`, `docs/api.md`, `docs/decisions.md`,
  `docs/checkout.md`, `.env.example` and `.env.production.example` updated.
- **3.1 Multiple webhook endpoints.** Up to 10 named endpoints per merchant, each with its own
  secret and delivery log. Legacy single-webhook calls use the first endpoint. Webhook panel manages
  the list; integration test covers delivery to every active endpoint, rotate, delete and the legacy
  path.
- **3.2 Per-merchant risk thresholds.** `GET/PUT /v1/merchant/risk-thresholds`, audited changes,
  Settings → Risk thresholds. Integration test proves one payment goes to review under defaults and
  verifies after raising the thresholds, and that invalid combinations are refused.
- **3.3 Manual refund records.** `refunds` table, `GET/POST /v1/transactions/{id}/refunds`, refund
  badge and form in Payments, `refunded_paisa` in the ledger. Integration test proves the reference
  is required, a full refund blocks a new order claim, and the transaction state does not change.
- **3.4 WooCommerce plugin.** `integrations/woocommerce/` adds a settings page, a Pay with SwipPay
  button, server-side session creation with the publishable key, polling and an order-status update
  on `VERIFIED`. `checkout.js` passes `node --check`. PHP is not installed here, so the plugin was
  not linted with `php -l` and no manual WordPress walk-through was done.
- **3.5 Daily summary.** One email per merchant per Dhaka day for yesterday, built from real count
  queries, with English and Bangla text, reusing alert settings and the mailer. Integration test
  covers the counts, both languages and the once-per-day rule.

### Checks run in this pass

- `gofmt -l .` clean, `go vet ./...` clean, full Go test suite with
  `swippay_TEST_DATABASE_URL` pointing at local PostgreSQL.
- `npx tsc --noEmit`, `npm run lint` and `npm run build` in `apps/web`.
- `node --check` on the Node sample and WooCommerce JS; Node sample run on signed test data.
- Supabase mirrors for migrations `000012`–`000017` were added.

### Not checked here

- No browser was available: new dashboard tabs, the webhook list, refund form and checkout language
  picker were not visually reviewed.
- PHP is not installed: PHP webhook sample and WooCommerce plugin were not executed or linted.
- PostgreSQL client tools are absent: backup and restore scripts were not run.
- The WooCommerce manual walk-through against WordPress was not done.
- Phase 4 owner actions remain open: real SMS samples, physical phone test, real SMTP relay, legal
  review, external security audit, Play Integrity, Upay provider, production alerting, and the
  email-verification policy decision.
