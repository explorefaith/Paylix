# SwipPay

Payment SMS verification for online sellers in Bangladesh. A seller installs a SwipPay Android app
on a phone they own. The app forwards payment SMS from allowlisted senders to the SwipPay server. The
server extracts the amount, TrxID, sender number, reference and time. The seller's store calls the
verify API before it fulfils an order.

SwipPay never receives, holds or transfers money. It is not affiliated with bKash or Nagad.

> **Early development.** This is a working preview, not a launched product. The SMS parser is
> **unconfirmed** because no real, anonymized bKash or Nagad messages were available. The samples in
> `server/testdata` are fake. Do not use SwipPay to decide live orders until real samples are tested,
> the policy is reviewed by a lawyer, and an independent security audit is complete.

There are no testimonials, customer counts, partner claims or invented licenses in this repository.

## What is built

- Go API with PostgreSQL 16, pgx and golang-migrate.
- Argon2id passwords, hashed sessions, CSRF, revocable hashed API keys and a strict CORS allowlist.
- One-time 5-minute device pairing and HMAC-signed device requests with timestamp and nonce replay
  protection.
- bKash and Nagad parser scaffolds with fake test data, OTP/PIN rejection, encrypted raw SMS and a
  30-day retention job.
- Atomic TrxID claims with idempotent order IDs. Two simultaneous claims produce one `verified` and
  one `already_used`.
- HMAC-signed webhooks with SSRF protection, retries and backoff.
- Next.js web app: landing page, policy, a 13-step guided signup, login and a workspace dashboard with a
  date-ranged overview and charts, searchable and paginated payments with CSV export, a fraud review centre,
  devices with a pairing QR, API keys, webhook settings with a delivery log and replay, a team with roles and
  one-time invitations, and account settings with two-factor, password change and session management.
- Native Kotlin/Compose Android app with a Rust core, native SMS receiver, foreground service, encrypted offline queue,
  signed uploads and visible notification. The app lock uses the phone's own fingerprint or face, falling back to the
  phone's screen lock (or an optional 4-digit app PIN), plus QR-code pairing from the dashboard and a layout that
  adapts to compact phones, large fonts and tablets.
- Docker Compose for PostgreSQL, API and web.

The landing page uses a ruled-notebook direction with a calm paper palette, EB Garamond, Caveat only
inside the notebook, hand-drawn writing and a green verification stamp.

## Stack

| Part | Technology |
|---|---|
| API | Go 1.23, standard library HTTP, pgx, golang-migrate |
| Database | PostgreSQL 16 |
| Web | Next.js 16 App Router, TypeScript, Tailwind CSS |
| Mobile UI | Kotlin + Jetpack Compose (native) |
| Android SMS and service | Kotlin |
| Local stack | Docker Compose |

No Redis, C++, Python or AI parsing is used.

## Quick start

Prerequisites: Docker Compose, or Go 1.23+, Node 20.9+ and PostgreSQL 16.

```bash
cp .env.example .env
openssl rand -base64 32
# Put the generated value in swippay_MASTER_KEY, then:
./scripts/dev.sh
```

Open:

- Web: http://localhost:3000
- API health: http://localhost:8080/health

Seed fake demo data:

```bash
docker compose exec api /app/seed
```

Demo login: `demo@swippay.test` / `swippay-demo-password`. These are public development credentials.
The seed refuses to run in production.

Run the real end-to-end API check while the stack is up:

```bash
node scripts/e2e.mjs
```

The script registers a new merchant, pairs a device, uploads a fake SMS, verifies it, repeats the
verify, and makes two simultaneous claims. Full setup and production notes are in
[docs/setup.md](docs/setup.md).

## Verify API

```bash
curl -X POST http://localhost:8080/v1/verify \
  -H 'Authorization: Bearer plx_YOUR_KEY' \
  -H 'Content-Type: application/json' \
  -d '{"provider":"bkash","trx_id":"FAKE12345A","amount":125000,"order_id":"order-8"}'
```

`amount` is an integer in paisa. Results: `verified`, `not_found`, `amount_mismatch`,
`already_used`. The full API is documented in [docs/api.md](docs/api.md).

## Hosted checkout

A shop can put the payment window on its own page instead of handling the TrxID itself:

```html
<script src="https://swippay.example/swippay.js"></script>
<button onclick="SwipPayCheckout.open({ key: 'pk_YOUR_KEY', amount: 125000, orderId: 'A-1021' })">
  Pay ৳1,250.00
</button>
```

The buyer pays, types the TrxID from the SMS, and gets a verified receipt they can print. The
publishable key (`pk_`) can only open a checkout window, and the amount is decided on the server, so
a page cannot ask for a cheaper payment. See [docs/checkout.md](docs/checkout.md).

## Android app

```bash
cd apps/mobile
./scripts/build-apk.sh        # Rust core, then Gradle APK
# or debug build: (cd apps/mobile/android && ./gradlew :app:assembleDebug)
```

The app must run on a phone that receives the payment SMS. It asks for SMS and notification
permissions with a clear explanation, shows a persistent foreground notification, drops
non-allowlisted and OTP/PIN messages on the phone, and keeps an encrypted queue for retry.

APK builds need Java 21, the Android SDK (platform 35) and Rust. A real APK build was verified, but it
was not run on a physical phone. See [docs/setup.md](docs/setup.md) for build and test commands.

## Repository layout

```text
apps/mobile/        Native Kotlin/Compose app, Rust core, SMS receiver and foreground service
apps/web/           Next.js site and dashboard
server/             Go API, parser, migrations, tests and fake testdata
docs/               API, setup, security and decisions
scripts/            dev, test and end-to-end scripts
docker-compose.yml  PostgreSQL, API and web
```

## Tests

```bash
./scripts/test.sh
```

This checks Go formatting, runs `go vet`, unit tests, ESLint and a production web build. The public
webhook check needs internet access and runs separately:

```bash
swippay_API_URL=http://localhost:8080 node scripts/webhook-e2e.mjs
```

It sends a real delivery to a temporary public HTTPS receiver and checks the signature, the first
backoff retry and delivery ID reuse. See [docs/setup.md](docs/setup.md).

The integration tests cover simultaneous claims and SMS retention:

```bash
cd server
swippay_TEST_DATABASE_URL='postgres://swippay:password@127.0.0.1:5432/swippay?sslmode=disable' \
  go test ./internal/store -run 'TestConcurrentClaims|TestCleanupDeletesExpiredMessages' -v
```

## Security and known limits

Read [docs/security.md](docs/security.md) before a launch. Key limits:

- The parser is unconfirmed until real, anonymized messages are tested.
- No independent audit, email verification, password reset, MFA or shared rate limiting yet.
- Webhook delivery is at-least-once.
- Android background execution is controlled by the operating system; test the seller's phone.
- The policy is a draft that needs a Bangladesh-qualified lawyer.

## Decisions

Architecture and product choices are recorded in [docs/decisions.md](docs/decisions.md).

## Contact

- GitHub: [github.com/explorearafat](https://github.com/explorearafat)
- Facebook: [facebook.com/exploreeyasin](https://facebook.com/exploreeyasin)
