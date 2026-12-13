// Paylix end-to-end scenarios.
//
// This drives a running API (PAYLIX_API_URL, default http://127.0.0.1:8080)
// against a real PostgreSQL database. It covers the original payment flow plus
// the monitoring, trust, fraud and review behaviour:
//
//   registration, session and CSRF
//   the website can no longer change the trusted sender list
//   pairing, one-time codes and signed device requests
//   device-owned trust: set, disable, re-enable and version bumps
//   provider-specific parsing for bKash, Nagad and Rocket
//   verify, idempotent replay, concurrent claims and one-transaction-one-order
//   amount mismatch, reference mismatch, not found and merchant isolation
//   untrusted lookalike senders, provider-from-address, duplicates and OTP
//   restricted payers, merchant review and restriction lifting
//   cross-merchant fingerprint reuse
//   the dashboard, evidence, fraud, order and audit read surfaces
//   webhook URL validation, saving and secret rotation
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

const RESTRICTED_PAYER = "01911111111";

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

// --- state shared across scenarios -----------------------------------------

const state = {
  email: `e2e-${Date.now()}@example.test`,
  password: "paylix-e2e-password",
  csrf: "",
  apiKey: "",
  device: null,
};

// The exact body, received time and originating address of the first verified
// payment, so later scenarios can replay it from another account.
let sharedPayment = null;

console.log(`Paylix e2e against ${base}\n`);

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

await scenario("the website cannot change the trusted sender list", async () => {
  const add = await expectStatus("/v1/allowed-senders", 403, {
    method: "POST",
    csrf: state.csrf,
    body: { provider: "bkash", sender_id: "bKash" },
  });
  assert.match(add.text, /managed from the Paylix Android app/);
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

  const rocketTrx = "1234ABCD";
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

await scenario("a mismatch of the order reference goes to review and restricts the payer", async () => {
  const trx = trxID("RSTR");
  await uploadOk(state.device, {
    provider: "bkash",
    sender: "bKash",
    body: bkashBody(trx, "1,250.00", "order-ref", RESTRICTED_PAYER),
  });
  const response = await ok("/v1/verify", {
    method: "POST",
    bearer: state.apiKey,
    body: { provider: "bkash", trx_id: trx, amount: 125000, order_id: "order-completely-different" },
  });
  assert.equal(response.result, "under_review", `result ${response.result}`);
  const events = await ok("/v1/fraud/events?kind=invalid_reference");
  assert.ok(events.fraud_events.length > 0, "no invalid reference event");

  const restricted = await ok("/v1/fraud/restricted");
  const entry = restricted.restricted_identifiers.find((item) => item.value_masked === "0191*****11");
  assert.ok(entry, `the payer was not restricted: ${JSON.stringify(restricted.restricted_identifiers)}`);
  return `${response.result} and payer restricted`;
});

await scenario("a restricted payer is never approved automatically and is the only review path", async () => {
  const trx = trxID("APPR");
  await uploadOk(state.device, {
    provider: "bkash",
    sender: "bKash",
    body: bkashBody(trx, "1,250.00", "order-review", RESTRICTED_PAYER),
  });
  const response = await ok("/v1/verify", {
    method: "POST",
    bearer: state.apiKey,
    body: { provider: "bkash", trx_id: trx, amount: 125000, order_id: "order-review" },
  });
  assert.equal(response.result, "under_review", `a restricted payer result ${response.result}`);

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
  const entry = lifted.restricted_identifiers.find((item) => item.value_masked === "0191*****11");
  assert.ok(entry?.lifted_at, "the restriction was not lifted after the approval");

  const audit = await ok("/v1/audit-logs?subject_type=payment_order");
  assert.ok(
    audit.audit_logs.some((log) => log.action.startsWith("order.review.")),
    "the review was not audited",
  );
  return `${response.result} → reviewed → ${reviewed.order.state}`;
});

await scenario("a second merchant sees nothing of the first merchant's data", async () =>
  isolated(async () => {
    const other = await ok("/v1/auth/register", {
      method: "POST",
      body: { email: `e2e-other-${Date.now()}@example.test`, password: "paylix-e2e-password-other" },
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
    body: { url: "https://example.com/paylix-e2e", active: false },
  });
  assert.ok(saved.secret, "no webhook secret");
  const rotated = await ok("/v1/webhook/rotate", { method: "POST", csrf: state.csrf });
  assert.ok(rotated.secret && rotated.secret !== saved.secret, "the secret did not rotate");
  return saved.webhook.url;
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
