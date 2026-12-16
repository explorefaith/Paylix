import type { Metadata } from "next";
import {
  Caveat,
  DM_Sans,
  Inter,
  JetBrains_Mono,
  Noto_Naskh_Arabic,
  Noto_Sans_Bengali,
  Noto_Sans_Devanagari,
  Poppins,
} from "next/font/google";
import "./globals.css";

import { ApiWarmup } from "@/components/ApiWarmup";
import { LanguageProvider } from "@/components/LanguageProvider";
import { isRtl } from "@/lib/i18n/core";
import { getServerLocale } from "@/lib/i18n/server";

const dmSans = DM_Sans({
  subsets: ["latin"],
  display: "swap",
  variable: "--font-sans",
  weight: ["400", "500", "600", "700"],
});

const inter = Inter({
  subsets: ["latin"],
  display: "swap",
  variable: "--font-inter",
  weight: ["400", "500", "600", "700"],
});

const jetbrainsMono = JetBrains_Mono({
  subsets: ["latin"],
  display: "swap",
  variable: "--font-mono",
  weight: ["400", "500", "600"],
});

const caveat = Caveat({
  subsets: ["latin"],
  display: "swap",
  variable: "--font-hand",
  weight: ["500", "600", "700"],
});

const bengali = Noto_Sans_Bengali({
  subsets: ["bengali"],
  display: "swap",
  variable: "--font-bn",
  weight: ["400", "500", "600"],
});

const devanagari = Noto_Sans_Devanagari({
  subsets: ["devanagari"],
  display: "swap",
  variable: "--font-hi",
  weight: ["400", "500", "600"],
});

const arabic = Noto_Naskh_Arabic({
  subsets: ["arabic"],
  display: "swap",
  variable: "--font-ur",
  weight: ["400", "500", "600"],
});

const poppins = Poppins({
  subsets: ["latin"],
  display: "swap",
  variable: "--font-poppins",
  weight: ["400", "500", "600", "700"],
});

export const metadata: Metadata = {
  title: {
    default: "SwipPay — Know the payment is real.",
    template: "%s — SwipPay",
  },
  description:
    "SwipPay verifies bKash and Nagad payment SMS for online sellers in Bangladesh. Independent, early, and built to forget raw messages.",
  metadataBase: new URL(process.env.NEXT_PUBLIC_SITE_URL ?? "http://localhost:3000"),
  icons: { icon: "/favicon.svg" },
};

export default async function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  const locale = await getServerLocale();
  const fonts = `${dmSans.variable} ${inter.variable} ${jetbrainsMono.variable} ${caveat.variable} ${bengali.variable} ${devanagari.variable} ${arabic.variable} ${poppins.variable}`;

  return (
    <html lang={locale} dir={isRtl(locale) ? "rtl" : "ltr"} className={fonts}>
      <body>
        <LanguageProvider locale={locale}>
          <ApiWarmup />
          {children}
        </LanguageProvider>
      </body>
    </html>
  );
}
