import type { Metadata } from "next";

import { CheckoutClient } from "@/components/checkout/CheckoutClient";

/** A payment link is private to the buyer who holds it, so it is never indexed. */
export const metadata: Metadata = {
  title: "Checkout",
  robots: { index: false, follow: false },
};

/**
 * The public checkout page. It is reachable without a session: the token in the
 * URL is the credential, and it stands for one order and one amount, both of
 * which the server decided.
 */
export default async function CheckoutPage({ params }: { params: Promise<{ token: string }> }) {
  const { token } = await params;
  return <CheckoutClient token={token} />;
}
