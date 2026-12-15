import type { Metadata } from "next";
import { Footer } from "@/components/Footer";
import { SiteHeader } from "@/components/SiteHeader";

export const metadata: Metadata = { title: "Policy" };

const sections = [
  ["what-swippay-does", "What SwipPay does"],
  ["data-collected", "Data we collect"],
  ["data-not-collected", "Data we do not collect"],
  ["use", "How we use data"],
  ["storage", "Storage and deletion"],
  ["responsibilities", "Your responsibilities"],
  ["prohibited", "Prohibited use"],
  ["liability", "Liability"],
  ["fees", "Fees"],
  ["contact", "Contact"],
];

export default function PolicyPage() {
  return (
    <>
      <a className="skip-link" href="#main">
        Skip to content
      </a>
      <SiteHeader />
      <main className="policy-page" id="main">
        <div className="shell">
          <header className="policy-header">
            <h1>Policy</h1>
            <p>
              This policy explains what SwipPay does with payment messages and account data. It is
              written for sellers in Bangladesh.
            </p>
            <div className="draft-note" role="note">
              <strong>Draft for lawyer review.</strong> This is not final and is not legal advice.
              Do not rely on it as a complete legal policy. A qualified lawyer must review it before
              SwipPay accepts live customers.
            </div>
          </header>

          <div className="policy-layout">
            <nav className="policy-toc" aria-label="Policy sections">
              {sections.map(([id, label]) => (
                <a href={`#${id}`} key={id}>
                  {label}
                </a>
              ))}
            </nav>
            <article className="policy-content">
              <section id="what-swippay-does">
                <h2>What SwipPay does</h2>
                <p>
                  SwipPay is software for online sellers. A seller installs the SwipPay Android app on
                  a phone they control. With the seller&apos;s permission, the app reads payment SMS
                  from senders on the seller&apos;s allowlist and sends the message to the SwipPay
                  server. The server extracts the amount, TrxID, sender number, reference, and payment
                  time. The seller&apos;s store can call the SwipPay verify API before it fulfils an
                  order.
                </p>
                <p>
                  SwipPay never receives, holds, or transfers money. SwipPay is not a wallet, a payment
                  processor, an escrow service, or an agent of bKash or Nagad. SwipPay is not
                  affiliated with bKash or Nagad.
                </p>
              </section>

              <section id="data-collected">
                <h2>Data we collect</h2>
                <ul>
                  <li>Account email and a password hash. We never store the plain password.</li>
                  <li>Device name, pairing time, last seen time, and a revocable device secret.</li>
                  <li>Allowed provider and sender IDs that you add.</li>
                  <li>
                    Payment SMS content from allowed senders, encrypted at rest, plus received time
                    and the name of the device that sent it.
                  </li>
                  <li>
                    Parsed payment details: provider, TrxID, amount in paisa, sender number,
                    reference, payment time, and the order ID that claimed it.
                  </li>
                  <li>Verification requests: order ID, amount, TrxID, result, and time.</li>
                  <li>
                    API key names and prefixes, and a hash of each key. The full key is shown only
                    when it is created.
                  </li>
                  <li>
                    Webhook URL, encrypted signing secret, and delivery status. Request metadata such
                    as IP address is processed to operate and protect the service.
                  </li>
                </ul>
              </section>

              <section id="data-not-collected">
                <h2>Data we do not collect</h2>
                <ul>
                  <li>bKash or Nagad PINs, passwords, OTPs, or verification codes.</li>
                  <li>Your full SMS inbox, contacts, photos, location, or call history.</li>
                  <li>Card numbers, bank account numbers, or wallet balances.</li>
                  <li>Money. SwipPay is not a party to the payment between buyer and seller.</li>
                </ul>
                <p>
                  The Android app checks the sender before sending anything. Messages from senders
                  outside your allowlist stay on the phone. Messages that contain an OTP or PIN are
                  dropped on the phone.
                </p>
              </section>

              <section id="use">
                <h2>How we use data</h2>
                <p>
                  We use data to pair devices, verify payments, return results to your store, send
                  the webhooks you configure, protect accounts, find abuse, fix errors, and meet legal
                  obligations. We do not sell personal data. We do not use SMS content for advertising
                  or train external AI models on it. We do not share data with bKash or Nagad.
                </p>
                <p>
                  A processor or hosting provider may handle data only to run SwipPay, under
                  confidentiality and security duties. We will name material processors before launch.
                </p>
              </section>

              <section id="storage">
                <h2>Storage and deletion</h2>
                <p>
                  Raw SMS content is encrypted with AES-GCM and deleted after 30 days. Parsed payment
                  details and verification results are kept while your account is active, because
                  they are the record your store relies on. Expired sessions, pairing codes, and
                  replay nonces are deleted on a schedule.
                </p>
                <p>
                  You can revoke devices and API keys in the dashboard at any time. To close your
                  account and request deletion of account data, contact us. We may keep a limited
                  record where law requires it or to resolve a dispute. Backups may take a short
                  period to expire.
                </p>
              </section>

              <section id="responsibilities">
                <h2>Your responsibilities</h2>
                <ul>
                  <li>Use only phones and phone numbers you own or are authorized to use.</li>
                  <li>Tell anyone whose payment message passes through the phone, where required.</li>
                  <li>Keep your account password, API keys, device, and webhook secret secure.</li>
                  <li>Use a sender allowlist and do not send messages from other people to SwipPay.</li>
                  <li>Check that the result matches your business process. A verified result is not proof of delivery of goods.</li>
                  <li>Follow bKash, Nagad, and applicable Bangladesh law and provider terms.</li>
                  <li>Do not rely on SwipPay alone for live orders until you have tested it and accepted the launch risks.</li>
                </ul>
              </section>

              <section id="prohibited">
                <h2>Prohibited use</h2>
                <ul>
                  <li>Fraud, money laundering, terrorist financing, or any criminal purpose.</li>
                  <li>Verifying a payment that is not for your own genuine sale.</li>
                  <li>Reading or forwarding SMS from a phone without the owner&apos;s consent.</li>
                  <li>Using SwipPay to evade bKash, Nagad, or legal requirements.</li>
                  <li>Attacking, probing, overloading, or reverse-engineering the service without written permission.</li>
                  <li>Selling goods or services that are illegal in Bangladesh.</li>
                </ul>
                <p>We may suspend or close an account that puts the service, a provider, or a person at risk.</p>
              </section>

              <section id="liability">
                <h2>Liability</h2>
                <p>
                  SwipPay is provided as-is during early development. SMS delivery can be delayed,
                  filtered, or changed by a provider. A parser can miss or misread a message. The
                  service can be unavailable. SwipPay does not guarantee that any payment is genuine
                  or that an order is safe to fulfil.
                </p>
                <p>
                  To the extent the law allows, SwipPay is not liable for lost profit, lost orders,
                  chargebacks, fraud, or indirect losses. Where liability cannot be excluded, it is
                  limited to the amount you paid SwipPay in the three months before the claim. This
                  clause needs legal review.
                </p>
              </section>

              <section id="fees">
                <h2>Fees</h2>
                <p>
                  SwipPay is free during early development. We will show any future fee and ask for
                  agreement before charging it. SwipPay does not handle buyer payments and will not
                  deduct money from a bKash or Nagad payment.
                </p>
              </section>

              <section id="contact">
                <h2>Contact</h2>
                <p>
                  For privacy, deletion, or policy questions, contact the developer through{" "}
                  <a href="https://github.com/explorearafat" rel="noreferrer noopener" target="_blank">
                    github.com/explorearafat
                  </a>{" "}
                  or{" "}
                  <a href="https://facebook.com/exploreeyasin" rel="noreferrer noopener" target="_blank">
                    facebook.com/exploreeyasin
                  </a>
                  .{" "}Do not
                  send a PIN, OTP, password, or full API key in a message.
                </p>
                <p>Last updated: 9 December 2026. Draft, pending legal review.</p>
              </section>
            </article>
          </div>
        </div>
      </main>
      <Footer />
    </>
  );
}
