import { NextResponse, type NextRequest } from "next/server";

import { COUNTRY_COOKIE, LOCALE_MAX_AGE } from "@/lib/i18n/cookies";

const isDev = process.env.NODE_ENV !== "production";

/**
 * One Content-Security-Policy per request with a fresh script nonce.
 *
 * The nonce is what lets the page keep `script-src` free of `unsafe-inline`:
 * Next.js reads the policy from the request header it is given here and stamps
 * the nonce on the scripts it renders, and `strict-dynamic` lets those trusted
 * scripts load their own chunks. The checkout page is the one page built to run
 * inside a merchant's shop, so it is the one page whose `frame-ancestors` is
 * open; everything else refuses framing.
 */
function contentSecurityPolicy(nonce: string, frameAncestors: string) {
  return [
    "default-src 'self'",
    `script-src 'self' 'nonce-${nonce}' 'strict-dynamic'${isDev ? " 'unsafe-eval'" : ""}`,
    // Tailwind and Next emit style attributes; styles cannot run script, and a
    // nonce cannot cover a style attribute, so this stays for as long as the UI
    // uses inline style props.
    "style-src 'self' 'unsafe-inline'",
    "img-src 'self' data:",
    "font-src 'self'",
    "connect-src 'self'",
    "object-src 'none'",
    "base-uri 'self'",
    "form-action 'self'",
    `frame-ancestors ${frameAncestors}`,
  ].join("; ");
}

/** Vercel sets x-vercel-ip-country on every request. Store it once per visitor. */
export function proxy(request: NextRequest) {
  const path = request.nextUrl.pathname;

  // Dashboard pages are for signed-in visitors. The API refuses them too, but a
  // redirect here means a signed-out visitor never sees a shell that would only
  // flash an error. The session cookie is HttpOnly, which middleware can still
  // read because it runs on the server.
  if (path.startsWith("/dashboard") && !request.cookies.get("paylix_session")) {
    const url = request.nextUrl.clone();
    url.pathname = "/login";
    url.search = "";
    return NextResponse.redirect(url);
  }

  const nonce = Buffer.from(crypto.randomUUID()).toString("base64");
  const isCheckout = path === "/checkout" || path.startsWith("/checkout/");
  const policy = contentSecurityPolicy(nonce, isCheckout ? "*" : "'none'");

  const requestHeaders = new Headers(request.headers);
  requestHeaders.set("x-nonce", nonce);
  requestHeaders.set("Content-Security-Policy", policy);

  const response = NextResponse.next({ request: { headers: requestHeaders } });
  response.headers.set("Content-Security-Policy", policy);

  const country = request.headers.get("x-vercel-ip-country");

  if (country && !request.cookies.get(COUNTRY_COOKIE)) {
    response.cookies.set(COUNTRY_COOKIE, country.toUpperCase(), {
      path: "/",
      maxAge: LOCALE_MAX_AGE,
      sameSite: "lax",
    });
  }

  return response;
}

export const config = {
  matcher: ["/((?!_next/static|_next/image|favicon.svg|favicon.ico).*)"],
};
