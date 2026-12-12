import type { NextConfig } from "next";

const secureSite = (process.env.NEXT_PUBLIC_SITE_URL ?? "").startsWith("https://");
const isDev = process.env.NODE_ENV !== "production";

// The APK is about 24 MB, larger than the per-file limit of the worker host, so
// the download button redirects to the latest GitHub release asset. This lives in
// the Next config (not only vercel.json) so it also applies on Cloudflare Workers.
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
    const headers = [
      { key: "X-Content-Type-Options", value: "nosniff" },
      { key: "X-Frame-Options", value: "DENY" },
      { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
      { key: "X-DNS-Prefetch-Control", value: "off" },
      { key: "Cross-Origin-Opener-Policy", value: "same-origin" },
      { key: "Permissions-Policy", value: "camera=(), microphone=(), geolocation=()" },
      {
        key: "Content-Security-Policy",
        value:
          `default-src 'self'; script-src 'self' 'unsafe-inline'${isDev ? " 'unsafe-eval'" : ""}; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none';`,
      },
    ];
    if (secureSite) {
      headers.push({ key: "Strict-Transport-Security", value: "max-age=31536000; includeSubDomains" });
    }
    return [{ source: "/(.*)", headers }];
  },
};

export default nextConfig;
