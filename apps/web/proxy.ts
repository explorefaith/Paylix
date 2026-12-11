import { NextResponse, type NextRequest } from "next/server";

import { COUNTRY_COOKIE, LOCALE_MAX_AGE } from "@/lib/i18n/cookies";

/** Vercel sets x-vercel-ip-country on every request. Store it once per visitor. */
export function proxy(request: NextRequest) {
  const response = NextResponse.next();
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
