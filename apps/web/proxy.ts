import { NextResponse, type NextRequest } from "next/server";

import { COUNTRY_COOKIE, LOCALE_MAX_AGE } from "@/lib/i18n/cookies";

const isDev = process.env.NODE_ENV !== "production";


function contentSecurityPolicy(nonce: string, frameAncestors: string) {
  return [
    "default-src 'self'",
    `script-src 'self' 'nonce-${nonce}' 'strict-dynamic'${isDev ? " 'unsafe-eval'" : ""}`,
    
    
    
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


export function proxy(request: NextRequest) {
  const path = request.nextUrl.pathname;

  
  
  
  
  if (path.startsWith("/dashboard") && (!request.cookies.get("swippay_session") && !request.cookies.get("paylix_session"))) {
    const url = request.nextUrl.clone();
    url.pathname = "/login";
    url.search = "";
    return NextResponse.redirect(url);
  }

  const nonce = Buffer.from(crypto.randomUUID()).toString("base64");
  const isCheckout = path === "/checkout" || path.startsWith("/checkout/");
  const policy = contentSecurityPolicy(nonce, isCheckout ? "*" : "'none'");

  const requestHeaders = new Headers(request.headers);
  // Use a CSP-specific name: x-nonce belongs to the paired device signature
  // that /backend forwards, and overwriting it breaks every signed request.
  requestHeaders.set("x-csp-nonce", nonce);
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
