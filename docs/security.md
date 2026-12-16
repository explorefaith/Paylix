# Security

SwipPay is early software. This document describes the controls in the code, the findings from a
self-review, and the risks that remain. It is not a substitute for an independent security audit.

## What is protected

- Account passwords, sessions and API keys.
- The merchant's device secrets and webhook signing secrets.
- Payment SMS content and parsed payment data.
- The integrity of one-TrxID-to-one-order claims.
- The boundary between merchants and between public and internal network addresses.

## Threat model

In scope:

- A remote attacker without an account or API key.
- A merchant trying to read or change another merchant's data.
- A stolen session cookie or API key.
- A stolen or revoked phone.
- Replayed or modified device requests.
- A malicious webhook URL used to reach internal services.
- Forged or replayed webhook deliveries.
- SMS spoofing and malformed payment messages.
- A modified app or a stolen local config trying to add a trusted sender.
- A client trying to set a payment status directly.
- Reusing one payment across two orders or two merchants.
- Accidental leakage through logs, caching or browser APIs.

Out of scope for this MVP:

- A compromised server host, database administrator, or cloud account.
- A rooted phone with an attacker who can read app memory or the SMS database.
- Insider abuse by a future SwipPay operator.
- Legal interception and provider-side fraud.
- Denial of service at the network edge.

## Controls

### Passwords and sessions

- Passwords are hashed with Argon2id (64 MiB, 2 iterations, 2 lanes) and a 16-byte salt.
- Login and invalid-account paths run a dummy Argon2 verification to reduce timing differences.
- Session and CSRF tokens come from `crypto/rand`.
- Only a SHA-256 hash of the session token is stored.
- Session cookies are `HttpOnly`, `SameSite=Lax`, path `/`, and `Secure` when configured.
- Production startup rejects insecure cookies, non-HTTPS public URLs, non-HTTPS CORS origins and the
  public development master key.
- Unsafe dashboard methods need both the session cookie and the `X-CSRF-Token` value stored in the
  session row. Cross-origin requests are rejected.
- Sessions expire after seven days by default. Logout deletes the session.

### Account recovery

- A forgotten password is recoverable by proving control of the inbox: a single-use token, stored
  only as a SHA-256 hash, expiring an hour after it is sent, spent by one conditional `UPDATE` so two
  submissions of the same link cannot both succeed.
- The token carries its purpose, and a consume checks it: a verification link cannot reset a
  password. That separation is the whole reason an inbox is trusted, so it is enforced in the query
  rather than by the caller.
- Requesting a new link supersedes the old one, so an old email cannot be used after a newer reset.
- A completed reset ends **every** session for that principal — the owner's or the member's, not the
  whole merchant — and marks the inbox verified, because receiving the link proved it.
- `POST /v1/auth/forgot-password` answers identically for an account that exists, one that does not
  and a malformed address, and stays identical when the per-address rate limit is hit. Anything that
  varied would make it an account finder. The mail is sent after the response, so a slow or broken
  relay does not make an existing account's answer take longer than an unknown one's either.
- Recovery mail goes out over SMTP from the operator's own relay. Credentials live in the
  environment, never in the repository, and a relay that does not offer STARTTLS is refused rather
  than sent a password over cleartext.
- Expired tokens are deleted by the daily retention job once they have been dead for a week, so a
  history of dead links does not accumulate.
- Verification is soft: an unverified account works and shows a dismissible reminder with a resend
  button. What it cannot do is receive a reset link, which is stated plainly where it matters.

### API keys

- Keys are 32 random bytes, prefixed with `plx_`, and shown once.
- Only a SHA-256 hash and a short display prefix are stored.
- A key is scoped to one merchant, can be revoked, and last use is recorded.
- Verification requires a Bearer key and is rate limited per merchant.

### Pairing and device requests

- Pairing codes are 8 random digits, stored as SHA-256, valid for five minutes, and consumed with a
  conditional update so only one request can use a code.
