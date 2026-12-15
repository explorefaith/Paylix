// SwipPay end-to-end scenarios.
//
// This drives a running API (PAYLIX_API_URL, default http://127.0.0.1:8080)
// against a real PostgreSQL database. It covers the original payment flow plus
// the monitoring, trust, fraud and review behaviour:
//
//   registration, session and CSRF
//   account recovery: an answer that does not reveal whether an account exists,
//   an unverified flag and a resend that needs a session
//   the website can no longer change the trusted sender list
//   pairing, one-time codes and signed device requests
//   device-owned trust: set, disable, re-enable, version bumps and retries
//   the import window, so a message the phone already had is accepted
//   the sender list's message counts, which the website's page renders
//   provider-specific parsing for bKash, Nagad and Rocket
//   verify, idempotent replay, concurrent claims and one-transaction-one-order
//   amount mismatch, a differing reference that no longer blocks, not found and
//   merchant isolation
//   the hosted checkout: a publishable key, a session, the buyer's TrxID and the
//   receipt it produces
//   untrusted lookalike senders, provider-from-address, duplicates and OTP
//   restricted payers, merchant review and restriction lifting
//   cross-merchant fingerprint reuse
//   the dashboard, evidence, fraud, order and audit read surfaces
//   webhook URL validation, saving and secret rotation
//   cursor paging, search, sorting, date windows and the metrics buckets
//   CSV exports that follow the same filters as their list endpoint
//   team invitations, member roles and the role gate on writes
//   two-factor enrolment, the sign-in requirement and single-use codes
//   password change, the session list and the failed login that follows
//   the webhook delivery log, a synthetic test event and a replay
//
// The server rate-limits registration to five attempts per IP per hour, held in
// memory. This suite registers four accounts, so a first run against a fresh API
// has headroom but a repeat run within the hour is refused. Restart the API (or
// wait for the window) before running it again; CI starts a fresh process.
//
// Every SMS body here is fake. No real bKash, Nagad or Rocket sample exists.

import assert from "node:assert/strict";
import crypto from "node:crypto";

const base = process.env.PAYLIX_API_URL ?? "http://127.0.0.1:8080";
let jar = new Map();

// Runs fn with a fresh cookie jar, then restores the caller's session. Used for
// the second-merchant scenarios so their register call cannot overwrite the
// primary merchant's session and CSRF cookies.
async function isolated(fn) {
  const saved = jar;
  jar = new Map();
  try {
    return await fn();
  } finally {
    jar = saved;
  }
}

// A tiny runner: each scenario records pass or fail so one failure does not
// hide the rest, and the process exits non-zero if any scenario failed.
const results = [];
let current = null;

async function scenario(name, fn) {
  current = { name, ok: true, detail: "" };
  results.push(current);
  try {
    const detail = await fn();
    if (detail) current.detail = detail;
    console.log(`  ok   ${name}${detail ? ` — ${detail}` : ""}`);
  } catch (error) {
    current.ok = false;
    current.detail = error?.message ?? String(error);
    console.log(`  FAIL ${name} — ${current.detail}`);
  }
}

function rememberCookies(response) {
  for (const header of response.headers.getSetCookie()) {
    const [pair] = header.split(";");
    const index = pair.indexOf("=");
    jar.set(pair.slice(0, index), pair.slice(index + 1));
  }
}

function cookies() {
  return [...jar.entries()].map(([name, value]) => `${name}=${value}`).join("; ");
}

async function request(path, { method = "GET", body, csrf, bearer, device } = {}) {
  const headers = { Accept: "application/json" };
  if (body !== undefined) headers["Content-Type"] = "application/json";
  if (csrf) headers["X-CSRF-Token"] = csrf;
  if (bearer) headers.Authorization = `Bearer ${bearer}`;
  if (device) Object.assign(headers, device);
  if (!device && jar.size) headers.Cookie = cookies();
  const response = await fetch(base + path, {
    method,
    headers,
    body: body === undefined ? undefined : typeof body === "string" ? body : JSON.stringify(body),
  });
  if (!device) rememberCookies(response);
  const text = await response.text();
  let data = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = null;
  }
  return { status: response.status, data, text, response };
}

async function ok(path, options = {}) {
  const result = await request(path, options);
  assert.ok(
    result.status >= 200 && result.status < 300,
    `${options.method ?? "GET"} ${path} → ${result.status} ${result.text}`,
  );
  return result.data;
}

async function expectStatus(path, status, options = {}) {
  const result = await request(path, options);
  assert.equal(result.status, status, `${options.method ?? "GET"} ${path} → ${result.status} ${result.text}`);
  return result;
}

// --- device signing ---------------------------------------------------------

function signedHeaders(deviceID, secret, method, path, body) {
  const timestamp = Math.floor(Date.now() / 1000).toString();
  const nonce = crypto.randomBytes(24).toString("base64url");
  const bodyHash = crypto.createHash("sha256").update(body).digest("hex");
  const message = `${method.toUpperCase()}\n${path}\n${timestamp}\n${nonce}\n${bodyHash}`;
  const signature = crypto.createHmac("sha256", secret).update(message).digest("hex");
  return {
    "X-Device-Id": deviceID,
    "X-Timestamp": timestamp,
    "X-Nonce": nonce,
    "X-Signature": signature,
  };
}

// deviceCall signs method+path+body (the query string is not signed, matching the
// server's r.URL.Path), so a caller sees a real status code rather than a throw.
async function deviceCall(device, method, path, body) {
  const encoded = body === undefined ? "" : JSON.stringify(body);
  const headers = signedHeaders(device.id, device.secret, method, path, encoded);
  const response = await fetch(base + path, {
    method,
    headers: { "Content-Type": "application/json", ...headers },
    body: method === "GET" ? undefined : encoded,
  });
  const text = await response.text();
  let data = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = null;
  }
  return { status: response.status, data, text };
}

async function deviceOk(device, method, path, body) {
  const result = await deviceCall(device, method, path, body);
  assert.ok(
    result.status >= 200 && result.status < 300,
    `device ${method} ${path} → ${result.status} ${result.text}`,
  );
  return result.data;
}

// --- fake message builders --------------------------------------------------

// Every message gets its own cheap payer number unless a scenario needs to
// reuse one. Repeated activity from one payer is a real fraud signal (three or
// more recent events), so sharing a payer across unrelated scenarios would make
// the happy paths look suspicious.
let payerCounter = 0;
function payer() {
  payerCounter += 1;
  return `019${String(10_000_000 + payerCounter).padStart(8, "0")}`;
}

// A payer that no other scenario touches, used where the result must not be
// affected by a restriction an earlier run left behind. Masking keeps the first
// four digits and the last two, which is how the fraud reads report a payer.
const REFERENCE_PAYER = "01755000123";
const REPEATED_PAYER = "01755000456";
function maskedPayer(number) {
  return `${number.slice(0, 4)}*****${number.slice(-2)}`;
}

function bkashBody(trxID, amount, reference, from = payer()) {
  return `You have received Tk ${amount} from ${from}. TrxID ${trxID}. Reference: ${reference}. ` +
    `Your new balance is Tk 500.00.`;
}

let trxCounter = 0;
function trxID(prefix) {
  trxCounter += 1;
  return `${prefix}${Date.now().toString(36).toUpperCase().slice(-4)}${trxCounter.toString(36).toUpperCase().padStart(2, "0")}`;
}

function upload(device, { provider, sender, body, receivedAt, configVersion }) {
  return deviceCall(device, "POST", "/v1/device/messages", {
    provider,
    sender_id: sender,
    body,
    received_at: receivedAt ?? new Date().toISOString(),
    config_version: configVersion,
    app_version: "0.3.0-e2e",
  });
}

async function uploadOk(device, message) {
  const result = await upload(device, message);
  assert.equal(result.status, 201, `upload → ${result.status} ${result.text}`);
  return result.data;
}

// --- two-factor -------------------------------------------------------------

// The authenticator side of TOTP: SHA-1, six digits, a thirty second step,
// exactly what the server implements and what every authenticator app shows.
// The scenarios generate their own codes instead of holding a shared secret.
const BASE32_ALPHABET = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567";

function base32Decode(encoded) {
  const normalized = encoded.toUpperCase().replace(/=+$/, "").replace(/\s+/g, "");
  let bits = 0;
  let accumulator = 0;
  const bytes = [];
  for (const character of normalized) {
    const index = BASE32_ALPHABET.indexOf(character);
    if (index < 0) throw new Error(`invalid base32 character ${character}`);
    accumulator = (accumulator << 5) | index;
    bits += 5;
    if (bits >= 8) {
      bits -= 8;
      bytes.push((accumulator >> bits) & 0xff);
    }
  }
  return Buffer.from(bytes);
}

