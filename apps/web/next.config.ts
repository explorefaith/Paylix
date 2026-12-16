import type { NextConfig } from "next";

const secureSite = (process.env.NEXT_PUBLIC_SITE_URL ?? "").startsWith("https://");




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
        source: "/download/swippay.apk",
        destination: LATEST_APK_URL,
        permanent: false,
      },
    ];
  },
  async headers() {
    
    
    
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

    
    
    
    
    
    
    return [
      { source: "/(.*)", headers },
      {
        source: "/checkout/:path*",
        headers: [
          
          
          { key: "Cross-Origin-Opener-Policy", value: "unsafe-none" },
        ],
      },
    ];
  },
};

export default nextConfig;