- Pairing is rate limited by IP. Dashboard code creation is rate limited by merchant.
- Each device gets a separate 32-byte secret, encrypted with AES-GCM at rest.
- Device requests are HMAC-SHA256 signed over method, path, timestamp, nonce and SHA-256 body hash.
- A request more than five minutes from server time is rejected.
- Nonces are unique per device in the database. A reused nonce is rejected.
- A revoked device is rejected before its signature is accepted.
- Every device query resolves the merchant from the authenticated device, not from request input.
- Device secrets are never returned again after pairing.

### Merchant isolation

- Every dashboard read and write includes `merchant_id` from the authenticated session.
- API key and device authentication derive the merchant server-side.
- IDs in paths are parsed as UUIDs before use.
- Cross-merchant transactions return `not_found`; they do not reveal that another merchant has the
  TrxID.

### Payment integrity

- The parser accepts only a received/credited/deposited payment clause.
- The amount is extracted from that clause, not from an earlier balance.
- Sender phone and TrxID are required.
- OTP, PIN, one-time code, verification code, passcode and password messages are rejected before
  storage.
- Only parsed messages create transactions.
- Transactions are unique per merchant, provider and TrxID.
- A claim locks the transaction row and updates the claim inside the same database transaction as the
  verification record.
- An advisory lock serializes concurrent calls for the same merchant and order.
- Two simultaneous claims for different orders produce exactly one `verified` and one
  `already_used`.
- Repeating an order returns the stored result.

### Monitoring trust, evidence and fraud

- **Trust has one source of truth.** `trusted_senders` is written only by a signed device request, a
  server administrator or the one-time migration. `POST`/`DELETE /v1/allowed-senders` now return
  **403** and are audited as `trusted_sender.web_write_refused`, so the website cannot widen trust.
  A modified local app config cannot add a new sender either: the server rechecks its own list.
- **The originating address decides the provider**, never the message text, so a body that names a
  different provider is not trusted.
- **Evidence before status.** Every claim writes an `sms_evidence` row that records the device
  configuration version, whether the signature was verified, the sender-trust and
  address/provider-match decisions and the parse result. A payment only leaves `SMS_RECEIVED` through
  a server-side rule.
- **The client can never set a payment state.** No endpoint writes a state; a direct
  `POST /v1/transactions/...` is a 405/404. Manual review is the only path from `UNDER_REVIEW` to
  `VERIFIED`, and an approval must carry an independent verification reference of at least four
  characters — a merchant's word alone is not enough.
- **Quarantine restricts the payer.** A `critical` or `high` event with observed evidence restricts
  the payer so it cannot approve automatically again. Only a keyed hash and a masked display form are
  stored (`0191*****11`); the number itself is never stored. An approved review lifts the restriction.
- **Fingerprints stop reuse.** A duplicate claim is quarantined, and the same fingerprint under
  another merchant is flagged as cross-merchant reuse. Cross-merchant matching returns a boolean, so
  it never reveals another merchant's data.
- **An untrusted sender's text is not retained.** The 422 receipt is recorded, a fraud event is
  written, and the message body is never encrypted or stored.
- **Every trust change is audited and versioned.** Each device write bumps `devices.config_version`
  and appends an `audit_logs` row, so evidence can be tied to the configuration that produced it.
- **Dashboard reads and writes are merchant-scoped**, CSRF-protected on writes, validated (unknown
  JSON fields are refused) and audited. Every statistic comes from a real query.

### Data at rest and retention

- Raw SMS content is encrypted with AES-GCM before insert. A merchant-specific associated-data value
  binds the ciphertext to the account.
- Device secrets and webhook secrets are encrypted with AES-GCM.
- Raw messages have a `delete_after` timestamp. A startup and daily job deletes expired messages,
  old nonces, expired sessions and old pairing codes.
- The retention window is configurable from 1 to 365 days; the default is 30.
- Parsed transaction and verification rows are retained while the account is active.
- Password hashes, token hashes and key hashes are one-way.

### Transport, headers and CORS