// totpCode(secret, offsetMs) lets a scenario ask for the next step's code, which
// is a different code the server still accepts inside its +/-1 step skew.
function totpCode(secret, offsetMs = 0) {
  const step = Math.floor((Date.now() + offsetMs) / 1000 / 30);
  const counter = Buffer.alloc(8);
  counter.writeBigUInt64BE(BigInt(step));
  const mac = crypto.createHmac("sha1", base32Decode(secret)).update(counter).digest();
  const offset = mac[mac.length - 1] & 0x0f;
  const value = mac.readUInt32BE(offset) & 0x7fffffff;
  return String(value % 1_000_000).padStart(6, "0");
}

// --- state shared across scenarios -----------------------------------------

const state = {
  email: `e2e-${Date.now()}@example.test`,
  password: "paylix-e2e-password",
  csrf: "",
  apiKey: "",
  publishableKey: "",
  checkout: null,
  device: null,
  // A second account, created for the isolation scenario and then reused for the
  // password scenario so the suite does not spend another registration.
  secondMerchant: null,
};

// The exact body, received time and originating address of the first verified
// payment, so later scenarios can replay it from another account.
let sharedPayment = null;

console.log(`SwipPay e2e against ${base}\n`);

await scenario("register a merchant and open a session", async () => {
  const registration = await ok("/v1/auth/register", {
    method: "POST",
    body: { email: state.email, password: state.password },
  });
  assert.ok(registration.merchant?.id, "no merchant id");
  assert.ok(registration.csrf_token, "no CSRF token");
  state.csrf = registration.csrf_token;
  const me = await ok("/v1/auth/me");
  assert.equal(me.merchant.email, state.email);
  return state.email;
});

// Account recovery, over the public surface. The token journey itself (mail,
// single use, expiry, both principals) is covered by the Go integration tests
// with a captured mailer; what belongs here is what the visitor can observe.
await scenario("recovery does not reveal whether an account exists", async () => {
  const known = await ok("/v1/auth/forgot-password", { method: "POST", body: { email: state.email } });
  const unknown = await ok("/v1/auth/forgot-password", {
    method: "POST",
    body: { email: `nobody-${Date.now()}@example.test` },
  });
  const malformed = await ok("/v1/auth/forgot-password", { method: "POST", body: { email: "not-an-email" } });
  assert.deepEqual(known, unknown, "the answer differs for an account that exists");
  assert.deepEqual(known, malformed, "the answer differs for a malformed address");
  assert.ok(known.message, "no message in the answer");

  // A new account is unverified, and the resend works while signed in.
  const me = await ok("/v1/auth/me");
  assert.equal(me.email_verified, false, `email_verified ${me.email_verified}`);
  const resent = await ok("/v1/auth/resend-verification", { method: "POST", csrf: state.csrf });
  assert.equal(resent.ok, true, `resend ${JSON.stringify(resent)}`);
  assert.equal(resent.email_verified, false, "resend claims the inbox is already verified");

  // The token endpoints refuse rubbish, and the resend needs a session — checked
  // from a visitor with no cookies at all.
  await isolated(async () => {
    await expectStatus("/v1/auth/resend-verification", 401, { method: "POST" });
    await expectStatus("/v1/auth/verify-email", 400, { method: "POST", body: { token: "not-a-real-token" } });
    await expectStatus("/v1/auth/reset-password", 400, {
      method: "POST",
      body: { token: "", password: "a-long-enough-password" },
    });
  });
  return "same answer for known, unknown and malformed; unverified flagged";
});

await scenario("the website cannot change the trusted sender list", async () => {
  const add = await expectStatus("/v1/allowed-senders", 403, {
    method: "POST",
    csrf: state.csrf,
    body: { provider: "bkash", sender_id: "bKash" },
  });
  assert.match(add.text, /managed from the SwipPay Android app/);
  await expectStatus("/v1/allowed-senders/00000000-0000-0000-0000-000000000000", 403, {
    method: "DELETE",
    csrf: state.csrf,
  });
  const list = await ok("/v1/allowed-senders");
  assert.equal(list.managed_by, "android_app", "the read does not say who manages senders");
  assert.ok(Array.isArray(list.trusted_senders), "no trusted_senders array");
  // The refused write is audited, not silently dropped.
  const audit = await ok("/v1/audit-logs?subject_type=trusted_sender");
  assert.ok(
    audit.audit_logs.some((entry) => entry.action === "trusted_sender.web_write_refused"),
    "the refused website write was not audited",
  );
  return "403 and audit row";
});

await scenario("create an API key", async () => {
  const created = await ok("/v1/api-keys", { method: "POST", csrf: state.csrf, body: { name: "E2E store" } });
  state.apiKey = created.key;
  assert.match(state.apiKey, /^plx_/);
  return state.apiKey.slice(0, 12) + "…";
});

await scenario("pair a device and refuse a reused pairing code", async () => {
  const pairing = await ok("/v1/devices/pairing", { method: "POST", csrf: state.csrf });
  const code = pairing.pairing.code;
  const paired = await ok("/v1/pair", {
    method: "POST",
    body: { code, device_name: "E2E phone" },
  });
  assert.ok(paired.device.id && paired.secret, "pairing returned no device or secret");
  state.device = { id: paired.device.id, secret: paired.secret };
  await expectStatus("/v1/pair", 401, {
    method: "POST",
    body: { code, device_name: "Replay phone" },
  });
  return `device ${paired.device.id.slice(0, 8)}…`;
});

await scenario("the signed device request refuses an unsigned or unknown device", async () => {
  await expectStatus("/v1/device/messages", 401, {
    method: "POST",
    body: { provider: "bkash", sender_id: "bKash", body: "hello", received_at: new Date().toISOString() },
  });
  const badID = await deviceCall(
    { id: "not-a-uuid", secret: state.device.secret },
    "POST",
    "/v1/device/messages",
    { provider: "bkash", sender_id: "bKash", body: "hello", received_at: new Date().toISOString() },
  );
  assert.equal(badID.status, 401, `a malformed device id returned ${badID.status}`);
  return "401 for unsigned and malformed";
});

await scenario("the device sets the trusted senders and the config version moves", async () => {
  const before = await deviceOk(state.device, "GET", "/v1/device/trusted-senders");
  const updated = await deviceOk(state.device, "POST", "/v1/device/trusted-senders", {
    mode: "replace",
    senders: [
      { provider: "bkash", sender_id: "bKash", source: "app_inbox" },
      { provider: "nagad", sender_id: "Nagad", source: "app_inbox" },
      { provider: "rocket", sender_id: "Rocket", source: "app_inbox" },
    ],
  });
  assert.equal(updated.trusted_senders.length, 3, "the trusted sender list is not three senders");
  assert.ok(updated.config_version > before.config_version, "the config version did not increase");
  const bkash = updated.trusted_senders.find((sender) => sender.provider === "bkash");
  assert.equal(bkash.provider_confidence, "catalog", "a catalogued address is not marked catalog");
  const history = await deviceOk(state.device, "GET", "/v1/device/trusted-senders/history");
  assert.ok(history.history.length > 0, "no configuration history");
  return `config_version ${before.config_version} → ${updated.config_version}`;
});

// The app retries a trust write that timed out. A retry must land on the same
// row rather than trust the sender twice, which the upsert's conflict target
// guarantees.
await scenario("a retried trust write does not trust the sender twice", async () => {
  const first = await ok("/v1/allowed-senders");
  const before = first.trusted_senders.find((sender) => sender.provider === "bkash");
  const retried = await deviceOk(state.device, "POST", "/v1/device/trusted-senders", {
    mode: "add",
    senders: [{ provider: "bkash", sender_id: "bkash", source: "app_inbox" }],
  });
  const after = retried.trusted_senders.filter((sender) => sender.provider === "bkash");
  assert.equal(after.length, 1, `a retried write duplicated the sender: ${after.length} rows`);
  assert.equal(after[0].id, before.id, "the retried write created a different row");
  assert.equal(retried.trusted_senders.length, first.trusted_senders.length, "the sender count changed on a retry");
  return `still ${retried.trusted_senders.length} senders, same row`;
});

// The phone imports the messages it already had when a sender is trusted, which
// only works if the server accepts a timestamp that old.
await scenario("a message the phone already had is accepted within the import window", async () => {
  const trx = trxID("IMP");
  const thirtyDaysAgo = new Date(Date.now() - 30 * 24 * 60 * 60 * 1000);
  const received = await uploadOk(state.device, {
    provider: "bkash",
    sender: "bKash",
    body: bkashBody(trx, "300.00", "order-import"),
    receivedAt: thirtyDaysAgo.toISOString(),
  });
  assert.equal(received.status, "parsed", `an imported message came back ${received.status}`);
  assert.equal(received.state, "SMS_RECEIVED", `an imported message landed in ${received.state}`);

  const tooOld = await upload(state.device, {
    provider: "bkash",
    sender: "bKash",
    body: bkashBody(trxID("OLD"), "300.00", "order-too-old"),
    receivedAt: new Date(Date.now() - 40 * 24 * 60 * 60 * 1000).toISOString(),
  });
  assert.equal(tooOld.status, 400, `a 40 day old message returned ${tooOld.status}`);
  assert.match(tooOld.text, /received_at is outside the accepted window/);
  return "30 days accepted, 40 days refused";
});

