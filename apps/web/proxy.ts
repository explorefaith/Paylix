import { NextResponse, type NextRequest } from "next/server";

import { COUNTRY_COOKIE, LOCALE_MAX_AGE } from "@/lib/i18n/cookies";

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
