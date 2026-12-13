# Security

Paylix is early software. This document describes the controls in the code, the findings from a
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
- Insider abuse by a future Paylix operator.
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
- The web app sets nosniff, frame denial, referrer policy, COOP, a restrictive permissions policy and
  a CSP. The CSP allows inline scripts because Next.js uses inline bootstrap data in the HTML. This is
  not as strong as a nonce-based CSP and needs a follow-up review.
- CORS is an explicit allowlist with credentials. Unknown origins are rejected before routing.
- The web app reaches the API through a same-origin server route. That route accepts only a fixed set
  of forwarded headers and a server-configured internal API base.
- Web requests use scheme restrictions and a 64 KiB body limit. The HTTP server has read, header,
  idle and write timeouts.

### Device pairing and local app data

- The Android app drops OTP and PIN messages and non-allowlisted senders before queueing.
- `READ_SMS` is requested for one purpose only: the inbox reader projects **only** the address and
  date columns, so the message body is never read, shown or uploaded. The seller picks the senders to
  trust; the server validates every address before it becomes trusted.
- The local queue is encrypted with a key in Android Keystore and capped at 1,000 messages.
- The device secret is encrypted with Android Keystore for the native service and also kept in
  the native Android Keystore for the UI.
- Cleartext network traffic is disabled except for the local emulator and loopback hosts.
- The foreground service is visible in the notification shade. There is no hidden mode.
- Android backup is disabled for app data.

### Webhooks

- URLs must use HTTPS outside development.
- Credentials in URLs, non-standard ports, private addresses, loopback, link-local, multicast and
  unspecified addresses are blocked.
- DNS is resolved when saving and again when dialing. The connection uses a checked public address.
- Redirects are not followed.
- Deliveries are HMAC-SHA256 signed with the webhook secret over the timestamp and exact body.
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
- **Rate limits are per process and in memory.** Restarts reset them. Multiple API instances do not
  share counters. Use a shared store at launch.
- **Client IP address comes from the socket.** The API deliberately ignores `X-Forwarded-For`. Behind
  a reverse proxy, all requests appear to come from the proxy, so per-IP limits become shared. Set up
  a trusted-proxy strategy before launch.
- **No email verification, password reset or account recovery.** A real launch needs these. TOTP two-factor
  is available per identity with single-use recovery codes, but it is optional and off by default, and there
  is still no way to recover an account that loses both its password and its second factor without an
  operator.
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
- **The web CSP allows inline scripts.** Next.js inline bootstrap data requires this for now. A
  nonce-based CSP is a follow-up.
- **The seed uses public credentials.** It refuses production, but the demo database must not be
  exposed.
- **No production backup, HA, integrity monitoring or alerting is provided.**
- **The webhook signing secret and master key are not automatically rotated.** Rotate the webhook
  secret in the dashboard. Master-key rotation needs a migration plan.
- **Android release signing uses the debug key by default.** Replace it before any distribution.

## Deployment hardening checklist

1. Set `PAYLIX_ENV=production`, `PAYLIX_COOKIE_SECURE=true`, HTTPS everywhere, and a new master key.
2. Use a private network for PostgreSQL, TLS to the database, least-privilege credentials and tested
   backups.
3. Use a shared rate limiter and add edge DDoS protection.
4. Put the API behind a TLS reverse proxy. Do not trust client-supplied forwarding headers unless the
   proxy strips and rewrites them.
5. Add nonce-based CSP for the web app.
6. Run a separate security audit, including the Android app and the webhook worker.
7. Replace fake parser samples with anonymized real messages and add a parser regression corpus.
8. Add account recovery and email verification before accepting real sellers.
9. Test webhook delivery against a real HTTPS endpoint, including retries and signature verification.
10. Monitor 5xx rates, webhook failures, database size, retention job runs and unusual verify volume.

## Reporting

Do not include PINs, OTPs, passwords, API keys or SMS content in a report. Contact the developer
through https://github.com/explorearafat.