- The API sets `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`,
  `Permissions-Policy`, a restrictive API CSP, `Cache-Control: no-store`, `Pragma: no-cache` and HSTS
  when secure cookies are enabled.
- The web app sets nosniff, referrer policy, COOP, a restrictive permissions policy and a CSP with a
  fresh per-request script nonce. The proxy generates the nonce and sets the CSP header; Next.js reads
  the same nonce, so inline bootstrap scripts run without `unsafe-inline`. The checkout page alone
  allows framing (`frame-ancestors *`) because merchants embed it. Frame denial stays on for the
  dashboard and the site.
- CORS is an explicit allowlist with credentials. Unknown origins are rejected before routing.
- The web app reaches the API through a same-origin server route. That route accepts only a fixed set
  of forwarded headers and a server-configured internal API base.
- Web requests use scheme restrictions and a 64 KiB body limit. The HTTP server has read, header,
  idle and write timeouts.

### Device pairing and local app data

- The Android app drops OTP and PIN messages and non-allowlisted senders before queueing.
- `READ_SMS` serves two reads, and both are deliberate. Listing senders projects **only** the address
  and date columns, so no body is read while the seller picks who to trust. Importing a trusted
  sender's earlier messages does read bodies — for addresses on the trusted list only, with the same
  OTP/PIN filter the live receiver uses — because importing those messages is the point of the
  feature. Nothing else is read, shown or uploaded.
- The local queue is encrypted with a key in Android Keystore and capped at 1,000 messages.
- The device secret is encrypted with Android Keystore for the native service and also kept in
  the native Android Keystore for the UI.
- Cleartext network traffic is disabled in release builds. The emulator and loopback exceptions live
  in the debug source set (`src/debug/res/xml/network_security_config.xml`), so they cannot ship.
- The foreground service is visible in the notification shade. There is no hidden mode.
- Android backup is disabled for app data.
- Release builds fail closed without `key.properties`: there is no silent fall back to the debug
  signing key, and `scripts/verify-apk-signature.sh` checks the signer certificate of every APK
  before it reaches the public download.

### Webhooks

- URLs must use HTTPS outside development.
- Credentials in URLs, non-standard ports, private addresses, loopback, link-local, multicast and
  unspecified addresses are blocked.
- Only a globally routable unicast address is allowed. Loopback, private, link-local, multicast,
  carrier-grade NAT (`100.64.0.0/10`), and the documentation and benchmarking ranges are all refused,
  so the rule is an allowlist rather than a list of ranges that looked dangerous.
- DNS is resolved when saving and again when dialing, and the stored URL is checked once more
  immediately before the request is built — the URL comes back from the database, so it is not
  trusted just because it was validated on the way in.
- TLS 1.2 is the floor for the relay connection.
- Redirects are not followed.
- A delivery that cannot succeed — an undecryptable secret, a URL that no longer passes, a request
  that cannot be built — is finished as failed rather than left due, so the worker cannot spin on it
  for ever.
- A merchant can keep several endpoints (up to 10). Each endpoint has its own secret and delivery
  log, and every active endpoint gets its own signed copy of an event. Rotating or deleting one
  endpoint does not change the others.
- Deliveries are HMAC-SHA256 signed with the endpoint's webhook secret over the timestamp and exact
  body.
- The receiver can reject old timestamps and deduplicate with the delivery ID.
- Delivery attempts stop after five tries. Response bodies are read with a 4 KiB limit and a
  10-second timeout.

### Logging and errors

- The API logs method, path, status and duration. It does not log request bodies, SMS text, session
  tokens, API keys, device secrets or passwords.
- Panic logs include a stack trace, not request content.
- User-facing errors do not include SQL errors or secret values.
- Internal errors are logged without returning detail to the caller.

## Review findings fixed in this build

1. **OTP messages could be stored as unparsed.** The phone dropped them, but a modified client could
   upload one and the server would retain it. The message service now rejects sensitive messages
   before encryption and storage.
