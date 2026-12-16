# Decisions

1. **Go standard library HTTP router.** Go 1.22 method-and-path patterns keep the API small. The
   only server dependencies are pgx, golang-migrate, uuid and x/crypto.
2. **Migrations run at API startup.** The migration files are embedded with `go:embed` and applied
   with golang-migrate. This makes local Docker setup one command. Production releases should also
   keep a backup and migration review step.
3. **Money is an integer in paisa.** No floating point is used for money in storage or the verify
   API. The web UI formats paisa for display only.
4. **Webhooks belong to one merchant, with several endpoints allowed.** A merchant can keep up to
   10 named endpoints, each with its own URL, active switch, signing secret and delivery log. Every
   active endpoint gets its own signed copy of an event. The older single-webhook calls still work
   on the first endpoint.
5. **Order IDs are permanently idempotent.** A verification row is unique per merchant and order.
   A repeat returns the first result, including `not_found`, as required. A new business attempt
   should use a new order ID.
6. **Claims use a database transaction.** An advisory lock serializes one merchant/order pair, and
   `SELECT ... FOR UPDATE` serializes claims on one transaction row. The claim update and the
   verification insert commit together. Two concurrent claims can never both verify.
7. **Device pairing codes are short-lived and one-time.** An 8-digit code is hashed in the database,
   expires in five minutes, and is consumed with a conditional update. Rate limits slow guessing.
8. **Device requests use a canonical signing string.** HMAC-SHA256 covers method, path, timestamp,
   nonce and body hash. Nonces are stored per device. This avoids request replay and does not require
   the device secret to travel after pairing.
9. **The phone keeps a second allowlist.** The app fetches the server allowlist through a signed GET
   endpoint. The seller can choose a subset on the phone. The server always rechecks its own list, so
   a compromised local config cannot add a new sender. Sender IDs are unique per merchant and
   provider without regard to case, so `bKash` and `bkash` cannot both be added.
10. **Obfuscation is not used.** SMS text is encrypted with AES-GCM at rest and deleted after the
    retention window. Device secrets and webhook secrets are encrypted with the same environment
    key. Logs never include message bodies, keys, tokens or passwords.
11. **OTP and PIN messages are dropped twice.** The phone checks first, and the server rejects any
    sensitive message before encrypting or storing it. The server check is defense in depth.
12. **Webhook delivery blocks internal networks.** URLs are resolved and checked when saved, and the
    HTTP transport resolves and blocks private addresses again when connecting. Redirects are
    disabled to prevent a public URL from redirecting inward.
13. **Webhook delivery is at-least-once.** Five attempts with backoff are used. Delivery IDs let the
    receiver deduplicate. A single-process worker is enough for the MVP; a multi-instance deployment
    needs row claiming or a queue.
14. **The web app proxies the API with a Next route handler.** This keeps cookies first-party and
    avoids baking a build-time rewrite destination. The API still has a strict CORS allowlist for
    direct callers.
15. **The landing page is a merchant's ruled ledger.** The notebook page, red margin, pen writing and
    green stamp are specific to payment notes. The rest of the page stays quiet. The example sheet is
    the only shadowed object.
16. **All typography is EB Garamond except the notebook.** Caveat appears only inside the ruled
    notebook section. The base size is 19px, the scale follows 1.333, and prose is capped at 68
    characters.
17. **No invented proof.** There are no testimonials, customer counts, partner logos, licenses or
    availability claims. Early development and parser uncertainty are stated in the interface and
    policy.
18. **The mobile app uses a native Android foreground service.** Kotlin/Compose owns the screens and
    configuration. Kotlin owns SMS reception, local filtering, the encrypted queue, signing and
    retries. A persistent notification makes the service visible.
19. **Local queue and device secret use Android Keystore.** The queue is capped at 1,000 messages.
    Queue and secret cannot be read without the device keystore.
20. **The parser is unconfirmed.** No real SMS sample is available. Fake messages live in
    `server/testdata` and the README marks the parser unconfirmed until anonymized real samples are
    tested. Amount extraction is anchored to the received clause so a balance cannot be mistaken for
    the payment amount.
21. **Rate limits live in PostgreSQL when a database is present.** A window counter row per key and
    window coordinates several API instances; tests without a database keep the small in-memory
    limiter. Cleanup deletes old windows. The client IP comes from the connection address unless it
    is a configured trusted proxy (`swippay_TRUSTED_PROXIES`), so a forwarded header cannot choose
    the bucket.
