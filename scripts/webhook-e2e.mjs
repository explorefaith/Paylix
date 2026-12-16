import assert from "node:assert/strict";
import crypto from "node:crypto";

const base = process.env.swippay_API_URL ?? "http://127.0.0.1:8080";
const receiverBase = "https://webhook.site";
const keepReceiver = process.env.swippay_WEBHOOK_KEEP === "1";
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

async function receiver(path, { method = "GET", body } = {}, retries = 3) {
  const headers = { Accept: "application/json" };
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const response = await fetch(receiverBase + path, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
    cache: "no-store",
  });
  if (response.status === 429 && retries > 0) {
    const wait = Number(response.headers.get("retry-after")) || 30;
    console.log(`receiver rate limit; waiting ${wait}s`);
    await sleep(wait * 1000);
    return receiver(path, { method, body }, retries - 1);
  }
  const text = await response.text();
  if (!response.ok) {
    throw new Error(`receiver ${method} ${path}: ${response.status} ${text}`);
  }
  return text ? JSON.parse(text) : null;
}

function signedHeaders(deviceID, secret, body) {
  const path = "/v1/device/messages";
  const timestamp = Math.floor(Date.now() / 1000).toString();
  const nonce = crypto.randomBytes(24).toString("base64url");
  const bodyHash = crypto.createHash("sha256").update(body).digest("hex");
  const message = `POST\n${path}\n${timestamp}\n${nonce}\n${bodyHash}`;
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
    headers: signedHeaders(deviceID, secret, body),
    body,
  });
  const text = await response.text();
  assert.equal(response.status, 201, text);
  return JSON.parse(text);
}

function header(request, name) {
  const entry = Object.entries(request.headers ?? {}).find(([key]) => key.toLowerCase() === name);
  if (!entry) return "";
  return Array.isArray(entry[1]) ? entry[1][0] : entry[1];
}

function deliveryTime(request) {
  return Date.parse(`${request.created_at.replace(" ", "T")}Z`);
}

function verifyDelivery(request, secret, trxID, orderID) {
  const signatureHeader = header(request, "x-swippay-signature");
  const match = /^t=(\d+),v1=([0-9a-f]{64})$/.exec(signatureHeader);
  assert.ok(match, `bad signature header: ${signatureHeader}`);
  const [, timestamp, signature] = match;
  assert.equal(header(request, "x-swippay-timestamp"), timestamp);
  assert.equal(header(request, "content-type"), "application/json");
  assert.equal(header(request, "x-swippay-event"), "verification.verified");
  const deliveryID = header(request, "x-swippay-delivery");
  assert.match(deliveryID, /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/);
  const age = Math.abs(Date.now() / 1000 - Number(timestamp));
  assert.ok(age < 300, `signature timestamp is ${age}s from now`);
  const expected = crypto.createHmac("sha256", secret).update(`${timestamp}.${request.content}`).digest("hex");
  assert.ok(
    crypto.timingSafeEqual(Buffer.from(signature, "hex"), Buffer.from(expected, "hex")),
    "signature mismatch",
  );
  const payload = JSON.parse(request.content);
  assert.equal(payload.event, "verification.verified");
  assert.equal(payload.data.result, "verified");
  assert.equal(payload.data.provider, "bkash");
  assert.equal(payload.data.trx_id, trxID);
  assert.equal(payload.data.amount_paisa, 125000);
  assert.equal(payload.data.order_id, orderID);
  return { id: deliveryID, body: request.content, timestamp: Number(timestamp) };
}

function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