2. **A balance amount could be read as the payment amount.** The amount regex was not anchored to the
   received clause. It is now extracted after received/credited/deposited, with a separate
   amount-before-verb form and a regression test.
3. **The public development master key could be used in production.** Startup now rejects it in
   production mode.
4. **Sensitive API responses were not marked no-store.** All API responses now carry `no-store` and
   `Pragma: no-cache`.
5. **The web app lacked a CSP and COOP.** Both were added, with a documented limitation for inline
   Next.js bootstrap scripts.
6. **The Android local queue was unbounded.** It is now capped at 1,000 messages, with a generic log
   when the oldest is dropped.
7. **The website could widen payment trust.** `POST`/`DELETE /v1/allowed-senders` let the site add or
   remove a trusted sender. Both now return 403, are audited, and sender configuration moved to the
   Android app.
8. **The app dropped Rocket messages.** The SMS receiver accepted only `bkash` and `nagad`, so a
   trusted Rocket sender's messages were silently discarded. It now accepts every provider the
   catalog and parsers know.
9. **A phone retry could look like fraud.** An identical upload retry originally created a second
   evidence row. The fingerprint is now unique per merchant and an identical retry is idempotent.

## Review findings fixed in the 0.4.0 pass

A second self-review, this time reading the code for what an attacker would use rather than checking
the controls it claimed. The P0 items it produced are fixed; the external audit is still outstanding
and nothing here replaces it.

1. **A forgotten password was unrecoverable.** There was no email verification, no reset and no
   recovery: an account that lost its password — or its password and second factor — was gone, along
   with its devices and payment history. Recovery now runs on single-use purpose-bound tokens over
   SMTP, with a forgot-password answer that does not reveal whether an account exists.
2. **Webhook SSRF was a denylist.** `100.64.0.0/10` (where host proxies live), the documentation
   ranges and `240.0.0.0/4` were all reachable because the check listed the ranges that looked
   internal instead of allowing only what is globally routable. It is an `IsGlobalUnicast` allowlist
   now, with the reserved blocks named explicitly.
3. **The stored webhook URL was trusted after the fact.** It was validated when saved and then read
   back from the database and dialled. It is validated again immediately before the request is built,
   and the relay connection now has a TLS 1.2 floor.
4. **A dead delivery retried for ever.** An undecryptable secret or an unbuildable request returned
   without finishing the row, so the worker picked it up on every tick and the queue filled with
   deliveries that could never succeed. Those are now finished as failed.
5. **Release APKs could be signed with the debug key.** A missing `key.properties` silently fell back
   to the debug signing config, producing an APK that can never be updated and that nothing in a
   directory listing would reveal. The build fails closed, and every APK is signature-checked against
   the expected certificate before it can reach the public download.
6. **The emulator's cleartext exception shipped in release builds.** The network security config that
   permits plain HTTP to loopback addresses lived in `src/main`. It moved to `src/debug`.
7. **A keystore dropped in the tree would have been committed.** `.gitignore` covered the exact
   `key.properties` path but no `*.jks`, `*.keystore` or `*.p12`, and no generic `.env.*`.
8. **CI ran nothing.** The only workflow pinged the API to keep it awake, so no merge was ever
   tested. There is now a workflow for Go (format, vet, unit, `govulncheck`), integration tests
   against PostgreSQL, the web typecheck/lint/build, and a history secret scan, plus Dependabot.
9. **`docs/security.md` claimed the SMS body is never read.** The inbox reader reads bodies for
   trusted senders when importing their history — which is what that feature is for. The document now
   describes both reads, and the manifest comment, which was already correct, is the wording used.

## Known gaps and launch risks

- **Real provider samples are missing.** The bKash, Nagad and Rocket regexes are unconfirmed, and the
  `sender_addresses` published in the provider catalog are unverified placeholders. Sender IDs,
  wording and formats vary. Do not use the parser to make live shipment decisions until a set of
  anonymized real messages is tested and the regexes and addresses are frozen.
