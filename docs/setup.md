# Local setup

## Prerequisites

- Docker Engine with Compose for the full local stack.
- For development without Docker: Go 1.23+, Node.js 20.9+ with npm, and PostgreSQL 16.
- For the Android app: Java 21, the Android SDK (platform 35, build-tools 35), Rust, and a physical phone or emulator with an SMS
  service. A physical phone is needed to test real SMS delivery.

No C++, Python, Redis, or AI service is used.

## 1. Environment

From the repository root:

```bash
cp .env.example .env
openssl rand -base64 32
```

Put the generated value in `swippay_MASTER_KEY`. It must decode to exactly 32 bytes. The value in
`.env.example` is a public development key and is rejected when `swippay_ENV=production`.

Change `POSTGRES_PASSWORD` too. Never commit `.env`.

| Variable | Purpose |
|---|---|
| `POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD` | Local database credentials |
| `DATABASE_URL` | API database connection |
| `swippay_ADDR` | API listen address, default `:8080` |
| `swippay_ENV` | `development` or `production` |
| `swippay_PUBLIC_URL` | Public web URL, used for production checks |
| `swippay_CORS_ORIGINS` | Comma-separated web origins |
| `swippay_COOKIE_SECURE` | Must be `true` in production |
| `swippay_SESSION_TTL_HOURS` | Session lifetime |
| `swippay_MASTER_KEY` | Base64 32-byte key for encrypting SMS, device and webhook secrets |
| `swippay_MASTER_KEY_PREVIOUS` | Optional previous master key, accepted only while rotating keys (see Operations) |
| `swippay_TRUSTED_PROXIES` | Comma-separated proxy IPs or CIDRs whose `X-Forwarded-For` is trusted for client IP limits. Leave empty when clients connect directly |
| `swippay_RETENTION_DAYS` | Raw SMS retention, default 30 |
| `swippay_MESSAGE_MAX_AGE_DAYS` | How old a device may claim a message is, default 31. Keep it at or above the app's 30-day import lookback and at least `swippay_RETENTION_DAYS`, or imported messages are refused when they arrive |
| `swippay_CHECKOUT_TTL_MINUTES` | How long a hosted checkout link stays usable, default 30 (1–1440). The link stands for one amount and one order, so a short window is a stale-price guard |
| `swippay_SMTP_HOST`, `swippay_SMTP_PORT` | Relay for account-recovery mail. Port 465 uses implicit TLS, anything else negotiates STARTTLS. Default port 587 |
| `swippay_SMTP_USERNAME`, `swippay_SMTP_PASSWORD` | Relay credentials, if it needs any. A relay that will not do TLS is refused rather than sent a password |
| `swippay_MAIL_FROM` | The address recovery mail is sent from. Must be set together with `swippay_SMTP_HOST` |
| `swippay_MAIL_RELAY_URL`, `swippay_MAIL_RELAY_SECRET` | Optional HTTPS relay for hosts that block outbound SMTP ports. The API posts the message here instead of dialing SMTP directly; the Vercel project serves `/api/internal/mail` and holds `swippay_MAIL_SECRET` plus the SMTP settings |
| `INTERNAL_API_URL` | Web server's private API URL |
| `NEXT_PUBLIC_SITE_URL` | Public site URL for metadata and HSTS |

### Recovery mail (optional, needed in production)

Without a relay, `POST /v1/auth/forgot-password` still answers and still stores the token — but the
link goes nowhere, so a forgotten password cannot be recovered. In development the link is printed to
the API log, which is enough to test the flow. In production, configure your own mailbox:

```bash
swippay_SMTP_HOST=smtp.gmail.com
swippay_SMTP_PORT=587
swippay_SMTP_USERNAME=you@gmail.com
swippay_SMTP_PASSWORD=            # an app password, not your account password
swippay_MAIL_FROM=SwipPay <you@gmail.com>
```

Generate the app password in your mail provider's security settings and put it only in the host's
environment. The API logs a warning at startup when production has no relay configured.

## 2. Start the stack

```bash
./scripts/dev.sh
```

or:

```bash
docker compose up --build
```

The API automatically applies migrations on startup. Services:

- Web: http://localhost:3000
- API: http://localhost:8080
- Health: http://localhost:8080/health
- PostgreSQL: localhost:5432

## 3. Seed demo data

With the stack running:

```bash
docker compose exec api /app/seed
```

The seed creates a demo merchant and fake data. It prints:

- Email: `demo@swippay.test`
- Password: `swippay-demo-password`
- API key: `plx_demo_DEV_ONLY_KEY_do_not_use_in_production`
- Device secret: `demo-device-secret-do-not-use-in-production`

The seed refuses to run when `swippay_ENV=production`. The credentials are public test values. Do not
reuse them.

## 4. Run the end-to-end API check

The script registers a merchant, creates a key, pairs a device, sets the trusted senders from the
device, uploads fake payment SMS, verifies them and makes two simultaneous claims. It also covers the
website refusing to change senders (403), the untrusted lookalike, provider-from-address, duplicates,
OTP rejection, nonce replay, a restricted payer and merchant review, cross-merchant reuse, the
dashboard and fraud reads, and webhook save and secret rotation.