await scenario("a trusted bKash message verifies, and a repeat is idempotent", async () => {
  const trx = trxID("BKS");
  const from = payer();
  const body = bkashBody(trx, "1,250.00", "order-bkash", from);
  const receivedAt = new Date().toISOString();
  // Kept so a later scenario can replay the exact stored payment from another
  // account and exercise cross-merchant fingerprint reuse.
  sharedPayment = { trx, body, receivedAt, sender: from };

  const received = await uploadOk(state.device, { provider: "bkash", sender: "bKash", body, receivedAt });
  assert.equal(received.status, "parsed", `status ${received.status}`);
  assert.equal(received.state, "SMS_RECEIVED", `state ${received.state}`);
  assert.ok(received.transaction_id && received.evidence_id, "no transaction or evidence id");

  const verified = await ok("/v1/verify", {
    method: "POST",
    bearer: state.apiKey,
    body: { provider: "bkash", trx_id: trx, amount: 125000, order_id: "order-bkash" },
  });
  assert.equal(verified.result, "verified", `result ${verified.result}`);
  assert.equal(verified.state, "VERIFIED", `state ${verified.state}`);

  const replay = await ok("/v1/verify", {
    method: "POST",
    bearer: state.apiKey,
    body: { provider: "bkash", trx_id: trx, amount: 125000, order_id: "order-bkash" },
  });
  assert.equal(replay.result, "verified", `replay result ${replay.result}`);
  return `${trx} verified then replayed`;
});

// The sender list is what the website's Trusted senders page renders, and that
// page only opens a sender's message history when the count is above zero. The
// count is derived from the evidence rows, so it has to move with them.
await scenario("the sender list reports the messages a sender produced", async () => {
  const list = await ok("/v1/allowed-senders");
  const bkash = list.trusted_senders.find((sender) => sender.provider === "bkash");
  assert.ok(bkash.message_count > 0, `the bKash sender reports ${bkash.message_count} messages`);
  assert.ok(bkash.last_seen_at, "the bKash sender has no last message time");

  // A sender that has produced nothing still reports zero, which is what the
  // page shows instead of an empty history.
  const quiet = list.trusted_senders.find((sender) => sender.provider === "rocket");
  assert.equal(quiet.message_count, 0, `an idle sender reports ${quiet.message_count} messages`);
  assert.equal(quiet.last_seen_at, null, "an idle sender has a last message time");

  // The history the page opens is the same sender's evidence, newest first.
  const history = await ok(`/v1/evidence?sender=bKash&limit=100`);
  assert.ok(history.evidence.length > 0, "the sender's evidence list is empty");
  assert.ok(
    history.evidence.every((item) => item.sender_address.toLowerCase() === "bkash"),
    "the evidence list contains another sender",
  );
  return `${bkash.message_count} messages, newest ${bkash.last_seen_at}`;
});

await scenario("two simultaneous claims settle exactly one order", async () => {
  const trx = trxID("RACE");
  await uploadOk(state.device, { provider: "bkash", sender: "bKash", body: bkashBody(trx, "900.00", "order-race") });
  const claims = await Promise.all(
    ["order-race-a", "order-race-b"].map((order) =>
      ok("/v1/verify", {
        method: "POST",
        bearer: state.apiKey,
        body: { provider: "bkash", trx_id: trx, amount: 90000, order_id: order },
      }),
    ),
  );
  const results_ = claims.map((claim) => claim.result).sort();
  assert.deepEqual(results_, ["already_used", "verified"], `claims returned ${results_.join(", ")}`);
  return results_.join(" + ");
});

await scenario("an amount mismatch is rejected and the order records it", async () => {
  const trx = trxID("MISM");
  await uploadOk(state.device, { provider: "bkash", sender: "bKash", body: bkashBody(trx, "1,250.00", "order-mismatch") });
  const response = await ok("/v1/verify", {
    method: "POST",
    bearer: state.apiKey,
    body: { provider: "bkash", trx_id: trx, amount: 1000, order_id: "order-mismatch" },
  });
  assert.equal(response.result, "amount_mismatch", `result ${response.result}`);
  assert.equal(response.state, "REJECTED", `state ${response.state}`);
  const events = await ok("/v1/fraud/events?kind=amount_mismatch");
  assert.ok(events.fraud_events.length > 0, "no amount mismatch fraud event");
  return response.result;
});

await scenario("an unknown TrxID is not_found and never invents an order", async () => {
  const response = await ok("/v1/verify", {
    method: "POST",
    bearer: state.apiKey,
    body: { provider: "bkash", trx_id: "FAKE00000X", amount: 100, order_id: "order-missing" },
  });
  assert.equal(response.result, "not_found", `result ${response.result}`);
  return response.result;
});

await scenario("a lookalike message from a personal number is refused and not stored", async () => {
  const trx = trxID("DLE");
  // The exact shape from the review brief, sent from a personal number.
  const body = bkashBody(trx, "4,060.00", "leh gorib", "01779469204");
  const receivedAt = new Date().toISOString();

  const result = await upload(state.device, { provider: "bkash", sender: "01779469204", body, receivedAt });
  assert.equal(result.status, 422, `an untrusted sender returned ${result.status}`);
  assert.equal(result.data.status, "rejected", `status ${result.data.status}`);
  assert.equal(result.data.state, "SENDER_REJECTED", `state ${result.data.state}`);
  assert.equal(result.data.risk_level, "critical", `risk level ${result.data.risk_level}`);

  const events = await ok("/v1/fraud/events?kind=untrusted_sender");
  assert.ok(events.fraud_events.length > 0, "no untrusted sender fraud event");
  // The fabricated TrxID can never verify.
  const response = await ok("/v1/verify", {
    method: "POST",
    bearer: state.apiKey,
    body: { provider: "bkash", trx_id: trx, amount: 406000, order_id: "order-fake" },
  });
  assert.equal(response.result, "not_found", `a fabricated payment returned ${response.result}`);
  return `${result.status} then not_found`;
});

await scenario("the provider comes from the address, not the message body", async () => {
  const trx = trxID("MIX");
  const result = await upload(state.device, {
    provider: "nagad",
    sender: "bKash",
    body: bkashBody(trx, "1,250.00", "order-mix"),
  });
  assert.equal(result.status, 422, `a mismatched provider returned ${result.status}`);
  assert.equal(result.data.state, "SENDER_REJECTED", `state ${result.data.state}`);
  return `${result.status}`;
});

await scenario("an identical retry is idempotent but a changed duplicate is suspected", async () => {
  const trx = trxID("DUP");
  const body = bkashBody(trx, "1,250.00", "order-dup");
  const first = await uploadOk(state.device, { provider: "bkash", sender: "bKash", body });
  const retry = await uploadOk(state.device, { provider: "bkash", sender: "bKash", body });
  assert.equal(retry.evidence_id, first.evidence_id, "an identical retry stored a second evidence row");
  assert.equal(retry.transaction_id, first.transaction_id, "an identical retry created a second transaction");

  // The same TrxID with different content is a real duplicate claim.
  const changed = await uploadOk(state.device, {
    provider: "bkash",
    sender: "bKash",
    body: bkashBody(trx, "9,999.00", "order-dup"),
  });
  assert.equal(changed.state, "FRAUD_SUSPECTED", `a changed duplicate state ${changed.state}`);
  const events = await ok("/v1/fraud/events?kind=duplicate_transaction");
  assert.ok(events.fraud_events.length > 0, "no duplicate transaction event");
  // A quarantined transaction is never approved automatically.
  const response = await ok("/v1/verify", {
    method: "POST",
    bearer: state.apiKey,
    body: { provider: "bkash", trx_id: trx, amount: 125000, order_id: "order-dup" },
  });
  assert.notEqual(response.result, "verified", "a suspected transaction was verified");
  return `retry idempotent, change → ${changed.state}`;
});

await scenario("one transaction can never settle two orders", async () => {
  const trx = trxID("USE");
  await uploadOk(state.device, { provider: "bkash", sender: "bKash", body: bkashBody(trx, "1,250.00", "order-use-1") });
  const first = await ok("/v1/verify", {
    method: "POST",
    bearer: state.apiKey,
    body: { provider: "bkash", trx_id: trx, amount: 125000, order_id: "order-use-1" },
  });
  assert.equal(first.result, "verified", `first order ${first.result}`);
  const second = await ok("/v1/verify", {
    method: "POST",
    bearer: state.apiKey,
    body: { provider: "bkash", trx_id: trx, amount: 125000, order_id: "order-use-2" },
  });
  assert.equal(second.result, "already_used", `second order ${second.result}`);
  return `${first.result} + ${second.result}`;
});

