# Paylix API

Base URL in local development: `http://localhost:8080`. The web app proxies the API at
`/backend` on its own origin.

All request and response bodies are JSON. Send `Content-Type: application/json` when a body is
present. Unknown JSON fields are rejected. JSON bodies are limited to 64 KiB.

Money is always an integer in **paisa**: 1 taka = 100 paisa. `125000` means ৳1,250.00.

## Errors

Errors use an HTTP status and one JSON field:

```json
{ "error": "a short explanation" }
```

| Status | Meaning |
|---|---|
| 400 | Malformed JSON, failed validation, or a rejected webhook URL |
| 401 | Missing or invalid session, API key, or device signature |
| 403 | CSRF failure or disallowed origin |
| 404 | Resource not found for this merchant |
| 409 | Duplicate resource, used pairing code, or reused nonce |
| 413 | Body too large |
| 422 | Sender not allowed, or a message that looked like an OTP or PIN |
| 429 | Rate limited |
| 500 | Internal failure; the detail is logged, not returned |

## Authentication types

### Web session

Register or log in to receive two cookies:

- `paylix_session`: session token, `HttpOnly`, `SameSite=Lax`, `Secure` outside local development.
- `paylix_csrf`: the CSRF token, readable by the dashboard.

Every authenticated dashboard request that is not `GET` must send the CSRF value in
`X-CSRF-Token`. The response also includes `csrf_token` from register, login, and me. CORS
allows only the origins in `PAYLIX_CORS_ORIGINS`.

Sessions last `PAYLIX_SESSION_TTL_HOURS` (168 hours by default). Logout deletes the session and
clears both cookies.

### Store API key

Send the key exactly as returned by `POST /v1/api-keys`:

```http
Authorization: Bearer plx_...
```

The full key is shown once. The server stores only its SHA-256 hash. A revoked key returns 401.

### Paired device signature

Every device request includes:

```http
X-Device-Id: <device uuid>
X-Timestamp: <unix seconds>
X-Nonce: <16-80 URL-safe characters, unique per device request>
X-Signature: <lowercase hex HMAC-SHA256>
```

The signed string is exactly:

```text
METHOD
PATH
TIMESTAMP
NONCE
SHA256_HEX_OF_RAW_BODY
```

`METHOD` is uppercase. `PATH` is the path only, without scheme, host or query. For a GET request
with no body, hash the empty byte string. Sign with the device secret from pairing.

Requests with a timestamp more than 5 minutes from server time are rejected. A nonce is stored
per device and can be used once. Reuse returns 409. Revoked devices return 401.

Example signing input for an empty body:

```text
POST
/v1/device/heartbeat
1733500000
07d5d4843c5f4f828fdfa14f5e5e0c2d
44136fa355b3678a1146ad16f7e8649e94fb4fc21fe77e8310c060f61caaff8a
```

The last value is `SHA256("{}")`. The heartbeat body must be exactly `{}`.

## Rate limits

Limits are in memory and reset when the API restarts.

| Action | Limit |
|---|---|
| Register | 5 per hour per IP |
| Login | 30 per 15 minutes per IP and 8 per 15 minutes per email |
| Create pairing code | 20 per 10 minutes per merchant |
| Pair device | 15 per 10 minutes per IP |
| Create API key | 10 per hour per merchant |
| Device message upload | 120 per minute per device |
| Store verify | 120 per minute per merchant |

## Auth endpoints

### POST /v1/auth/register

```json
{ "email": "seller@example.com", "password": "at-least-12-characters" }
```

201:

```json
{
  "merchant": { "id": "uuid", "email": "seller@example.com", "created_at": "2026-12-09T12:00:00Z" },
  "csrf_token": "..."
}
```

409 if the email already exists. Passwords are 12 to 256 bytes and are hashed with Argon2id.

### POST /v1/auth/login

```json
{ "email": "seller@example.com", "password": "..." }
```

200, with the same response shape as register. Invalid credentials return one generic 401.

