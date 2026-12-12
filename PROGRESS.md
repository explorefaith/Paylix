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
  offline queue, signed uploads and retry.
- Phase 7: complete. Security review and fixes, docs, screenshots and verification.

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

## Environment limitations

- Docker is not installed on this machine, so `docker compose up` was not run here.
- The mobile app was not run on a physical phone. The Android SDK was used to build the APK, and
  real SMS reception was not tested.
- No real bKash or Nagad SMS sample was available. All parser data is fake.

## Remaining launch risks

- Legal review of the policy and of this service model.
- Real, anonymized bKash and Nagad messages for the parser.
- A separate security audit, including the Android app and webhook worker.
- Shared rate limiting, email verification, password reset and MFA.
- A real Android release build and device testing.