- **`READ_SMS` is a Play-restricted permission.** Google Play is likely to refuse distribution, so the
  realistic channel is a sideload or an enterprise install. The inbox reader never reads message
  bodies, but the permission itself is broad.
- **Trust is declared by the phone.** A modified client can mark any address trusted for itself. The
  server rejects a disabled sender and rechecks its own list, but it cannot verify that a sender was
  really chosen by the seller on a genuine device.
- **No independent security audit.** This self-review is not enough for a service that touches
  payments.
- **Legal review is incomplete.** The policy is a draft. The service model, provider terms, data
  processing and liability need a Bangladesh-qualified lawyer.
- **Trusted proxies must be configured behind a reverse proxy.** When the API sits behind a proxy,
  set `swippay_TRUSTED_PROXIES` to the proxy addresses. Without it every request looks like it came
  from the proxy, so per-IP limits share one bucket. The API never trusts forwarding headers from an
  address outside that list.
- **The shared rate limiter needs a database.** When `SharedRateLimits` is on (normal server
  startup), counters live in PostgreSQL and coordinate instances. Tests without a database use the
  in-memory limiter. The database limiter adds one small row write per limited request.
- **Verification does not gate anything.** An unverified account can sign in and take payments; it is
  told about the gap and can resend the link. Making verification mandatory is a product decision nobody
  has taken yet.
- **Losing the password *and* the second factor still needs an operator.** Email recovery covers a
  forgotten password; it does not replace the recovery codes, and there is no self-service path for
  someone who has lost both.
- **Recovery mail depends on the operator's own relay.** If that mailbox is suspended or its app
  password is revoked, reset mail stops and the only symptom is in the logs.
- **Team roles are enforced by the API, not by the database.** The role gate lives in the HTTP middleware,
  and every query is merchant-scoped, but a future endpoint that forgets the gate would not be caught by the
  schema. The integration tests cover the settings and review gates.
- **No device attestation or certificate pinning.** A rooted phone, a malicious build or a
  man-in-the-middle with a trusted certificate is not detected.
- **The device is trusted for SMS content and time.** A modified app can upload arbitrary text and a
  timestamp within the accepted window. The parser and amount/TrxID claim checks reduce this risk but
  do not authenticate a genuine carrier message.
- **Android foreground service limits change by version.** The dataSync service can be stopped by
  the OS. The app retries and restarts after boot, but delivery is not guaranteed. Test every target
  device.
- **Webhook delivery is at-least-once and single-process.** Restarting during processing can delay a
  delivery. Multiple API instances may duplicate work. Receivers must deduplicate.
- **Replaying a verified order can queue another webhook.** The receiver should use the delivery ID,
  not only the order ID.
- **Parsed transaction data is not encrypted at the column level.** Only raw SMS, device secrets and
  webhook secrets are application-encrypted. Database disk encryption and access control are the
  deployment's responsibility.
- **`not_found` is cached per order.** A seller must not reuse an order ID after a not-found result if
  the SMS may arrive later. The API contract is deliberately idempotent; the store integration must
  use a new order ID for a new attempt.
- **A strict CSP can break a third-party script.** The dashboard CSP uses a per-request nonce and
  no `unsafe-inline`; a new inline script added outside Next.js needs the nonce.
- **The seed uses public credentials.** It refuses production, but the demo database must not be
  exposed.
- **CI covers the code, not the artifact.** Every push runs formatting, vet, unit and integration
  tests, the web build and a vulnerability scan. The APK is built and verified by hand
  (`scripts/build-apk.sh`, which now checks the signer), and nothing exercises a live device.
- **Backups are scripts, not a managed service.** `scripts/backup.sh` dumps the database and
  `scripts/restore-check.sh` checks a dump on a scratch database. They were not run in this
  environment because the PostgreSQL client tools are absent here. Wire them to a schedule and
  storage you trust before launch.
- **Master-key rotation has a known caveat.** `cmd/rekey` rewrites encrypted columns while
  `swippay_MASTER_KEY_PREVIOUS` is set, but identifier hashes in `restricted_identifiers` stay keyed
  by the old key. Existing restrictions stop matching after rotation; review them first. Webhook
  secrets rotate per endpoint from the dashboard.
