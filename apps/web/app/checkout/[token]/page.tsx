import type { Metadata } from "next";

import { CheckoutClient } from "@/components/checkout/CheckoutClient";


export const metadata: Metadata = {
  title: "Checkout",
  robots: { index: false, follow: false },
};


export default async function CheckoutPage({ params }: { params: Promise<{ token: string }> }) {
  const { token } = await params;
  return <CheckoutClient token={token} />;
}