await scenario("Nagad and Rocket messages parse and verify with their own wording", async () => {
  const nagadTrx = trxID("NGD");
  const nagad = await uploadOk(state.device, {
    provider: "nagad",
    sender: "Nagad",
    body: `Nagad: Money Received. Tk 750.00 from 01800000000. TxnID: ${nagadTrx}. Ref: order-nagad.`,
  });
  assert.equal(nagad.status, "parsed", `nagad status ${nagad.status}`);
  const nagadVerified = await ok("/v1/verify", {
    method: "POST",
    bearer: state.apiKey,
    body: { provider: "nagad", trx_id: nagadTrx, amount: 75000, order_id: "order-nagad" },
  });
  assert.equal(nagadVerified.result, "verified", `nagad result ${nagadVerified.result}`);

  // A unique TrxID per run, like the Nagad message above. A fixed one would be
  // the same payment every run, and a second account claiming it is exactly what
  // the cross-merchant reuse signal is for.
  const rocketTrx = trxID("RCK");
  const rocket = await uploadOk(state.device, {
    provider: "rocket",
    sender: "Rocket",
    body: `Rocket: You have received Tk 1,000.00 from 01711111111. TxnID: ${rocketTrx}. Reference: order-rocket.`,
  });
  assert.equal(rocket.status, "parsed", `rocket status ${rocket.status}`);
  const rocketVerified = await ok("/v1/verify", {
    method: "POST",
    bearer: state.apiKey,
    body: { provider: "rocket", trx_id: rocketTrx, amount: 100000, order_id: "order-rocket" },
  });
  assert.equal(rocketVerified.result, "verified", `rocket result ${rocketVerified.result}`);
  return "nagad + rocket verified";
});

await scenario("an unreadable message is kept for review and can never verify", async () => {
  const balance = await uploadOk(state.device, {
    provider: "bkash",
    sender: "bKash",
    body: "Your balance is Tk 500.00. Thank you for using the service.",
  });
  assert.equal(balance.status, "unparsed", `a balance message status ${balance.status}`);
  const malformed = await uploadOk(state.device, {
    provider: "bkash",
    sender: "bKash",
    body: "You have received Tk 100.00 from 01700000000. TrxID ab-12",
  });
  assert.equal(malformed.status, "unparsed", `a malformed TrxID status ${malformed.status}`);
  const evidence = await ok("/v1/evidence?parse_status=unparsed");
  assert.ok(evidence.evidence.length >= 2, "unparsed evidence was not retained");
  return `${balance.status} + ${malformed.status}`;
});

await scenario("OTP and PIN messages are refused before storage", async () => {
  const otp = await upload(state.device, {
    provider: "bkash",
    sender: "bKash",
    body: "Your bKash verification code is 123456. Do not share this OTP.",
  });
  assert.equal(otp.status, 422, `an OTP upload returned ${otp.status}`);
  assert.match(otp.text, /OTP or PIN/i);
  return `${otp.status}`;
});

await scenario("a repeated nonce is refused", async () => {
  const body = "{}";
  const headers = signedHeaders(state.device.id, state.device.secret, "POST", "/v1/device/heartbeat", body);
  const first = await fetch(base + "/v1/device/heartbeat", {
    method: "POST",
    headers: { "Content-Type": "application/json", ...headers },
    body,
  });
  assert.equal(first.status, 200, `first heartbeat ${first.status}`);
  const second = await fetch(base + "/v1/device/heartbeat", {
    method: "POST",
    headers: { "Content-Type": "application/json", ...headers },
    body,
  });
  assert.equal(second.status, 409, `a replayed nonce returned ${second.status}`);
  return "200 then 409";
});

await scenario("pausing a sender stops trusting it, and resuming restores trust", async () => {
  const list = await deviceOk(state.device, "GET", "/v1/device/trusted-senders");
  const bkash = list.trusted_senders.find((sender) => sender.provider === "bkash");
  const paused = await deviceOk(state.device, "POST", `/v1/device/trusted-senders/${bkash.id}/status`, {
    status: "disabled",
  });
  assert.ok(paused.config_version > list.config_version, "pausing did not bump the config version");
  const refused = await upload(state.device, {
    provider: "bkash",
    sender: "bKash",
    body: bkashBody(trxID("OFF"), "1,250.00", "order-off"),
  });
  assert.equal(refused.status, 422, `a paused sender returned ${refused.status}`);

  const resumed = await deviceOk(state.device, "POST", `/v1/device/trusted-senders/${bkash.id}/status`, {
    status: "active",
  });
  assert.ok(resumed.config_version > paused.config_version, "resuming did not bump the config version");
  const accepted = await uploadOk(state.device, {
    provider: "bkash",
    sender: "bKash",
    body: bkashBody(trxID("ON"), "1,250.00", "order-on"),
  });
  assert.equal(accepted.status, "parsed", `a resumed sender returned ${accepted.status}`);
  return "disabled → 422, active → parsed";
});

// The reference inside the SMS used to be compared with the merchant's own order
// id. For a real checkout those never agree, so correct payments were held for
// review and the payer could be restricted for it. The comparison is gone: the
// same message now verifies whatever order id asks for it.
await scenario("a different reference no longer holds the payment", async () => {
  const trx = trxID("REF");
  await uploadOk(state.device, {
    provider: "bkash",
    sender: "bKash",
    body: bkashBody(trx, "1,250.00", "order-ref", REFERENCE_PAYER),
  });
  const response = await ok("/v1/verify", {
    method: "POST",
    bearer: state.apiKey,
    body: { provider: "bkash", trx_id: trx, amount: 125000, order_id: "order-completely-different" },
  });
  assert.equal(response.result, "verified", `result ${response.result}`);
  assert.equal(response.state, "VERIFIED", `state ${response.state}`);

  const events = await ok("/v1/fraud/events");
  assert.ok(
    !events.fraud_events.some((event) => event.order_id === "order-completely-different"),
    "a reference difference raised a fraud event for this order",
  );
  const restricted = await ok("/v1/fraud/restricted");
  assert.ok(
    !restricted.restricted_identifiers.some((item) => item.value_masked === maskedPayer(REFERENCE_PAYER)),
    "a reference difference restricted the payer",
  );
  return `${response.result}, no event, no restriction`;
});

// The hosted checkout has its own key: a publishable one, which is meant to be
// readable in a shop's page. It may open a session and nothing else, and the
// secret key may not open one — the two are refused at each other's endpoint.
await scenario("a publishable key opens a checkout session and cannot verify", async () => {
  // A merchant that has filled in its profile is what a buyer sees on the
  // receipt, so the name is set here before any checkout is opened.
  const profile = await ok("/v1/merchant/profile", {
    method: "PUT",
    csrf: state.csrf,
    body: { full_name: "E2E Seller", business_name: "E2E Threads", phone_number: "01711000000" },
  });
  assert.equal(profile.merchant.business_name, "E2E Threads", "the profile did not save");

  const publishable = await ok("/v1/api-keys", {
    method: "POST",
    csrf: state.csrf,
    body: { name: "Shop page", type: "publishable" },
  });
  assert.ok(publishable.key.startsWith("pk_"), `publishable key ${publishable.key.slice(0, 8)}…`);
  assert.deepEqual(
    publishable.api_key.scopes,
    ["checkout"],
    `scopes ${JSON.stringify(publishable.api_key.scopes)}`,
  );
  state.publishableKey = publishable.key;

  // A publishable key is not a way to verify a payment.
  await expectStatus("/v1/verify", 403, {
    method: "POST",
    bearer: state.publishableKey,
    body: { provider: "bkash", trx_id: "SCOPE00001", amount: 100, order_id: "order-scope" },
  });
  // A secret key is not a way to open a checkout.
  await expectStatus("/v1/checkout/sessions", 403, {
    method: "POST",
    bearer: state.apiKey,
    body: { order_id: "order-scope", amount: 100 },
  });

  // An unregistered order is refused: the public pk_ cannot pick its amount.
  await expectStatus("/v1/checkout/sessions", 403, {
    method: "POST",
    bearer: state.publishableKey,
    body: { order_id: "A-7001", amount: 30000 },
  });
  await ok("/v1/checkout/orders", {
    method: "POST",
    bearer: state.apiKey,
    body: { order_id: "A-7001", amount: 30000 },
  });
  // A wrong amount for a registered order is refused too.
  await expectStatus("/v1/checkout/sessions", 403, {
    method: "POST",
    bearer: state.publishableKey,
    body: { order_id: "A-7001", amount: 1 },
  });
  const created = await ok("/v1/checkout/sessions", {
    method: "POST",
    bearer: state.publishableKey,
    body: { order_id: "A-7001", amount: 30000 },
  });
  assert.ok(created.token, "no checkout token");
  assert.ok(created.checkout_url.endsWith(`/checkout/${created.token}`), `checkout url ${created.checkout_url}`);
  assert.equal(created.session.state, "OPEN", `state ${created.session.state}`);
  assert.equal(created.session.amount_paisa, 30000, `amount ${created.session.amount_paisa}`);
  assert.ok(/^PLX-[0-9A-F]{8}$/.test(created.session.reference), `reference ${created.session.reference}`);
  state.checkout = created;

  // The buyer's page reads the session with no key at all.
  const read = await ok(`/v1/checkout/sessions/${created.token}`);
  assert.equal(read.session.order_id, "A-7001", `order ${read.session.order_id}`);
  assert.equal(read.session.merchant, "E2E Threads", `the buyer sees the payee as ${read.session.merchant}`);
  assert.equal(read.session.merchant_phone, "01711000000", `contact ${read.session.merchant_phone}`);
  assert.ok(read.providers.length >= 3, `providers ${read.providers.length}`);
  assert.ok(
    read.providers.every((provider) => provider.display_name.length > 0),
    "a provider has no display name",
  );
  assert.ok(!JSON.stringify(read).includes("merchant_id"), "the public session leaks the merchant id");

  await expectStatus("/v1/checkout/sessions/not-a-real-token-at-all", 404);
  return `pk_ opens the session, plx_ is refused there, and vice versa`;
});

