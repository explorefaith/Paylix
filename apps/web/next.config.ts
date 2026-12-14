import type { NextConfig } from "next";

const secureSite = (process.env.NEXT_PUBLIC_SITE_URL ?? "").startsWith("https://");
const isDev = process.env.NODE_ENV !== "production";

// The APK is about 46 MB, so the download button redirects to the latest GitHub
// release asset instead of bundling it with the site. This lives in the Next
// config as well as vercel.json, so the redirect applies on any host.
const LATEST_APK_URL =
  "https://github.com/explorefaith/Paylix/releases/latest/download/paylix.apk";

const nextConfig: NextConfig = {
  output: "standalone",
  poweredByHeader: false,
  async redirects() {
    return [
      {
        source: "/download/paylix.apk",
        destination: LATEST_APK_URL,
        permanent: false,
      },
    ];
  },
  async headers() {
    const csp =
      `default-src 'self'; script-src 'self' 'unsafe-inline'${isDev ? " 'unsafe-eval'" : ""}; ` +
      `style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; ` +
      `object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none';`;

    const headers = [
      { key: "X-Content-Type-Options", value: "nosniff" },
      { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
      { key: "X-DNS-Prefetch-Control", value: "off" },
      { key: "Cross-Origin-Opener-Policy", value: "same-origin" },
      { key: "Permissions-Policy", value: "camera=(), microphone=(), geolocation=()" },
      { key: "Content-Security-Policy", value: csp },
    ];
    if (secureSite) {
      headers.push({ key: "Strict-Transport-Security", value: "max-age=31536000; includeSubDomains" });
    }

    // The checkout page is the one page built to run inside a merchant's shop, so
    // it is the one page that may be framed and the one page whose opener is kept.
    // Everything else stays unframable. These rules are listed after the site-wide
    // ones on purpose: a later rule for the same header key replaces the earlier
    // value, so this is an override rather than a second, intersecting CSP.
    //
    // Note that `X-Frame-Options` is absent from the list above. It cannot be
    // replaced per route — a browser that honours it would refuse the frame no
    // matter what the CSP says — and CSP's `frame-ancestors` supersedes it in
    // every browser Paylix supports. `frame-ancestors 'none'` above is the
    // site-wide clickjacking defence.
    const checkoutCsp =
      `default-src 'self'; script-src 'self' 'unsafe-inline'${isDev ? " 'unsafe-eval'" : ""}; ` +
      `style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; ` +
      `object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors *;`;

    return [
      { source: "/(.*)", headers },
      {
        source: "/checkout/:path*",
        headers: [
          { key: "Content-Security-Policy", value: checkoutCsp },
          // A popup has to keep talking to the shop that opened it, so the opener
          // relationship survives on this route only.
          { key: "Cross-Origin-Opener-Policy", value: "unsafe-none" },
        ],
      },
    ];
  },
};

export default nextConfig;