let token;
try {
  const newToken = await receiver("/token", {
    method: "POST",
    body: {
      default_status: 500,
      default_content: "retry",
      default_content_type: "text/plain",
      expiry: 3600,
    },
  });
  token = newToken.uuid;
  assert.equal(newToken.default_status, 500);
  const receiverURL = `${receiverBase}/${token}`;
  console.log("temporary public receiver created");

  const failedProbe = await fetch(receiverURL, {
    method: "POST",
    headers: { "Content-Type": "application/json", "X-SwipPay-Probe": "1" },
    body: "{}",
  });
  assert.equal(failedProbe.status, 500);
  console.log("receiver failure probe", failedProbe.status);

  const email = `webhook-e2e-${Date.now()}@example.test`;
  const password = "swippay-webhook-e2e-password";
  const registration = await call("/v1/auth/register", { method: "POST", body: { email, password } });
  const csrf = registration.csrf_token;
  await call("/v1/allowed-senders", { method: "POST", csrf, body: { provider: "bkash", sender_id: "bKash" } });
  const keyResult = await call("/v1/api-keys", { method: "POST", csrf, body: { name: "Webhook E2E store" } });
  const apiKey = keyResult.key;
  const pairing = await call("/v1/devices/pairing", { method: "POST", csrf });
  const paired = await call("/v1/pair", {
    method: "POST",
    body: { code: pairing.pairing.code, device_name: "Webhook E2E phone" },
  });
  const hook = await call("/v1/webhook", {
    method: "PUT",
    csrf,
    body: { url: receiverURL, active: true },
  });
  assert.ok(hook.secret, "webhook secret was not returned");
  const secret = hook.secret;

  const suffix = Date.now().toString(36).toUpperCase();
  const trxID = `WF${crypto.randomBytes(4).toString("hex").toUpperCase()}`;
  const orderID = `order-webhook-${suffix}`;
  assert.equal(trxID.length, 10);
  const uploaded = await upload(
    paired.device.id,
    paired.secret,
    `You have received Tk 1,250.00 from 01700000000. TrxID ${trxID}. Reference: ${orderID}.`,
  );
  assert.equal(uploaded.status, "parsed");
  const verified = await call("/v1/verify", {
    method: "POST",
    bearer: apiKey,
    body: { provider: "bkash", trx_id: trxID, amount: 125000, order_id: orderID },
  });
  assert.equal(verified.result, "verified");
  console.log("verified fake payment queued a webhook");

  async function attempts() {
    const result = await receiver(`/token/${token}/requests?sorting=oldest&per_page=100`);
    return result.data.filter((request) => header(request, "x-swippay-event") === "verification.verified");
  }

  async function waitForAttempts(count, timeoutMs) {
    const deadline = Date.now() + timeoutMs;
    let latest = [];
    while (Date.now() < deadline) {
      latest = await attempts();
      if (latest.length >= count) return latest;
      await sleep(10000);
    }
    throw new Error(`timed out with ${latest.length} of ${count} delivery attempts`);
  }

  const firstAttempts = await waitForAttempts(1, 60000);
  const first = firstAttempts[0];
  assert.ok(deliveryTime(first) > 0);
  console.log("first delivery captured", new Date(deliveryTime(first)).toISOString());

  await receiver(`/token/${token}`, { method: "PUT", body: { default_status: 200 } });
  const successProbe = await fetch(receiverURL, {
    method: "POST",
    headers: { "Content-Type": "application/json", "X-SwipPay-Probe": "2" },
    body: "{}",
  });
  assert.equal(successProbe.status, 200);
  console.log("receiver switched to success", successProbe.status);

  const bothAttempts = await waitForAttempts(2, 180000);
  const second = bothAttempts[1];
  const firstInfo = verifyDelivery(first, secret, trxID, orderID);
  const secondInfo = verifyDelivery(second, secret, trxID, orderID);
  const gap = deliveryTime(second) - deliveryTime(first);
  assert.ok(gap >= 55000, `retry gap ${gap}ms is shorter than the one-minute backoff`);
  assert.ok(gap < 180000, `retry gap ${gap}ms is longer than expected`);
  assert.equal(secondInfo.id, firstInfo.id);
  assert.equal(secondInfo.body, firstInfo.body);
  assert.notEqual(secondInfo.timestamp, firstInfo.timestamp);
  const uniqueIDs = new Set([firstInfo.id, secondInfo.id]);
  assert.equal(uniqueIDs.size, 1);
  console.log("signature verification 2/2 passed");
  console.log("retry after", (gap / 1000).toFixed(1) + "s");
  console.log("duplicate delivery ids 1/2 attempts");
  console.log("delivery id", firstInfo.id);
} finally {
  if (token && !keepReceiver) {
    try {
      await receiver(`/token/${token}`, { method: "DELETE" });
    } catch (error) {
      console.error("receiver cleanup failed:", error.message);
    }
  }
}
