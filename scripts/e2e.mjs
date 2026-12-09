import assert from "node:assert/strict";
import crypto from "node:crypto";

const base = process.env.PAYLIX_API_URL ?? "http://127.0.0.1:8080";
const jar = new Map();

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

async function call(path, { method = "GET", body, csrf, bearer } = {}) {
  const headers = { Accept: "application/json" };
  if (body !== undefined) headers["Content-Type"] = "application/json";
  if (csrf) headers["X-CSRF-Token"] = csrf;
  if (bearer) headers.Authorization = `Bearer ${bearer}`;
  if (jar.size) headers.Cookie = cookies();
  const response = await fetch(base + path, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  rememberCookies(response);
  const text = await response.text();
  const data = text ? JSON.parse(text) : null;
  if (!response.ok) {
    throw new Error(`${method} ${path}: ${response.status} ${text}`);
  }
  return data;
}

function signedHeaders(deviceID, secret, method, path, body) {
  const timestamp = Math.floor(Date.now() / 1000).toString();
  const nonce = crypto.randomBytes(24).toString("base64url");
  const bodyHash = crypto.createHash("sha256").update(body).digest("hex");
  const message = `${method.toUpperCase()}\n${path}\n${timestamp}\n${nonce}\n${bodyHash}`;
  const signature = crypto.createHmac("sha256", secret).update(message).digest("hex");
  return {
    "Content-Type": "application/json",
    "X-Device-Id": deviceID,
    "X-Timestamp": timestamp,
    "X-Nonce": nonce,
    "X-Signature": signature,
  };
}

async function upload(deviceID, secret, smsBody) {
  const path = "/v1/device/messages";
  const body = JSON.stringify({
    provider: "bkash",
    sender_id: "bKash",
    body: smsBody,
    received_at: new Date().toISOString(),
  });
  const response = await fetch(base + path, {
    method: "POST",
    headers: signedHeaders(deviceID, secret, "POST", path, body),
    body,
  });
  const text = await response.text();
  assert.equal(response.status, 201, text);
  return JSON.parse(text);
}

const email = `e2e-${Date.now()}@example.test`;
const password = "paylix-e2e-password";
const registration = await call("/v1/auth/register", { method: "POST", body: { email, password } });
const csrf = registration.csrf_token;
console.log("register", registration.merchant.email);

await call("/v1/allowed-senders", { method: "POST", csrf, body: { provider: "bkash", sender_id: "bKash" } });
const duplicateSender = await fetch(base + "/v1/allowed-senders", {
  method: "POST",
  headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf, Cookie: cookies() },
  body: JSON.stringify({ provider: "bkash", sender_id: "BKASH" }),
});
assert.equal(duplicateSender.status, 409);
console.log("case-insensitive duplicate sender", duplicateSender.status);
const keyResult = await call("/v1/api-keys", { method: "POST", csrf, body: { name: "E2E store" } });
const apiKey = keyResult.key;
console.log("api key", apiKey.slice(0, 12) + "...");

const pairingResult = await call("/v1/devices/pairing", { method: "POST", csrf });
const pairing = pairingResult.pairing;
const paired = await call("/v1/pair", { method: "POST", body: { code: pairing.code, device_name: "E2E phone" } });
console.log("paired device", paired.device.id);
const reused = await fetch(base + "/v1/pair", {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ code: pairing.code, device_name: "Replay phone" }),
});
assert.equal(reused.status, 401);
console.log("pairing code reuse", reused.status);

const first = await upload(
  paired.device.id,
  paired.secret,
  "You have received Tk 1,250.00 from 01700000000. TrxID FAKE12345A. Reference: order-8.",
);
assert.equal(first.status, "parsed");
const verified = await call("/v1/verify", {
  method: "POST",
  bearer: apiKey,
  body: { provider: "bkash", trx_id: "FAKE12345A", amount: 125000, order_id: "order-8" },
});
assert.equal(verified.result, "verified");
const replay = await call("/v1/verify", {
  method: "POST",
  bearer: apiKey,
  body: { provider: "bkash", trx_id: "FAKE12345A", amount: 125000, order_id: "order-8" },
});
assert.equal(replay.result, "verified");
console.log("verify and repeat", verified.result, replay.result);

