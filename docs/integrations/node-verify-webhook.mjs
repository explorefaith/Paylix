// Verify a SwipPay webhook delivery in Node.js (18+). No dependencies.
//
// Usage with Express (keep the raw body for the signature check):
//
//   import express from "express";
//   import { verifySwipPaySignature } from "./node-verify-webhook.mjs";
//
//   const app = express();
//   app.post("/webhooks/swippay", express.raw({ type: "application/json" }), (req, res) => {
//     const rawBody = req.body; // Buffer
//     const result = verifySwipPaySignature({
//       rawBody,
//       signatureHeader: req.get("X-SwipPay-Signature"),
//       secret: process.env.PAYLIX_WEBHOOK_SECRET,
//     });
//     if (!result.valid) return res.status(400).json({ error: result.reason });
//     const seen = new Set(); // replace with a table in production
//     const deliveryId = req.get("X-SwipPay-Delivery");
//     if (deliveryId && seen.has(deliveryId)) return res.status(200).json({ ok: true });
//     if (deliveryId) seen.add(deliveryId);
//     const event = JSON.parse(rawBody.toString("utf8"));
//     if (event.event === "verification.verified") {
//       // mark the order paid using event.data.order_id / trx_id / amount_paisa
//     }
//     res.status(200).json({ ok: true });
//   });

import { createHmac, timingSafeEqual } from "node:crypto";

/**
 * Check a SwipPay webhook signature header.
 *
 * Header form: t=<unix seconds>,v1=<hex hmac>
 * Signed text: timestamp + "." + raw request body
 * HMAC: SHA-256 with the endpoint's signing secret.
 *
 * @param {object} input
 * @param {string|Buffer} input.rawBody the exact bytes SwipPay sent
 * @param {string} input.signatureHeader the X-SwipPay-Signature header
 * @param {string} input.secret the endpoint signing secret (whsec_...)
 * @param {number} [input.toleranceSeconds] reject older timestamps, default 300
 * @param {number} [input.now] current unix seconds, for tests
 * @returns {{ valid: boolean, reason?: string, timestamp?: number }}
 */
export function verifySwipPaySignature({
  rawBody,
  signatureHeader,
  secret,
  toleranceSeconds = 300,
  now = Math.floor(Date.now() / 1000),
}) {
  if (!secret) return { valid: false, reason: "signing secret is missing" };
  if (!signatureHeader) return { valid: false, reason: "signature header is missing" };
  const parts = new Map();
  for (const piece of String(signatureHeader).split(",")) {
    const index = piece.indexOf("=");
    if (index > 0) parts.set(piece.slice(0, index).trim(), piece.slice(index + 1).trim());
  }
  const timestamp = Number(parts.get("t"));
  const signature = parts.get("v1");
  if (!Number.isInteger(timestamp) || !signature) {
    return { valid: false, reason: "signature header is malformed" };
  }
  if (Math.abs(now - timestamp) > toleranceSeconds) {
    return { valid: false, reason: "signature timestamp is too old", timestamp };
  }
  const body = Buffer.isBuffer(rawBody) ? rawBody : Buffer.from(String(rawBody ?? ""), "utf8");
  const expected = createHmac("sha256", secret)
    .update(`${timestamp}.`)
    .update(body)
    .digest("hex");
  const given = Buffer.from(signature, "hex");
  const wanted = Buffer.from(expected, "hex");
  if (given.length !== wanted.length || !timingSafeEqual(given, wanted)) {
    return { valid: false, reason: "signature does not match", timestamp };
  }
  return { valid: true, timestamp };
}