// The buyer's path: a payment the server has not seen yet is retryable, the same
// TrxID then verifies, and the receipt names the payment.
await scenario("a buyer's checkout verifies the payment and produces a receipt", async () => {
  const { token, session } = state.checkout;
  const trx = trxID("CHK");

  // The buyer types a TrxID the server has not received: not a failure.
  const early = await ok(`/v1/checkout/sessions/${token}/verify`, {
    method: "POST",
    body: { provider: "bkash", trx_id: trx },
  });
  assert.equal(early.result, "not_found", `result ${early.result}`);
  assert.equal(early.session.state, "OPEN", `state ${early.session.state}`);
  assert.ok(early.message, "a retryable miss does not explain itself");

  // The phone uploads the payment, and the buyer tries again.
  await uploadOk(state.device, {
    provider: "bkash",
    sender: "bKash",
    body: bkashBody(trx, "300.00", session.order_id, payer()),
  });
  const verified = await ok(`/v1/checkout/sessions/${token}/verify`, {
    method: "POST",
    body: { provider: "bkash", trx_id: trx },
  });
  assert.equal(verified.result, "verified", `result ${verified.result}`);
  assert.equal(verified.session.state, "VERIFIED", `state ${verified.session.state}`);
  assert.equal(verified.session.trx_id, trx, `trx ${verified.session.trx_id}`);
  assert.equal(verified.session.amount_paisa, 30000, `amount ${verified.session.amount_paisa}`);
  assert.equal(verified.session.provider_name, "bKash", `provider name ${verified.session.provider_name}`);
  assert.ok(verified.session.completed_at, "a verified session has no completion time");
  // The receipt shows the payer masked, and never in full.
  assert.ok(
    /^\d{4}\*+\d{2}$/.test(verified.session.payer ?? ""),
    `payer is not masked: ${verified.session.payer}`,
  );

  // A decided session cannot be decided again, and a reload still shows it.
  await expectStatus(`/v1/checkout/sessions/${token}/verify`, 409, {
    method: "POST",
    body: { provider: "bkash", trx_id: trx },
  });
  const reloaded = await ok(`/v1/checkout/sessions/${token}`);
  assert.equal(reloaded.session.state, "VERIFIED", `state after reload ${reloaded.session.state}`);
  assert.equal(reloaded.session.trx_id, trx, "the receipt lost the payment after a reload");

  // A real payment for the wrong amount closes the session as failed.
  await ok("/v1/checkout/orders", {
    method: "POST",
    bearer: state.apiKey,
    body: { order_id: "A-7002", amount: 500000 },
  });
  const other = await ok("/v1/checkout/sessions", {
    method: "POST",
    bearer: state.publishableKey,
    body: { order_id: "A-7002", amount: 500000 },
  });
  const smallTrx = trxID("SMALL");
  await uploadOk(state.device, {
    provider: "bkash",
    sender: "bKash",
    body: bkashBody(smallTrx, "5.00", "A-7002", payer()),
  });
  const mismatch = await ok(`/v1/checkout/sessions/${other.token}/verify`, {
    method: "POST",
    body: { provider: "bkash", trx_id: smallTrx },
  });
  assert.equal(mismatch.result, "amount_mismatch", `result ${mismatch.result}`);
  assert.equal(mismatch.session.state, "FAILED", `state ${mismatch.session.state}`);
  return `not_found → verified → receipt, then a wrong amount fails`;
});

// Three payments that do not match their order raise three events for the payer,
// which is what still marks a payer as repeatedly suspicious. The reference
// mismatch used to be the other trigger; it compared two unrelated identifiers,
// so it is gone and this is the path that remains.
await scenario("repeatedly flagged payments restrict the payer, and the review gate holds", async () => {
  for (let index = 0; index < 3; index += 1) {
    const order = `order-repeated-${index}`;
    const trx = trxID("REP");
    await uploadOk(state.device, {
      provider: "bkash",
      sender: "bKash",
      body: bkashBody(trx, "1,250.00", order, REPEATED_PAYER),
    });
    const flagged = await ok("/v1/verify", {
      method: "POST",
      bearer: state.apiKey,
      body: { provider: "bkash", trx_id: trx, amount: 99900, order_id: order },
    });
    assert.equal(flagged.result, "amount_mismatch", `flagged result ${flagged.result}`);
  }

  const trx = trxID("APPR");
  await uploadOk(state.device, {
    provider: "bkash",
    sender: "bKash",
    body: bkashBody(trx, "1,250.00", "order-review", REPEATED_PAYER),
  });
  const response = await ok("/v1/verify", {
    method: "POST",
    bearer: state.apiKey,
    body: { provider: "bkash", trx_id: trx, amount: 125000, order_id: "order-review" },
  });
  assert.equal(response.result, "under_review", `a repeatedly flagged payer result ${response.result}`);

  const restricted = await ok("/v1/fraud/restricted");
  const entry = restricted.restricted_identifiers.find((item) => item.value_masked === maskedPayer(REPEATED_PAYER));
  assert.ok(entry, `the payer was not restricted: ${JSON.stringify(restricted.restricted_identifiers)}`);

  // An approval on the merchant's word alone is refused.
  await expectStatus("/v1/orders/order-review/review", 400, {
    method: "POST",
    csrf: state.csrf,
    body: { decision: "approve", note: "looks fine" },
  });
  // With an independent reference it goes through.
  const reviewed = await ok("/v1/orders/order-review/review", {
    method: "POST",
    csrf: state.csrf,
    body: { decision: "approve", note: "confirmed on the provider statement", verification_reference: "stmt-e2e-001" },
  });
  assert.equal(reviewed.order.state, "VERIFIED", `reviewed order state ${reviewed.order.state}`);

  // The restriction is lifted so the customer is not blocked for ever.
  const lifted = await ok("/v1/fraud/restricted?include_lifted=true");
  const liftedEntry = lifted.restricted_identifiers.find((item) => item.value_masked === maskedPayer(REPEATED_PAYER));
  assert.ok(liftedEntry?.lifted_at, "the restriction was not lifted after the approval");

  const audit = await ok("/v1/audit-logs?subject_type=payment_order");
  assert.ok(
    audit.audit_logs.some((log) => log.action.startsWith("order.review.")),
    "the review was not audited",
  );
  return `${response.result} → reviewed → ${reviewed.order.state}`;
});

await scenario("a second merchant sees nothing of the first merchant's data", async () =>
  isolated(async () => {
    const email = `e2e-other-${Date.now()}@example.test`;
    const password = "paylix-e2e-password-other";
    state.secondMerchant = { email, password };
    const other = await ok("/v1/auth/register", {
      method: "POST",
      body: { email, password },
    });
    const otherKey = await ok("/v1/api-keys", { method: "POST", csrf: other.csrf_token, body: { name: "Other store" } });
    const isolation = await ok("/v1/verify", {
      method: "POST",
      bearer: otherKey.key,
      body: { provider: "bkash", trx_id: sharedPayment.trx, amount: 125000, order_id: "order-other" },
    });
    assert.equal(isolation.result, "not_found", `another merchant saw the TrxID: ${isolation.result}`);
    return isolation.result;
  }),
);

