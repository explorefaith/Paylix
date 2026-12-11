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