- **There is no external uptime alerting yet.** `/health` reports database and worker ticks, but
  nobody is paged when it fails. Connect it to the monitoring service you use.
- **Android release signing uses the debug key by default.** Replace it before any distribution.

## Deployment hardening checklist

1. Set `swippay_ENV=production`, `swippay_COOKIE_SECURE=true`, HTTPS everywhere, and a new master key.
2. Use a private network for PostgreSQL, TLS to the database, least-privilege credentials and tested
   backups.
3. Use the PostgreSQL rate limiter (the default at server startup) and add edge DDoS protection.
4. Put the API behind a TLS reverse proxy, set `swippay_TRUSTED_PROXIES` to its address, and make the
   proxy strip and rewrite forwarding headers.
5. Keep the nonce CSP in place. If a new inline script is added, give it the request nonce.
6. Run a separate security audit, including the Android app and the webhook worker.
7. Replace fake parser samples with anonymized real messages and add a parser regression corpus.
8. Add account recovery and email verification before accepting real sellers.
9. Test webhook delivery against a real HTTPS endpoint, including retries and signature verification.
10. Monitor 5xx rates, webhook failures, database size, retention job runs and unusual verify volume.

## Reporting

Do not include PINs, OTPs, passwords, API keys or SMS content in a report. Contact the developer
through https://github.com/explorearafat.

## Controls added in the improvement pass

- **Rate limits are shared.** Every fixed-window limit is stored in `rate_limits` (key, window, count)
  and checked in one atomic upsert, so several API instances count together and a restart does not
  reset a limit. Old windows are deleted by the daily retention job. A small in-memory limiter stays
  for unit tests with no database.
- **Client IP comes from a trusted proxy only.** `swippay_TRUSTED_PROXIES` is a comma-separated list
  of proxy addresses or CIDRs. A forwarded address is read only when the direct connection is on that
  list; otherwise the socket address is used, so a client cannot choose its rate-limit bucket.
- **The web cookie path has a nonce CSP.** See Transport above.
- **Master keys can rotate.** `swippay_MASTER_KEY_PREVIOUS` lets the API decrypt old ciphertext while
  `cmd/rekey` rewrites devices, messages, webhooks and TOTP credentials and verifies them. Only two
  keys are accepted at once. The identifier-hash caveat is in `docs/decisions.md` and
  `docs/setup.md`.
- **Operator tools are explicit.** `cmd/swippay-admin` can show operations health (`ops`), list team
  members, mark an email verified, revoke sessions and reset a second factor. Every change writes an
  audit row with `actor_type='admin'`. The commands refuse to guess a database URL and require the
  target principal to exist.
- **Health exposes worker liveness.** `GET /health` returns `database` and the last tick of the
  webhook, alert and retention workers. It answers 503 when the database is down.
- **Backups have a restore check.** `scripts/backup.sh` writes a custom-format dump;
  `scripts/restore-check.sh` loads the newest dump into a scratch database and counts core tables.
  Neither script was run here because `pg_dump` and `psql` are not installed in this environment.
- **Alert mail is per merchant and optional.** New accounts start with alert emails on. A merchant
  can turn them off from Settings → Alerts, which is audited. Mail covers payments waiting for
  review, new open fraud events, offline monitoring phones, and one daily summary with real counts
  (verified count and amount, under review, rejected, suspicious, offline phones) in English and
  Bangla. Sends are guarded by a per-event or per-day row so retries do not repeat mail.
- **Risk thresholds are bounded and audited.** Merchant settings can move the review and quarantine
  levels only inside the scoring table's order, with review always below quarantine and defaults
  unchanged.
- **Refund records do not change payment state.** Only verified payments can receive a refund
  record with a required reference and reason, the total cannot exceed the amount, the actor is
  stored, and the action is audited. A fully refunded TrxID is refused for a new order.
