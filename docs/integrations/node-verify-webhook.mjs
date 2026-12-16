


























import { createHmac, timingSafeEqual } from "node:crypto";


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