```bash
swippay_API_URL=http://localhost:8080 node scripts/e2e.mjs
```

Expected output ends with a count. Every scenario must pass:

```text
  ok   the website cannot change the trusted sender list — 403 and audit row
  ok   a trusted bKash message verifies, and a repeat is idempotent — BKS… verified then replayed
  ok   two simultaneous claims settle exactly one order — already_used + verified
  ok   a restricted payer is never approved automatically and is the only review path — under_review → reviewed → VERIFIED

27/27 scenarios passed.
```

The fake SMS is not real bKash, Nagad or Rocket data.

### Public webhook delivery check

The delivery test needs internet access. It creates a temporary receiver at `webhook.site`, sends a
verified fake payment, and switches the receiver from `500` to `200`. It then checks:

- the HMAC-SHA256 signature on every attempt
- the first retry after the one-minute backoff
- the same delivery ID and body on both attempts, so a receiver can deduplicate

```bash
swippay_API_URL=http://localhost:8080 node scripts/webhook-e2e.mjs
```

Expected output includes:

```text
receiver failure probe 500
first delivery captured ...
receiver switched to success 200
signature verification 2/2 passed
retry after 84.0s
duplicate delivery ids 1/2 attempts
```

The test takes about two minutes and deletes its temporary receiver. Set `swippay_WEBHOOK_KEEP=1` to
keep the receiver for debugging. The first retry waits for the real one-minute backoff and the
30-second worker interval.

## 5. Development without Docker

Start PostgreSQL 16 and create a database. Then:

```bash
cd server
export DATABASE_URL='postgres://swippay:password@127.0.0.1:5432/swippay?sslmode=disable'
export swippay_MASTER_KEY="$(openssl rand -base64 32)"
export swippay_ENV=development
export swippay_CORS_ORIGINS=http://localhost:3000
go run ./cmd/api
```

In another terminal:

```bash
cd server
go run ./cmd/seed
```

In a third terminal:

```bash
cd apps/web
printf 'INTERNAL_API_URL=http://127.0.0.1:8080\nNEXT_PUBLIC_SITE_URL=http://localhost:3000\n' > .env.local
npm install
npm run dev
```

The web app proxies `/backend/*` to the API with its server-side `INTERNAL_API_URL`, so the browser
does not need a second CORS origin.

## 6. Android app

The native Android project is in `apps/mobile`. The SMS receiver, encrypted local queue, signed
uploads and foreground service are in
`apps/mobile/android/app/src/main/kotlin/bd/swippay/app`.

Prepare:

```bash
cd apps/mobile/android
./gradlew :app:assembleDebug
```

Point the app at the API. The default server is `https://swippay.vercel.app/backend`. During pairing you can change the server URL on the pair screen. A local emulator reaches the host at `10.0.2.2` (`http://10.0.2.2:8080`).

For a phone on the same network, use the host's LAN URL and set a matching
`swippay_CORS_ORIGINS`. Use HTTPS outside local development. The release Android network security
config allows no cleartext at all; the debug source set
(`apps/mobile/android/app/src/debug/res/xml/network_security_config.xml`) adds `10.0.2.2`,
`localhost` and `127.0.0.1` for local development, and never ships.

Build an APK:

```bash
./scripts/build-apk.sh universal
```

A release build requires `android/key.properties` and fails with setup instructions without it: there
is no silent fall back to the debug key, because an APK signed with the wrong key can never update an
installed app and nothing in a directory listing shows the difference. Debug builds do not need the
file. After packaging, `scripts/build-apk.sh` runs `scripts/verify-apk-signature.sh`, which refuses an
APK whose signer does not match `expectedCertSha256`; the first run prints the actual fingerprint for
you to record.

The published APK is signed with the release key `CN=SwipPay, O=SwipPay, C=BD`
(SHA-256 `075dff525e9faead593bd60606449dfae21981f7d4ac2d22a45ff8945d3a3df5`). Keep that keystore and
its passwords: losing them means every future update has to be installed after an uninstall, and no
build signed with a different key can ever update an installed one.

`android/key.properties` (gitignored) looks like:

```properties
storeFile=/home/<you>/.cache/swippay-keys/swippay-release.jks
storePassword=…
keyAlias=…
keyPassword=…
expectedCertSha256=…   # lowercase hex, no colons; verify-apk-signature.sh needs it
```

The app's server address defaults to the site proxy, `https://swippay.vercel.app/backend`, and
can be changed on the pairing screen under **Server address**. An emulator can reach a local API at
`ApiConfig.EMULATOR_URL` (`http://10.0.2.2:8080`), which is also the only cleartext host the manifest
permits. Never ship `10.0.2.2` as the default: a real phone cannot reach it, so pairing fails with
"Could not pair this phone. Check the server connection."

Flow:

1. Install on the phone that receives the payment SMS.
2. Read the permission explanation and allow SMS, inbox access and notifications. On Android 13+, allow
   notifications or the persistent service notification cannot be seen in the shade.