22. **Additions to the MVP API.** A signed `GET /v1/device/senders` endpoint lets the phone show and
    filter the server allowlist. It does not change the store verification contract.
23. **No fake seed identities.** The seed clearly names itself demo, uses fake SMS and transaction
    data, prints public test credentials, and refuses to run in production.
24. **Email verification, password reset and MFA are not included.** They are launch blockers, not
    features to fake in an early build.
25. **The Android app is the single place SMS monitoring is configured.** The website endpoints that
    wrote the sender list now return 403 and are audited, so one place owns trust and a rollback is
    still possible because the old list is kept read-only for one release.
26. **The server is the only decider of payment status.** No endpoint writes a state. Manual review is
    the only path from `UNDER_REVIEW` to `VERIFIED`, and an approval must carry an independent
    verification reference, because a merchant's word alone is not evidence of a payment.
27. **Trust is canonical in `trusted_senders`.** Rows are migrated from `allowed_senders`, which
    becomes read-only legacy. Only a signed device request or a server administrator writes trust.
28. **Evidence before status.** A new `sms_evidence` row records what was claimed (device, config
    version, signature and trust decisions, fingerprint, parse result) before any status is decided,
    so a decision can always be traced back to its inputs.
29. **Identifiers are hashed, not stored in the clear.** `restricted_identifiers` keeps a keyed
    `value_hash` and a masked display form, so an operator cannot read a customer number from the
    table.
30. **Fingerprints bind the originating address.** A payment fingerprint is unique per merchant over
    provider, address, TrxID, amount, payer, time and reference. An identical retry is idempotent; a
    changed duplicate is quarantined; the same fingerprint under another merchant is flagged without
    revealing that merchant's data.
31. **Risk is explainable, not a black box.** A fixed signal table produces a score, a level, a
    confidence and an allow/review/quarantine decision, and the thresholds are documented rather than
    tuned invisibly. Unknown evidence stays `unconfirmed` instead of being guessed.
32. **The provider catalog is server-side data fetched by the device.** Sender-to-provider
    identification uses the real originating address, never message-body text, and every provider's
    address list is marked unconfirmed until real samples are tested.
33. **The palette is warm-neutral off-white on both clients.** The web CSS tokens and the Android
    `SwipPayPalette` share the same values, and the ruled-notebook landing direction is kept.
34. **The dashboard CSP uses a per-request nonce.** The web proxy creates a nonce for each request,
    sets the CSP header with it, and Next.js receives the same nonce, so script tags do not need
    `unsafe-inline`. The checkout page alone allows framing (`frame-ancestors *`) because merchants
    embed it. The API keeps its own restrictive CSP.
35. **Master key rotation is a separate command.** `swippay_MASTER_KEY_PREVIOUS` lets the API decrypt
    old ciphertext while `cmd/rekey` rewrites devices, messages, webhooks and TOTP credentials in
    batches and verifies them. Identifier hashes (`restricted_identifiers`) are keyed by the master
    key and are not rewritten, so restrictions created under the old key stop matching after a
    rotation. This is documented in `docs/setup.md`.
36. **Health reports worker ticks.** `GET /health` returns database status and the last run time of
    the webhook, alert and retention workers, so an operator can see a dead worker before a
    merchant does.
37. **Risk thresholds are per merchant and audited.** The fixed signal table scores payments; each
    merchant chooses the review and quarantine level boundaries. Defaults stay `low` and `high`, so
    existing behaviour is unchanged until a merchant saves new values. Each change is audited with
    before and after values. A missing or unreadable setting falls back to the defaults.
38. **Refunds are manual records.** A refund row stores payment, amount, reason, reference, actor and
    time. It never moves money and never changes `transactions.state`. Only verified payments can be
    refunded, and the total cannot pass the payment amount. A fully refunded TrxID cannot settle a
    new order. The old claim already blocks reuse; the claim check now also rejects a fully refunded
    payment directly.
39. **Alert mail includes a daily summary.** When a merchant leaves alert emails on, the worker sends
    one summary per Dhaka day for yesterday: verified count and amount, under review, rejected,
    suspicious and offline phones. The body has English and Bangla versions because the merchant's
    inbox language is unknown. A per-day row makes the send once-only.
40. **Recognising a merchant's risk is explainable and adjustable only in bounds.** Review starts at
    `low`..`high`, quarantine starts at `medium`..`critical`, and quarantine must be stricter than
    review. A payment with no signal is always verified and cannot be moved to review.
