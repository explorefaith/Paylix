import type { Metadata } from "next";
import { Caveat, EB_Garamond } from "next/font/google";
import "./globals.css";

const garamond = EB_Garamond({
  subsets: ["latin"],
  display: "swap",
  variable: "--font-garamond",
  weight: ["400", "500", "600"],
  style: ["normal", "italic"],
});

const caveat = Caveat({
  subsets: ["latin"],
  display: "swap",
  variable: "--font-caveat",
  weight: ["400", "500", "600"],
});

export const metadata: Metadata = {
  title: {
    default: "Paylix — Know the payment is real.",
    template: "%s — Paylix",
  },
  description:
    "Paylix verifies bKash and Nagad payment SMS for online sellers in Bangladesh. Independent, early, and built to forget raw messages.",
  metadataBase: new URL(process.env.NEXT_PUBLIC_SITE_URL ?? "http://localhost:3000"),
  icons: { icon: "/favicon.svg" },
};

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="en" className={`${garamond.variable} ${caveat.variable}`}>
      <body>{children}</body>
    </html>
  );
}