await scenario("the same payment fingerprint under a second account is flagged", async () =>
  isolated(async () => {
    const email = `e2e-reuse-${Date.now()}@example.test`;
    const reuse = await ok("/v1/auth/register", { method: "POST", body: { email, password: "paylix-e2e-password-reuse" } });
    const pairing = await ok("/v1/devices/pairing", { method: "POST", csrf: reuse.csrf_token });
    const paired = await ok("/v1/pair", { method: "POST", body: { code: pairing.pairing.code, device_name: "Reuse phone" } });
    const device = { id: paired.device.id, secret: paired.secret };
    // Trust the same originating address so the ingest reaches fingerprinting
    // rather than stopping at the trust check. The originating address is part of
    // the fingerprint, so it must be identical for the reuse to be detected.
    await deviceOk(device, "POST", "/v1/device/trusted-senders", {
      mode: "add",
      senders: [{ provider: "bkash", sender_id: "bKash", source: "app_inbox" }],
    });
    // The identical body, address and received time produce the same fingerprint
    // as the payment the first merchant already stored.
    const result = await upload(device, {
      provider: "bkash",
      sender: "bKash",
      body: sharedPayment.body,
      receivedAt: sharedPayment.receivedAt,
    });
    assert.equal(result.status, 201, `reuse upload → ${result.status} ${result.text}`);
    assert.equal(result.data.state, "FRAUD_SUSPECTED", `cross-merchant reuse state ${result.data.state}`);
    const events = await ok("/v1/fraud/events?kind=cross_merchant_reuse");
    assert.ok(events.fraud_events.length > 0, "no cross merchant reuse event");
    return result.data.state;
  }),
);

await scenario("the dashboard, evidence, order and fraud reads return real rows", async () => {
  const summary = await ok("/v1/dashboard/summary");
  assert.ok(summary.summary.total_transactions > 0, "no transactions in the summary");
  assert.equal(summary.summary.trusted_senders, 3, `trusted senders ${summary.summary.trusted_senders}`);
  assert.ok(typeof summary.summary.verified_amount_paisa === "number", "no verified amount");
  assert.ok(
    ["no_device", "monitoring_off", "never_synced", "monitoring"].includes(summary.summary.device_monitoring_status),
    `unexpected monitoring status ${summary.summary.device_monitoring_status}`,
  );

  const transactions = await ok("/v1/transactions?limit=5");
  assert.ok(transactions.transactions.length > 0, "no transactions listed");
  const detail = await ok(`/v1/transactions/${transactions.transactions[0].id}`);
  assert.ok(detail.transaction.id, "no transaction in the detail");
  assert.ok(Array.isArray(detail.evidence), "no evidence in the transaction detail");

  await expectStatus("/v1/transactions?state=NOPE", 400);
  const orders = await ok("/v1/orders?state=UNDER_REVIEW");
  assert.ok(Array.isArray(orders.orders), "no orders array");
  const events = await ok("/v1/fraud/events?state=open");
  assert.ok(Array.isArray(events.fraud_events), "no fraud events array");
  const providers = await ok("/v1/providers");
  const bkash = providers.providers.find((provider) => provider.provider === "bkash");
  assert.ok(bkash, "bkash missing from the provider catalog");
  assert.equal(bkash.confirmed, false, "the catalog claims a confirmed parser");
  assert.ok(bkash.sender_addresses.length > 0, "no published sender addresses");
  return `${summary.summary.total_transactions} transactions`;
});

await scenario("the provider catalog is read-only over the web", async () => {
  await expectStatus("/v1/providers", 405, { method: "POST", csrf: state.csrf, body: { provider: "bkash" } });
  await expectStatus("/v1/devices/not-a-uuid", 404, { method: "DELETE", csrf: state.csrf });
  return "405 on write";
});

await scenario("review input is validated and a malformed body is refused", async () => {
  await expectStatus("/v1/orders/order-any/review", 400, {
    method: "POST",
    csrf: state.csrf,
    body: { decision: "maybe" },
  });
  await expectStatus("/v1/orders/order-any/review", 400, {
    method: "POST",
    csrf: state.csrf,
    body: { decision: "approve", verification_reference: "stmt-1", state: "VERIFIED" },
  });
  await expectStatus("/v1/orders/order-any/review", 404, {
    method: "POST",
    csrf: state.csrf,
    body: { decision: "reject", note: "not mine" },
  });
  await expectStatus("/v1/orders/order-any/review", 400, {
    method: "POST",
    csrf: state.csrf,
    body: "{not json",
  });
  // There is no way for a client to set a payment state.
  await expectStatus(`/v1/transactions/${crypto.randomUUID()}`, 405, {
    method: "POST",
    csrf: state.csrf,
    body: { state: "VERIFIED" },
  });
  return "400/404/405 as expected";
});

await scenario("a private webhook URL is refused, then saving and rotating works", async () => {
  await expectStatus("/v1/webhook", 400, {
    method: "PUT",
    csrf: state.csrf,
    body: { url: "https://127.0.0.1/hook", active: false },
  });
  const saved = await ok("/v1/webhook", {
    method: "PUT",
    csrf: state.csrf,
    body: { url: "https://example.com/swippay-e2e", active: false },
  });
  assert.ok(saved.secret, "no webhook secret");
  const rotated = await ok("/v1/webhook/rotate", { method: "POST", csrf: state.csrf });
  assert.ok(rotated.secret && rotated.secret !== saved.secret, "the secret did not rotate");
  return saved.webhook.url;
});

// --- workspace, security and developer tools --------------------------------

await scenario("the transaction list pages by cursor, searches, sorts and refuses bad input", async () => {
  const first = await ok("/v1/transactions?limit=2");
  assert.ok(first.transactions.length > 0, "no transactions on the first page");
  assert.ok(first.transactions.length <= 2, "limit was not applied");
  assert.ok(first.pagination, "no pagination object");
  assert.ok(first.pagination.total > 0, `total ${first.pagination.total}`);
  assert.ok(first.pagination.has_more, "a merchant with more than two rows reported no more pages");
  assert.ok(first.pagination.next_cursor, "has_more without a cursor");

  // Newest first, so created_at must never increase down a page.
  const stamps = first.transactions.map((item) => Date.parse(item.created_at));
  for (let i = 1; i < stamps.length; i += 1) {
    assert.ok(stamps[i - 1] >= stamps[i], "the newest sort is not descending");
  }

  const second = await ok(
    `/v1/transactions?limit=2&cursor=${encodeURIComponent(first.pagination.next_cursor)}`,
  );
  const firstIDs = new Set(first.transactions.map((item) => item.id));
  for (const item of second.transactions) {
    assert.ok(!firstIDs.has(item.id), `the row ${item.id} appeared on two pages`);
  }

  // The oldest sort must put the first page's newest row last overall.
  const oldest = await ok("/v1/transactions?limit=1&sort=oldest");
  assert.ok(
    Date.parse(oldest.transactions[0].created_at) <= Date.parse(first.transactions[0].created_at),
    "the oldest sort did not start with the earliest row",
  );

  // Free text finds the payment the earlier scenarios stored.
  const found = await ok(`/v1/transactions?q=${encodeURIComponent(sharedPayment.trx)}`);
  assert.equal(found.transactions.length, 1, `search returned ${found.transactions.length} rows`);
  assert.equal(found.transactions[0].trx_id, sharedPayment.trx, "search returned another row");

  // A date window that contains today keeps rows; one in the past drops them.
  const today = new Date().toISOString().slice(0, 10);
  const windowed = await ok(`/v1/transactions?from=${today}&to=${today}`);
  assert.ok(windowed.transactions.length > 0, "today's window returned nothing");
  const past = await ok("/v1/transactions?from=2001-01-01&to=2001-01-02");
  assert.equal(past.transactions.length, 0, "a past window returned rows");

  await expectStatus("/v1/transactions?cursor=not-a-cursor", 400);
  await expectStatus("/v1/transactions?sort=sideways", 400);
  await expectStatus("/v1/transactions?from=nonsense", 400);
  await expectStatus("/v1/transactions?from=2026-01-02&to=2026-01-01", 400);
  return `${first.pagination.total} rows, second page of ${second.transactions.length}`;
});