await upload(
  paired.device.id,
  paired.secret,
  "You have received Tk 900.00 from 01700000000. TrxID FAKE67890B. Reference: order-race.",
);
const claims = await Promise.all(
  ["order-race-a", "order-race-b"].map((order) =>
    call("/v1/verify", {
      method: "POST",
      bearer: apiKey,
      body: { provider: "bkash", trx_id: "FAKE67890B", amount: 90000, order_id: order },
    }),
  ),
);
const claimResults = claims.map((claim) => claim.result).sort();
assert.deepEqual(claimResults, ["already_used", "verified"]);
console.log("simultaneous claims", claimResults.join(", "));

const mismatch = await call("/v1/verify", {
  method: "POST",
  bearer: apiKey,
  body: { provider: "bkash", trx_id: "FAKE67890B", amount: 1, order_id: "order-wrong" },
});
assert.equal(mismatch.result, "amount_mismatch");
const missing = await call("/v1/verify", {
  method: "POST",
  bearer: apiKey,
  body: { provider: "bkash", trx_id: "FAKE00000X", amount: 100, order_id: "order-missing" },
});
assert.equal(missing.result, "not_found");
console.log("mismatch and not found", mismatch.result, missing.result);

const otpPath = "/v1/device/messages";
const otpBody = JSON.stringify({
  provider: "bkash",
  sender_id: "bKash",
  body: "Your bKash verification code is 123456. Do not share this OTP.",
  received_at: new Date().toISOString(),
});
const otpResponse = await fetch(base + otpPath, {
  method: "POST",
  headers: signedHeaders(paired.device.id, paired.secret, "POST", otpPath, otpBody),
  body: otpBody,
});
assert.equal(otpResponse.status, 422);
console.log("OTP upload rejected", otpResponse.status);

const heartbeatPath = "/v1/device/heartbeat";
const heartbeatBody = "{}";
const heartbeatHeaders = signedHeaders(paired.device.id, paired.secret, "POST", heartbeatPath, heartbeatBody);
const heartbeatOne = await fetch(base + heartbeatPath, { method: "POST", headers: heartbeatHeaders, body: heartbeatBody });
assert.equal(heartbeatOne.status, 200);
const heartbeatTwo = await fetch(base + heartbeatPath, { method: "POST", headers: heartbeatHeaders, body: heartbeatBody });
assert.equal(heartbeatTwo.status, 409);
console.log("nonce replay", heartbeatTwo.status);

const badDeviceHeaders = signedHeaders(paired.device.id, paired.secret, "POST", heartbeatPath, heartbeatBody);
badDeviceHeaders["X-Device-Id"] = "not-a-uuid";
const badDevice = await fetch(base + heartbeatPath, {
  method: "POST",
  headers: badDeviceHeaders,
  body: heartbeatBody,
});
assert.equal(badDevice.status, 401);
console.log("invalid device id", badDevice.status);

const badWebhook = await fetch(base + "/v1/webhook", {
  method: "PUT",
  headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf, Cookie: cookies() },
  body: JSON.stringify({ url: "https://127.0.0.1/hook", active: false }),
});
assert.equal(badWebhook.status, 400);
console.log("private webhook rejected", badWebhook.status);

const webhook = await call("/v1/webhook", {
  method: "PUT",
  csrf,
  body: { url: "https://example.com/paylix-e2e", active: false },
});
assert.ok(webhook.secret);
const rotated = await call("/v1/webhook/rotate", { method: "POST", csrf });
assert.ok(rotated.secret && rotated.secret !== webhook.secret);
console.log("webhook save and secret rotation", webhook.webhook.url);

console.log("Warnings: fake test messages only; no live bKash or Nagad sample was used.");
