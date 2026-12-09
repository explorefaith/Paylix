import Link from "next/link";
import { ExampleMessage } from "@/components/ExampleMessage";
import { Footer } from "@/components/Footer";
import { NotebookStory } from "@/components/NotebookStory";
import { SiteHeader } from "@/components/SiteHeader";
import "./landing.css";

function Plus() {
  return (
    <svg className="faq-plus" viewBox="0 0 16 16" aria-hidden="true" focusable="false">
      <path d="M8 2v12M2 8h12" fill="none" stroke="currentColor" strokeWidth="1.3" strokeLinecap="round" />
    </svg>
  );
}

export default function Home() {
  return (
    <>
      <a className="skip-link" href="#main">
        Skip to content
      </a>
      <SiteHeader />
      <main className="landing-main" id="main">
        <section className="hero">
          <div className="shell hero-grid">
            <div>
              <h1>Know the payment is real.</h1>
              <p className="hero-lede">
                Paylix reads payment SMS on the seller&apos;s own phone and answers one question for
                your store: did this payment arrive, for this amount, under this TrxID?
              </p>
              <div className="hero-actions">
                <Link className="button" href="/register">
                  Create an account
                </Link>
                <a className="hero-link" href="#how-it-works">
                  See how it works
                </a>
              </div>
              <p className="hero-note">
                Independent software for online sellers in Bangladesh. Paylix never holds or moves
                money. In early development, bKash first and Nagad in progress.
              </p>
            </div>
            <ExampleMessage />
          </div>
        </section>

        <section className="notebook-section" id="how-it-works">
          <div className="shell">
            <div className="section-intro">
              <h2>How it works</h2>
              <p>
                Five small steps, written by hand. A one-time pairing, a strict sender list, and a
                quiet check between the message on your phone and the order in your store.
              </p>
            </div>
            <NotebookStory />
          </div>
        </section>

        <section className="trust" id="trust">
          <div className="shell trust-grid">
            <div>
              <h2>Payment truth, without guesswork.</h2>
              <p className="trust-lede">
                A screenshot can be edited. A forwarded message can be invented. Paylix works from
                the payment SMS on a paired phone, with limits you set.
              </p>
              <div className="trust-rows">
                <div className="trust-row">
                  <div>
                    <h3>Read only what you allow.</h3>
                  </div>
                  <p>
                    The phone checks the sender before it sends anything. OTP and PIN messages are
                    dropped on the device and never reach Paylix.
                  </p>
                </div>
                <div className="trust-row">
                  <div>
                    <h3>Match the money, not the story.</h3>
                  </div>
                  <p>
                    The amount and the TrxID both have to match. One valid TrxID can be claimed by one
                    order, even when two requests arrive at the same moment.
                  </p>
                </div>
                <div className="trust-row">
                  <div>
                    <h3>Keep the window small.</h3>
                  </div>
                  <p>
                    Raw SMS is encrypted with AES-GCM and deleted after 30 days. API keys are stored as
                    hashes, shown once, and can be revoked at any time.
                  </p>
                </div>
                <div className="trust-row">
                  <div>
                    <h3>Move nothing.</h3>
                  </div>
                  <p>
                    Paylix is not a wallet, a payment processor, or a bKash or Nagad service. It has
                    no balance and no payout button.
                  </p>
                </div>
              </div>
            </div>
            <aside className="margin-note">
              <h3>An independent tool, early in its life.</h3>
              <p>
                Paylix is built for Bangladeshi sellers who take bKash or Nagad payments and ship
                after the money arrives.
              </p>
              <p>
                It is not affiliated with bKash or Nagad. It is in early development, with no
                production track record to dress up as one.
              </p>
              <p className="note-small">
                The parser is unconfirmed until real, anonymized payment messages replace the fake
                samples used in development.
              </p>
            </aside>
          </div>
        </section>

        <section className="faq" id="questions">
          <div className="shell faq-grid">
            <div className="faq-intro">
              <h2>Questions sellers ask.</h2>
              <p>Short answers, including the ones that keep this product honest.</p>
            </div>
            <div className="faq-list">
              <details>
                <summary>
                  Does Paylix hold my money?
                  <Plus />
                </summary>
                <p className="faq-answer">
                  No. Paylix never receives, holds, or transfers money. The buyer pays you through
                  bKash or Nagad. Paylix only checks the payment message on your phone.
                </p>
              </details>
              <details>
                <summary>
                  Are you part of bKash or Nagad?
                  <Plus />
                </summary>
                <p className="faq-answer">
                  No. Paylix is independent and not affiliated with either provider. Provider names
                  are used only to describe which messages the software can read.
                </p>
              </details>
              <details>
                <summary>
                  Does the app read all my SMS?
                  <Plus />
                </summary>
                <p className="faq-answer">
                  No. The Android app checks the sender against your allowlist first. Messages from
                  other senders stay on the phone. OTP and PIN messages are dropped on the phone. Raw
                  payment messages are encrypted on the server and deleted after 30 days.
                </p>
              </details>
              <details>
                <summary>
                  What happens if my phone is offline?
                  <Plus />
                </summary>
                <p className="faq-answer">
                  The app keeps allowed payment messages in an encrypted local queue and retries with
                  backoff. The store can still call the verify API; a payment shows as not found
                  until the message arrives.
                </p>
              </details>
              <details>
                <summary>
                  Which payment providers work today?
                  <Plus />
                </summary>
                <p className="faq-answer">
                  bKash is the first target. Nagad support is in development. Because no real
                  payment samples are available yet, the parser is marked unconfirmed and should not
                  decide live orders at launch.
                </p>
              </details>
              <details>
                <summary>
                  Can my store use it?
                  <Plus />
                </summary>
                <p className="faq-answer">
                  Yes. Create an API key in the dashboard and send the provider, TrxID, amount in
                  paisa, and your order ID to the verify endpoint. The API returns verified,
                  not_found, amount_mismatch, or already_used.
                </p>
              </details>
              <details>
                <summary>
                  Is Paylix available for live orders?
                  <Plus />
                </summary>
                <p className="faq-answer">
                  Not yet. Paylix is in early development. This site and the API are a working
                  preview. Do not use it as the only check before shipping until the security audit,
                  policy review, and real-message testing are complete.
                </p>
              </details>
            </div>
          </div>
        </section>

        <section className="closing">
          <div className="shell closing-inner">
            <p>Start with the phone already in your pocket.</p>
            <Link className="button button-secondary" href="/register">
              Create an account
            </Link>
          </div>
        </section>
      </main>
      <Footer />
    </>
  );
}