await scenario("the metrics endpoint buckets real payments by day, provider and state", async () => {
  const today = await ok("/v1/dashboard/metrics?range=today");
  assert.equal(today.metrics.series.length, 1, `today returned ${today.metrics.series.length} days`);
  assert.ok(today.metrics.total_transactions > 0, "today has no transactions at all");

  // A default window is seven inclusive days, and a quiet day is a real zero row.
  const week = await ok("/v1/dashboard/metrics");
  assert.equal(week.metrics.series.length, 7, `the default window returned ${week.metrics.series.length} days`);
  const days = week.metrics.series.map((point) => point.day);
  assert.equal(new Set(days).size, 7, "the series has a repeated day");
  for (const point of week.metrics.series) {
    for (const field of ["verified_count", "verified_amount_paisa", "received_count", "rejected_count",
      "under_review_count", "suspicious_count"]) {
      assert.equal(typeof point[field], "number", `${point.day}.${field} is not a number`);
    }
  }
  assert.equal(typeof week.metrics.verification_success_rate, "number", "no success rate");
  assert.ok(week.metrics.verification_success_rate >= 0 && week.metrics.verification_success_rate <= 1,
    `the success rate is not a fraction: ${week.metrics.verification_success_rate}`);

  // The breakdowns only ever name a real provider and a real state, and every
  // key comes from a query rather than a template.
  assert.ok(Array.isArray(week.metrics.by_provider), "no provider breakdown");
  for (const row of week.metrics.by_provider) {
    assert.ok(["bkash", "nagad", "rocket"].includes(row.key), `unknown provider ${row.key}`);
    assert.ok(row.count > 0, `provider ${row.key} has no count`);
  }
  assert.ok(Array.isArray(week.metrics.by_state) && week.metrics.by_state.length > 0, "no state breakdown");
  const total = week.metrics.by_state.reduce((sum, row) => sum + row.count, 0);
  assert.equal(total, week.metrics.total_transactions, "the state breakdown disagrees with the total");

  // A custom window is inclusive, and both ends are required.
  const to = new Date();
  const from = new Date(to.getTime() - 2 * 24 * 60 * 60 * 1000);
  const custom = await ok(
    `/v1/dashboard/metrics?range=custom&from=${from.toISOString().slice(0, 10)}&to=${to.toISOString().slice(0, 10)}`,
  );
  assert.equal(custom.metrics.series.length, 3, `the custom window returned ${custom.metrics.series.length} days`);

  await expectStatus("/v1/dashboard/metrics?range=nonsense", 400);
  await expectStatus("/v1/dashboard/metrics?range=custom", 400);
  return `${week.metrics.total_transactions} payments over 7 days`;
});

await scenario("the CSV export streams a real file that follows the filters", async () => {
  const csv = await request("/v1/transactions/export.csv");
  assert.equal(csv.status, 200, `export → ${csv.status} ${csv.text.slice(0, 200)}`);
  assert.match(csv.response.headers.get("content-type") ?? "", /text\/csv/);
  assert.match(
    csv.response.headers.get("content-disposition") ?? "",
    /attachment; filename="swippay-transactions-\d{4}-\d{2}-\d{2}\.csv"/,
  );
  const lines = csv.text.trim().split("\n").map((line) => line.replace(/\r$/, ""));
  assert.ok(lines.length >= 2, "the export has no data rows");
  assert.equal(
    lines[0],
    "created_at,occurred_at,provider,trx_id,amount_paisa,amount_taka,sender_number,reference,state,risk_level,risk_score,claimed_order_id,reviewed_at",
  );
  const cells = lines[1].split(",");
  assert.match(cells[3], /^[A-Za-z0-9]+$/, `trx_id cell is ${cells[3]}`);
  assert.match(cells[4], /^\d+$/, `amount_paisa cell is ${cells[4]}`);
  assert.match(cells[5], /^-?\d+\.\d{2}$/, `amount_taka cell is ${cells[5]}`);

  // The same filters as the list endpoint apply.
  const verified = await request("/v1/transactions/export.csv?state=VERIFIED");
  assert.equal(verified.status, 200, `filtered export → ${verified.status}`);
  const filtered = verified.text.trim().split("\n").slice(1).map((line) => line.replace(/\r$/, ""));
  assert.ok(filtered.length > 0, "no verified rows were exported");
  for (const line of filtered) {
    assert.equal(line.split(",")[8], "VERIFIED", `a filtered export row is ${line.split(",")[8]}`);
  }

  const orders = await request("/v1/orders/export.csv");
  assert.equal(orders.status, 200, `order export → ${orders.status}`);
  assert.match(orders.text.split("\n")[0], /^order_id,state,expected_amount_paisa,amount_taka,/);

  await expectStatus("/v1/transactions/export.csv?state=NOPE", 400);
  return `${lines.length - 1} rows exported`;
});

await scenario("an invite creates a member, roles gate writes and removal ends the session", async () => {
  const email = `e2e-member-${Date.now()}@example.test`;
  const memberPassword = "paylix-member-password";
  const invite = await ok("/v1/team/invites", {
    method: "POST",
    csrf: state.csrf,
    body: { email, role: "viewer" },
  });
  assert.match(invite.code, /^\d{8}$/, `invite code ${invite.code}`);
  assert.ok(invite.invite.expires_at, "the invitation has no expiry");

  // An address that already has an account cannot be invited, and a role that
  // cannot be assigned is refused.
  await expectStatus("/v1/team/invites", 409, {
    method: "POST",
    csrf: state.csrf,
    body: { email: state.email, role: "viewer" },
  });
  await expectStatus("/v1/team/invites", 400, {
    method: "POST",
    csrf: state.csrf,
    body: { email: `e2e-owner-${Date.now()}@example.test`, role: "owner" },
  });

  let memberID = "";
  const joined = await isolated(async () => {
    await expectStatus("/v1/team/invites/accept", 401, {
      method: "POST",
      body: { code: "00000000", password: memberPassword },
    });
    await expectStatus("/v1/team/invites/accept", 400, {
      method: "POST",
      body: { code: invite.code, password: "short" },
    });
    const accepted = await ok("/v1/team/invites/accept", {
      method: "POST",
      body: { code: invite.code, password: memberPassword },
    });
    memberID = accepted.member.id;
    assert.equal(accepted.role, "viewer", `role ${accepted.role}`);
    assert.equal(accepted.user.owner, false, "a member was reported as the owner");
    assert.equal(accepted.user.member_id, memberID, "the session names another member");

    // Reading is allowed for every role, including the weakest.
    const read = await ok("/v1/transactions?limit=1");
    assert.ok(Array.isArray(read.transactions), "a viewer could not read transactions");

    // A settings write and a review write are both refused by role.
    const settings = await expectStatus("/v1/api-keys", 403, {
      method: "POST",
      csrf: accepted.csrf_token,
      body: { name: "Not allowed" },
    });
    assert.equal(settings.data.error, "your role cannot change settings");
    const review = await expectStatus("/v1/orders/order-any/review", 403, {
      method: "POST",
      csrf: accepted.csrf_token,
      body: { decision: "reject", note: "Not allowed" },
    });
    assert.equal(review.data.error, "your role cannot review payments");
    return `member ${accepted.role}`;
  });

  // The invitation is one-time: the same code cannot be accepted again.
  await isolated(async () => {
    await expectStatus("/v1/team/invites/accept", 401, {
      method: "POST",
      body: { code: invite.code, password: memberPassword },
    });
    // The member can now sign in on their own.
    const login = await ok("/v1/auth/login", { method: "POST", body: { email, password: memberPassword } });
    assert.equal(login.role, "viewer", `member login role ${login.role}`);
  });

  // The owner changes the role, sees them on the team, then removes them.
  const changed = await ok(`/v1/team/members/${memberID}/role`, {
    method: "POST",
    csrf: state.csrf,
    body: { role: "operator" },
  });
  assert.equal(changed.member.role, "operator", `role after change ${changed.member.role}`);
  const team = await ok("/v1/team");
  assert.ok(team.members.some((member) => member.id === memberID), "the member is missing from the team");
  assert.equal(team.owner.role, "owner", "the owner is not labelled as owner");
  assert.ok(team.roles.includes("operator"), "operator is not assignable");
  assert.ok(!team.roles.includes("owner"), "owner must not be an assignable role");
  await expectStatus(`/v1/team/members/${memberID}/role`, 400, {
    method: "POST",
    csrf: state.csrf,
    body: { role: "owner" },
  });
  await expectStatus(`/v1/team/members/not-a-uuid/role`, 404, {
    method: "POST",
    csrf: state.csrf,
    body: { role: "viewer" },
  });

  await expectStatus(`/v1/team/members/${memberID}`, 204, { method: "DELETE", csrf: state.csrf });
  // A removed member no longer exists as far as signing in is concerned.
  await isolated(async () => {
    await expectStatus("/v1/auth/login", 401, { method: "POST", body: { email, password: memberPassword } });
  });
  await expectStatus(`/v1/team/members/${memberID}`, 404, { method: "DELETE", csrf: state.csrf });
  return joined;
});