### POST /v1/auth/logout

Requires a session and `X-CSRF-Token`. Returns 204.

### GET /v1/auth/me

Requires a session. Returns:

```json
{
  "merchant": { "id": "uuid", "email": "seller@example.com", "created_at": "..." },
  "csrf_token": "..."
}
```

## Dashboard endpoints

All of these require a web session. Mutating requests require `X-CSRF-Token`.

### GET /v1/devices

```json
{
  "devices": [
    {
      "id": "uuid",
      "name": "Shop phone",
      "last_seen_at": "2026-12-09T12:00:00Z",
      "revoked_at": null,
      "created_at": "2026-12-01T10:00:00Z"
    }
  ]
}
```

### POST /v1/devices/pairing

Creates a one-time 8-digit pairing code valid for 5 minutes.

201:

```json
{
  "pairing": {
    "code": "12345678",
    "uri": "paylix://pair?code=12345678",
    "expires_at": "2026-12-09T12:05:00Z"
  }
}
```

### DELETE /v1/devices/{id}

Revokes one device owned by the merchant. Returns 204.

### GET /v1/allowed-senders

```json
{
  "allowed_senders": [
    { "id": "uuid", "provider": "bkash", "sender_id": "bKash", "created_at": "..." }
  ]
}
```

### POST /v1/allowed-senders

```json
{ "provider": "bkash", "sender_id": "bKash" }
```

201 with `{ "allowed_sender": { ... } }`. Sender matching is case-insensitive. 409 if it already
exists.

### DELETE /v1/allowed-senders/{id}

Removes a sender for this merchant. Returns 204.

### GET /v1/api-keys

```json
{
  "api_keys": [
    {
      "id": "uuid",
      "name": "Main store",
      "prefix": "plx_AbCdEf",
      "last_used_at": null,
      "created_at": "..."
    }
  ]
}
```

### POST /v1/api-keys

```json
{ "name": "Main store" }
```

201:

```json
{ "api_key": { "id": "uuid", "name": "Main store", "prefix": "plx_AbCdEf", "...": "..." }, "key": "plx_..." }
```

The `key` value is shown only in this response.

### DELETE /v1/api-keys/{id}

Revokes a key owned by the merchant. Returns 204.

### GET /v1/transactions?limit=50

Returns up to 100 parsed transactions, newest first.

```json
{
  "transactions": [
    {
      "id": "uuid",
      "provider": "bkash",
      "trx_id": "FAKE12345A",
      "amount_paisa": 125000,
      "sender_number": "01700000000",
      "reference": "order-8",
      "occurred_at": "2026-12-09T12:00:00Z",
      "claimed_order_id": "order-8",
      "claimed_at": "2026-12-09T12:00:02Z",
      "created_at": "..."
    }
  ]
}
```

Unparsed SMS never appear here.

### GET /v1/webhook

Returns `{ "webhook": null }` if none is configured. Otherwise:

```json
{
  "webhook": {
    "id": "uuid",
    "url": "https://example.com/paylix",
    "active": true,
    "created_at": "..."
  }
}
```

The secret is never returned here.

### PUT /v1/webhook

```json
{ "url": "https://example.com/paylix", "active": true }
```

Creates or updates the merchant's one webhook. The signing secret is generated when the webhook is
first created and returned once:

```json
{
  "webhook": { "id": "uuid", "url": "https://example.com/paylix", "active": true, "created_at": "..." },
  "secret": "..."
}
```

`secret` is omitted on later updates. HTTPS is required. Private, loopback, link-local and
unspecified addresses are blocked, including after DNS resolution at delivery time. Redirects are
not followed. Ports other than 80 and 443 are rejected.

### POST /v1/webhook/rotate

Rotates the signing secret and returns it once:

```json
{ "secret": "..." }
```

## Device endpoints

### POST /v1/pair

No auth. Uses the one-time code. Rate limited by IP.

```json
{ "code": "12345678", "device_name": "Shop phone" }
```

201:

