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

## Remaining launch risks

- Legal review of the policy and of this service model.
- Real, anonymized bKash and Nagad messages for the parser.
- A separate security audit, including the Android app and webhook worker.
- Shared rate limiting, email verification, password reset and MFA.
- A real Android release build and device testing.