await scenario("two-factor is required at sign-in, single use, and recovery codes work once", async () =>
  isolated(async () => {
    const email = `e2e-2fa-${Date.now()}@example.test`;
    const password = "paylix-e2e-password";
    const account = await ok("/v1/auth/register", { method: "POST", body: { email, password } });
    const csrf = account.csrf_token;

    const before = await ok("/v1/merchant/2fa");
    assert.equal(before.enabled, false, "two-factor started enabled");
    assert.equal(before.recovery_codes_remaining, 0, "codes were issued before enrolment");

    const setup = await ok("/v1/merchant/2fa/setup", { method: "POST", csrf });
    assert.ok(setup.secret && setup.secret.length >= 16, `secret ${setup.secret}`);
    assert.match(
      setup.provisioning_uri,
      /^otpauth:\/\/totp\/.*[?&]secret=[A-Z2-7]+&issuer=SwipPay&algorithm=SHA1&digits=6&period=30$/,
      `provisioning uri ${setup.provisioning_uri}`,
    );
    // Started but unconfirmed, so it protects nothing yet.
    const unconfirmed = await ok("/v1/merchant/2fa");
    assert.equal(unconfirmed.enabled, false, "an unconfirmed secret already protects the account");
    await expectStatus("/v1/merchant/2fa/confirm", 400, {
      method: "POST",
      csrf,
      body: { code: "000000" },
    });

    // The confirm code is not consumed by the confirmation itself, so a live
    // code taken from the secret is what proves the app works.
    const confirmed = await ok("/v1/merchant/2fa/confirm", {
      method: "POST",
      csrf,
      body: { code: totpCode(setup.secret) },
    });
    assert.equal(confirmed.enabled, true, "the confirmation did not enable two-factor");
    assert.equal(confirmed.recovery_codes.length, 10, `issued ${confirmed.recovery_codes.length} recovery codes`);
    const recovery = confirmed.recovery_codes[0];
    const disableWith = confirmed.recovery_codes[1];

    const after = await ok("/v1/merchant/2fa");
    assert.equal(after.enabled, true, "two-factor is not reported as enabled");
    assert.equal(after.recovery_codes_remaining, 10, `remaining ${after.recovery_codes_remaining}`);

    // A fresh session: the password alone is no longer enough.
    await isolated(async () => {
      const missing = await expectStatus("/v1/auth/login", 401, { method: "POST", body: { email, password } });
      assert.equal(missing.data.two_factor_required, true, `no two-factor hint: ${missing.text}`);
      await expectStatus("/v1/auth/login", 401, {
        method: "POST",
        body: { email, password, code: "000000" },
      });

      // The next step's code is accepted, and then that step is spent.
      const next = totpCode(setup.secret, 30_000);
      const signedIn = await ok("/v1/auth/login", { method: "POST", body: { email, password, code: next } });
      assert.equal(signedIn.user.owner, true, "the owner signed in as a member");
      const reused = await expectStatus("/v1/auth/login", 401, {
        method: "POST",
        body: { email, password, code: next },
      });
      assert.match(reused.data.error, /already used/, `reuse error: ${reused.text}`);

      // A recovery code works, once.
      const used = await ok("/v1/auth/login", { method: "POST", body: { email, password, code: recovery } });
      assert.equal(used.role, "owner", `recovery login role ${used.role}`);
      await expectStatus("/v1/auth/login", 401, {
        method: "POST",
        body: { email, password, code: recovery },
      });
    });

    const spent = await ok("/v1/merchant/2fa");
    assert.equal(spent.recovery_codes_remaining, 9, `remaining ${spent.recovery_codes_remaining}`);

    // Turning it off needs a valid code, and then it is off. The sign-in above
    // already spent the live step, so the other documented path is used here: a
    // still-unused recovery code.
    await expectStatus("/v1/merchant/2fa/disable", 401, { method: "POST", csrf, body: { code: "000000" } });
    const disabled = await ok("/v1/merchant/2fa/disable", {
      method: "POST",
      csrf,
      body: { code: disableWith },
    });
    assert.equal(disabled.enabled, false, "two-factor is still enabled");
    const gone = await ok("/v1/merchant/2fa");
    assert.equal(gone.enabled, false, "the credential survived disable");
    assert.equal(gone.recovery_codes_remaining, 0, "recovery codes survived disable");

    // With nothing enrolled, the password alone signs in again.
    await isolated(async () => {
      const login = await ok("/v1/auth/login", { method: "POST", body: { email, password } });
      assert.equal(login.role, "owner", `role after disable ${login.role}`);
    });
    return "enrol, require, single use, disable";
  }),
);

await scenario("changing the password needs the current one and ends the other sessions", async () =>
  isolated(async () => {
    assert.ok(state.secondMerchant, "the second merchant account was not created");
    const { email, password } = state.secondMerchant;
    const next = "paylix-e2e-password-next";
    // Sign in to the account the isolation scenario created, which still has a
    // live session of its own, so the revocation count has something to count.
    const account = await ok("/v1/auth/login", { method: "POST", body: { email, password } });

    await expectStatus("/v1/merchant/password", 401, {
      method: "POST",
      csrf: account.csrf_token,
      body: { current_password: "not-the-current-password", new_password: next },
    });
    await expectStatus("/v1/merchant/password", 400, {
      method: "POST",
      csrf: account.csrf_token,
      body: { current_password: password, new_password: "too-short" },
    });
    const changed = await ok("/v1/merchant/password", {
      method: "POST",
      csrf: account.csrf_token,
      body: { current_password: password, new_password: next },
    });
    assert.ok(
      changed.sessions_revoked >= 1,
      `the live session from the isolation scenario survived: ${changed.sessions_revoked} revoked`,
    );

    // The live session list names the session in use, and it cannot be revoked
    // through the API.
    const sessions = await ok("/v1/merchant/sessions");
    assert.ok(sessions.sessions.length >= 1, "no sessions listed");
    const current = sessions.sessions.filter((session) => session.current);
    assert.equal(current.length, 1, `${current.length} sessions claim to be the current one`);
    assert.equal(current[0].role, "owner", `session role ${current[0].role}`);
    await expectStatus(`/v1/merchant/sessions/${current[0].id}`, 400, { method: "DELETE", csrf: account.csrf_token });
    await expectStatus(`/v1/merchant/sessions/${crypto.randomUUID()}`, 404, {
      method: "DELETE",
      csrf: account.csrf_token,
    });

    // The old password is gone and the new one works.
    await isolated(async () => {
      await expectStatus("/v1/auth/login", 401, { method: "POST", body: { email, password } });
      const again = await ok("/v1/auth/login", { method: "POST", body: { email, password: next } });
      assert.equal(again.role, "owner", `role after the change ${again.role}`);
    });
    return `${changed.sessions_revoked} other sessions ended`;
  }),
);

await scenario("the webhook delivery log records a test event, and a replay points at it", async () => {
  // The webhook is saved from the previous scenario but switched off, so a test
  // event is refused until it is on.
  await expectStatus("/v1/webhook/test", 400, { method: "POST", csrf: state.csrf });
  const saved = await ok("/v1/webhook", {
    method: "PUT",
    csrf: state.csrf,
    body: { url: "https://example.com/swippay-e2e", active: true },
  });
  assert.equal(saved.webhook.active, true, "the webhook did not switch on");

  const queued = await ok("/v1/webhook/test", { method: "POST", csrf: state.csrf });
  assert.equal(queued.queued, true, `test event ${JSON.stringify(queued)}`);
  assert.equal(queued.event, "webhook.test", `test event name ${queued.event}`);

  const log = await ok("/v1/webhook/deliveries?limit=20");
  const test = log.deliveries.find((entry) => entry.event === "webhook.test");
  assert.ok(test, "the test event is missing from the delivery log");
  // A freshly queued delivery has attempt 0; the worker increments it when it
  // actually calls the receiver, so the shape is asserted rather than a count.
  assert.equal(typeof test.attempt, "number", `attempt ${test.attempt}`);
  assert.equal(typeof test.delivered, "boolean", `delivered ${test.delivered}`);
  assert.ok(test.next_attempt_at, "the queued delivery has no next attempt");
  assert.ok(!test.replayed_from, "a fresh delivery claims to be a replay");

  const replay = await ok(`/v1/webhook/deliveries/${test.id}/replay`, { method: "POST", csrf: state.csrf });
  assert.notEqual(replay.delivery.id, test.id, "the replay reused the original row");
  assert.equal(replay.delivery.replayed_from, test.id, "the replay does not point at the original");
  assert.equal(replay.delivery.event, "webhook.test", "the replay changed the event");

  // The original is still the record of what happened.
  const after = await ok("/v1/webhook/deliveries?limit=20");
  const original = after.deliveries.find((entry) => entry.id === test.id);
  assert.ok(original, "the original delivery disappeared");
  assert.ok(!original.replayed_from, "the original was rewritten as a replay");

  await expectStatus(`/v1/webhook/deliveries/${crypto.randomUUID()}/replay`, 404, {
    method: "POST",
    csrf: state.csrf,
  });
  await expectStatus("/v1/webhook/deliveries/not-a-uuid/replay", 404, { method: "POST", csrf: state.csrf });
  return `${after.deliveries.length} deliveries in the log`;
});

// --- summary ----------------------------------------------------------------

const failed = results.filter((result) => !result.ok);
console.log(`\n${results.length - failed.length}/${results.length} scenarios passed.`);
if (failed.length > 0) {
  console.log("\nFailures:");
  for (const result of failed) console.log(`  - ${result.name}: ${result.detail}`);
}
console.log("\nWarning: every SMS body here is fake. No live bKash, Nagad or Rocket sample was used.");
process.exit(failed.length > 0 ? 1 : 0);
