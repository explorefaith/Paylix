# Paylix progress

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
  (`paylixParse(provider, body)`); one provider's wording is refused for another.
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
- The PostgreSQL-backed store and integration tests pass with `PAYLIX_TEST_DATABASE_URL` set. `scripts/test.sh` now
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

- The signed release APK (versionCode 3, versionName 0.3.0, signed with the release key `CN=Paylix`) is published as
  `Paylix 0.3.0`, with the asset named `paylix.apk` (46,397,261 bytes,
  sha256 `d3b6bac00765c91ad29755aae6f87f8414d27d6ffe0dee6f4a3b0d26ccb957ae`).
  `https://github.com/explorefaith/Paylix/releases/latest/download/paylix.apk` returns it as `paylix.apk`, so the
  website's download link now resolves to 0.3.0.
- The site already points at that URL (`apps/web/next.config.ts` and `vercel.json` redirect `/download/paylix.apk`), so no
  web change was needed for the release.
- **Outstanding:** the live site has not been republished since the redirect was added, so
  `https://paylix-cy7kq8-preview.freebuff.site/download/paylix.apk` still answers 404 while the site root answers 200.
  Publishing needs the Freebuff Sites client: this environment has no `freebuff` CLI and the site is not in the ZCode
  Sites account (`zcode-site list` is empty). See `docs/site-hosting.md`.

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
    it shows the system prompt titled "Unlock Paylix", a simulated fingerprint unlocks, and after a restart the gate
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
- Release 0.2.0 is published on GitHub with the signed APK attached as `paylix.apk`, and the site's
  `/download/paylix.apk` redirects to the latest release asset (checked locally: `307` to the release URL). The worker
  host rejects files above 25 MB, so the APK is served from the release rather than from `apps/web/public/download/`.
  The live site still needs a redeploy from Freebuff Sites to pick up the redirect.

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
  was recreated; its `paylix` database is not durable either.
- The bundled PostgreSQL package ships no client tools (`psql`, `createdb`), so the database was created with a small
  throwaway Go program rather than a client.

## Remaining launch risks

- Legal review of the policy and of this service model.
- Real, anonymized bKash, Nagad and Rocket messages for the parser, and a verified provider address list; the catalog
  addresses are still unverified placeholders and every parser stays unconfirmed.
- A separate security audit, including the Android app and webhook worker.
- Shared rate limiting, email verification, password reset and MFA.
- A real Android release build and device testing.
- `READ_SMS` is a Play-restricted permission, so distribution is expected to be a sideload or an enterprise install.
- No device attestation, so a modified client can upload text and declare trust for itself.