```json
{
  "device": {
    "id": "uuid",
    "name": "Shop phone",
    "last_seen_at": null,
    "revoked_at": null,
    "created_at": "..."
  },
  "secret": "..."
}
```

The code is consumed on success. The secret is returned only in this response. A used, expired or
unknown code returns 401 with one generic message.

### GET /v1/device/senders

Signed device request. Returns the merchant's current allowed senders, so the app can filter SMS on
the phone and show the list to the seller. The app may choose a subset. The server always rechecks
the full list.

```json
{
  "allowed_senders": [
    { "id": "uuid", "provider": "bkash", "sender_id": "bKash", "created_at": "..." }
  ]
}
```

### POST /v1/device/messages

Signed device request.

```json
{
  "provider": "bkash",
  "sender_id": "bKash",
  "body": "You have received Tk 1,250.00 from 01700000000. TrxID FAKE12345A. Reference: order-8.",
  "received_at": "2026-12-09T12:00:00Z"
}
```

`received_at` must be RFC3339, not more than 5 minutes in the future, and not older than 30 days.

201:

```json
{
  "message_id": "uuid",
  "status": "parsed",
  "transaction_id": "uuid"
}
```

`status` is `parsed` or `unparsed`. `transaction_id` is omitted for unparsed messages. Unparsed
messages are stored encrypted for 30 days but can never verify a payment. If the same TrxID arrives
twice, the second message is accepted and points to the existing transaction.

422 if the sender is not allowed or the text looks like an OTP or PIN. Sensitive messages are
dropped before storage. Other parse failures become `unparsed`; they are not errors.

### POST /v1/device/heartbeat

Signed device request. Body must be `{}`.

```json
{ "ok": true, "server_time": "2026-12-09T12:00:00Z" }
```

## Store verification

### POST /v1/verify

Requires `Authorization: Bearer plx_...`.

```json
{
  "provider": "bkash",
  "trx_id": "FAKE12345A",
  "amount": 125000,
  "order_id": "order-8"
}
```

200:

```json
{
  "result": "verified",
  "provider": "bkash",
  "trx_id": "FAKE12345A",
  "amount_paisa": 125000,
  "order_id": "order-8"
}
```

`result` is one of:

| Result | Meaning |
|---|---|
| `verified` | TrxID exists, amount matches, and this order claimed it |
| `not_found` | No transaction with this provider and TrxID exists yet |
| `amount_mismatch` | The TrxID exists but the requested amount is different |
| `already_used` | Another order already claimed this TrxID |

The claim is atomic. When two orders claim one TrxID at the same time, exactly one gets
`verified` and the other gets `already_used`.

An order ID is idempotent. A repeat request with the same `order_id` returns the first stored
result, even if the body changed. `not_found` is also stored, so use a new order ID only when it is
a new business attempt.

## Webhooks

Paylix queues a delivery when a verify call returns `verified`:

```json
{
  "event": "verification.verified",
  "created_at": "2026-12-09T12:00:00Z",
  "data": {
    "result": "verified",
    "provider": "bkash",
    "trx_id": "FAKE12345A",
    "amount_paisa": 125000,
    "order_id": "order-8"
  }
}
```

Headers:

```http
X-Paylix-Event: verification.verified
X-Paylix-Delivery: <delivery uuid>
X-Paylix-Timestamp: 1733500000
X-Paylix-Signature: t=1733500000,v1=<hex hmac>
```

Verify the signature by computing HMAC-SHA256 over:

```text
timestamp + "." + raw_request_body
```

using the signing secret. Compare in constant time. Reject old timestamps. A 2xx response marks the
delivery done. Failed deliveries retry after 1 minute, 5 minutes, 15 minutes, 1 hour, and 6 hours.
The worker gives up after five attempts. Delivery is at-least-once; use `X-Paylix-Delivery` to
deduplicate. Replaying a verified order can queue another delivery.

## Health

### GET /health

```json
{ "status": "ok" }
```

Returns 503 if the database is unavailable.