3. In the web dashboard, pair a phone and type the 5-minute code in the app.
4. Open SMS Configuration in the app, allow inbox access, and choose the senders to trust. The website
   cannot change this list; it is managed from the phone. Test with a fake payment before using real orders.
5. Android may stop background work to save power. Use the app's status screen and the persistent
   notification. Do not hide or disable the notification.

The app has no iOS target.

## 7. Tests

```bash
./scripts/test.sh
```

This runs:

```bash
gofmt check
go vet ./...
go test ./...
npm run lint
npm run build
```

The script also runs the concurrency test when `swippay_TEST_DATABASE_URL` is set, and checks
Android (Gradle) and Rust checks when Java 21 and Rust are installed. The PostgreSQL
integration tests need a database:

```bash
cd server
swippay_TEST_DATABASE_URL='postgres://swippay:password@127.0.0.1:5432/swippay?sslmode=disable' \
  go test ./internal/store -run 'TestConcurrentClaims|TestCleanupDeletesExpiredMessages' -v
```

The test uses a new merchant each run and is safe to repeat.

Android builds must be run on a machine with Java 21, Rust and the Android SDK:

```bash
cd apps/mobile
(cd apps/mobile/rust && cargo test)
(cd apps/mobile/android && ./gradlew :app:assembleDebug)
```

## 8. Production checklist

- Set `swippay_ENV=production` and `swippay_COOKIE_SECURE=true`.
- Use HTTPS for `swippay_PUBLIC_URL` and every CORS origin.
- Generate a new 32-byte master key. Back it up securely; rotation is not automated.
- Use a database account with the minimum required rights and TLS on `DATABASE_URL`.
- Put the API and web app behind a TLS reverse proxy. Do not expose PostgreSQL.
- Set a strict CORS allowlist. Do not use wildcards.
- Run migrations in a controlled release step and back up the database first.
- Configure real webhook URLs only after testing signature verification.
- Replace fake SMS samples with anonymized real bKash and Nagad messages and update the parser.
- Complete the legal review and a separate security audit before live orders.
- Configure alerting for 5xx errors, webhook failures, database health, and disk usage.
- Android release: use a private keystore, review foreground service behavior on current Android
  versions, and test on the seller's actual phone model.


## 9. Operations

### Environment additions

- `swippay_TRUSTED_PROXIES`: comma-separated proxy addresses or CIDRs. Set this only when a reverse
  proxy sits in front of the API. Example: `swippay_TRUSTED_PROXIES=10.0.0.10,172.16.0.0/12`.
- `swippay_MASTER_KEY_PREVIOUS`: optional previous base64 32-byte master key. Set it during a key
  rotation and clear it after the rekey finishes.

Both variables are in `.env.example` and `.env.production.example`.

### Health and operations CLI

- `GET /health` returns database status and the last tick of the webhook, alert and retention
  workers. Use it as the readiness check and alert when it fails.
- `go run ./cmd/swippay-admin ops` (or the built binary) shows migration, table and worker counters.
- Other admin commands: `list-members`, `verify-email <email>`, `revoke-sessions <email>` and
  `reset-totp <email>`. Every change writes an audit row with `actor_type='admin'`.

### Rotate the master key

1. Generate a new key: `openssl rand -base64 32`. Keep the old value.
2. Stop the API or set both keys: `swippay_MASTER_KEY` is the new key and
   `swippay_MASTER_KEY_PREVIOUS` is the old key. Start the API. It can now decrypt old rows and
   encrypt new rows with the new key.
3. Run `go run ./cmd/rekey` against the same `DATABASE_URL`. It rewrites devices, messages,
   webhooks and TOTP credentials in batches, then verifies that every row decrypts with the new
   key. It is safe to run again; `-verify-only` checks without writing.
4. Clear `swippay_MASTER_KEY_PREVIOUS` and restart the API.

Caveat: identifier hashes in `restricted_identifiers` (used for restricted payers) are keyed by the
master key and are **not** rewritten by `rekey`. Restrictions created under the old key stop matching
after rotation. Review or clear restricted identifiers before rotating.

### Backups and restore check

- `scripts/backup.sh /path/to/backups` dumps the database in custom format with `pg_dump`.
- `scripts/restore-check.sh <dump-file>` restores the dump into a scratch database with `pg_restore`
  and checks core tables.
- Both scripts need PostgreSQL client tools and were not executed in this environment (they are
  absent here). Run them once on the real host and schedule the backup.

### Alerts and daily summary

- Alert emails are on by default for a new merchant. A merchant can turn them off in Settings →
  Alerts (`PUT /v1/merchant/alerts`). The worker mails review-needed payments, new fraud events,
  offline monitoring phones and one daily summary per Dhaka day for yesterday. The daily summary has
  English and Bangla counts.
- Configure `swippay_SMTP_*` and `swippay_MAIL_FROM` for real mail. Without a relay, development logs
  mail instead.

### Webhooks and refunds

- A merchant can manage up to 10 webhook endpoints from the Webhook panel; each has its own signing
  secret shown once. Node.js and PHP verification samples are in `docs/integrations/`.
- Payments can be marked refunded from the payment drawer. A refund is a record only: it does not
  move money or change the payment state. A fully refunded TrxID cannot settle a new order.
