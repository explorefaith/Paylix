import type { NextConfig } from "next";

const secureSite = (process.env.NEXT_PUBLIC_SITE_URL ?? "").startsWith("https://");

// The APK is about 46 MB, so the download button redirects to the latest GitHub
// release asset instead of bundling it with the site. This lives in the Next
// config as well as vercel.json, so the redirect applies on any host.
const LATEST_APK_URL =
  "https://github.com/explorefaith/SwipPay/releases/latest/download/swippay.apk";

const nextConfig: NextConfig = {
  output: "standalone",
  poweredByHeader: false,
  async redirects() {
    return [
      {
        source: "/download/swippay.apk",
        destination: LATEST_APK_URL,
        permanent: false,
      },
      {
        source: "/download/paylix.apk",
        destination: LATEST_APK_URL,
        permanent: false,
      },
    ];
  },
  async headers() {
    // The Content-Security-Policy itself is emitted per request by proxy.ts, so
    // every response gets a fresh script nonce. It is not set here: a static
    // header would replace the per-request one.
    const headers = [
      { key: "X-Content-Type-Options", value: "nosniff" },
      { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
      { key: "X-DNS-Prefetch-Control", value: "off" },
      { key: "Cross-Origin-Opener-Policy", value: "same-origin" },
      { key: "Permissions-Policy", value: "camera=(), microphone=(), geolocation=()" },
    ];
    if (secureSite) {
      headers.push({ key: "Strict-Transport-Security", value: "max-age=31536000; includeSubDomains" });
    }

    // The checkout page is the one page built to run inside a merchant's shop, so
    // it is the one page whose opener is kept. Its `frame-ancestors *` is set by
    // proxy.ts on the same per-request policy as the nonce. Note that
    // `X-Frame-Options` is absent from the list above: it cannot be replaced per
    // route, and CSP's `frame-ancestors` supersedes it in every browser SwipPay
    // supports.
    return [
      { source: "/(.*)", headers },
      {
        source: "/checkout/:path*",
        headers: [
          // A popup has to keep talking to the shop that opened it, so the opener
          // relationship survives on this route only.
          { key: "Cross-Origin-Opener-Policy", value: "unsafe-none" },
        ],
      },
    ];
  },
};

export default nextConfig;
