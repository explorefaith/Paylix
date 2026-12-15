import type { NextRequest } from "next/server";

export const dynamic = "force-dynamic";
// The API runs on a free host that sleeps when idle. A cold start can take about
// a minute, so give the proxy the longest duration this plan allows.
export const maxDuration = 60;
export const runtime = "nodejs";

const requestHeaders = [
  "content-type",
  "authorization",
  "x-csrf-token",
  "x-device-id",
  "x-timestamp",
  "x-nonce",
  "x-signature",
  "cookie",
];

/** The visitor address as seen by this proxy, never the browser's own header. */
function visitorIP(request: NextRequest): string {
  const direct = request.headers.get("x-real-ip")?.trim();
  if (direct) return direct;
  const forwarded = request.headers.get("x-forwarded-for");
  if (forwarded) return forwarded.split(",")[0]?.trim() ?? "";
  return "";
}

/**
 * The only API call a shop's own page makes. The embed snippet runs on the
 * merchant's site, so this one path has to be readable from any origin. That is
 * safe because it is authenticated by a publishable key — which is public by
 * design and can do nothing but open a checkout — and because the answer carries
 * no cookie and no secret, only a checkout link. Everything else stays closed.
 *
 * The preflight is answered from the same helper as the POST, because the browser
 * will not send the POST at all until the OPTIONS request has been allowed.
 */
const OPEN_ORIGIN_PATH = "v1/checkout/sessions";

function openOriginCors(request: NextRequest, path: string[]) {
  if (request.method !== "POST" && request.method !== "OPTIONS") return null;
  if (path.join("/") !== OPEN_ORIGIN_PATH) return null;
  const origin = request.headers.get("origin");
  if (!origin) return null;
  return {
    "Access-Control-Allow-Origin": origin,
    "Access-Control-Allow-Methods": "POST, OPTIONS",
    "Access-Control-Allow-Headers": "Authorization, Content-Type",
    "Access-Control-Max-Age": "600",
    Vary: "Origin",
  };
}

/** The preflight for that one call. Nothing else answers an OPTIONS request. */
export async function OPTIONS(request: NextRequest, context: { params: Promise<{ path: string[] }> }) {
  const { path } = await context.params;
  const cors = openOriginCors(request, path);
  if (!cors) return new Response(null, { status: 405 });
  return new Response(null, { status: 204, headers: cors });
}

async function proxy(request: NextRequest, context: { params: Promise<{ path: string[] }> }) {
  const { path } = await context.params;
  const base = (process.env.INTERNAL_API_URL ?? "http://localhost:8080").replace(/\/$/, "");
  const target = new URL(base + "/" + path.map(encodeURIComponent).join("/"));
  target.search = request.nextUrl.search;
  const headers = new Headers();
  for (const name of requestHeaders) {
    const value = request.headers.get(name);
    if (value) headers.set(name, value);
  }
  // Forward the visitor IP only together with the shared proxy secret. The API
  // ignores both headers unless that secret matches, so a direct caller cannot
  // spoof its own rate-limit bucket.
  const proxySecret = process.env.PAYLIX_PROXY_SECRET;
  const clientIP = visitorIP(request);
  if (proxySecret && clientIP) {
    headers.set("x-swippay-proxy-secret", proxySecret);
    headers.set("x-swippay-client-ip", clientIP);
  }
  const hasBody = request.method !== "GET" && request.method !== "HEAD";
  const response = await fetch(target, {
    method: request.method,
    headers,
    body: hasBody ? await request.arrayBuffer() : undefined,
    redirect: "manual",
    cache: "no-store",
  });
  const responseHeaders = new Headers();
  for (const name of ["content-type", "retry-after"]) {
    const value = response.headers.get(name);
    if (value) responseHeaders.set(name, value);
  }
  for (const [name, value] of Object.entries(openOriginCors(request, path) ?? {})) {
    responseHeaders.set(name, value);
  }
  const setCookies = (response.headers as Headers & { getSetCookie(): string[] }).getSetCookie();
  for (const cookie of setCookies ?? []) {
    responseHeaders.append("set-cookie", cookie);
  }
  return new Response(response.body, {
    status: response.status,
    headers: responseHeaders,
  });
}

export const GET = proxy;
export const POST = proxy;
export const PUT = proxy;
export const DELETE = proxy;
