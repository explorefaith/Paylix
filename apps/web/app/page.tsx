import Link from "next/link";
import { Footer } from "@/components/Footer";
import { SiteHeader } from "@/components/SiteHeader";
import "./landing.css";

function Plus() {
  return (
    <svg className="faq-plus" viewBox="0 0 16 16" aria-hidden="true" focusable="false">
      <path d="M8 2v12M2 8h12" fill="none" stroke="currentColor" strokeWidth="1.4" strokeLinecap="round" />
    </svg>
  );
}

function Check() {
  return (
    <svg viewBox="0 0 20 20" aria-hidden="true" focusable="false">
      <circle cx="10" cy="10" r="9" fill="none" stroke="currentColor" strokeWidth="1.3" opacity="0.35" />
      <path d="M6 10.4l2.7 2.7L14.2 7" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

function Mark() {
  return (
    <svg viewBox="0 0 48 48" aria-hidden="true" focusable="false">
      <path d="M11 41V7h13.5c8 0 12.5 4.2 12.5 11.2 0 7.3-5.1 11.6-12.9 11.6H11" fill="none" stroke="currentColor" strokeWidth="2.6" strokeLinecap="round" strokeLinejoin="round" />
      <path d="M25.5 30.5l6.7 7.5L45 22" fill="none" stroke="currentColor" strokeWidth="2.6" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

function ShieldIcon() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true" focusable="false">
      <path d="M12 3l7 3v5.5c0 4.6-3 7.9-7 9.5-4-1.6-7-4.9-7-9.5V6l7-3z" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinejoin="round" />
      <path d="M8.8 12l2.2 2.2 4.2-4.4" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

function BoltIcon() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true" focusable="false">
      <path d="M13.5 3L5 14h5.5L10 21l8.5-11H13z" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinejoin="round" />
    </svg>
  );
}

function PhoneIcon() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true" focusable="false">
      <rect x="6.5" y="2.8" width="11" height="18.4" rx="2.6" fill="none" stroke="currentColor" strokeWidth="1.5" />
      <path d="M10.5 18.6h3" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" />
    </svg>
  );
}

function CodeIcon() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true" focusable="false">
      <path d="M8.5 7.5L4 12l4.5 4.5M15.5 7.5L20 12l-4.5 4.5M13.5 5l-3 14" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

function HeadsetIcon() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true" focusable="false">
      <path d="M4.5 13v-1a7.5 7.5 0 0115 0v1" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" />
      <rect x="3" y="12.5" width="4" height="6" rx="2" fill="none" stroke="currentColor" strokeWidth="1.5" />
      <rect x="17" y="12.5" width="4" height="6" rx="2" fill="none" stroke="currentColor" strokeWidth="1.5" />
      <path d="M19 18.5v.5a2.5 2.5 0 01-2.5 2.5H13" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" />
    </svg>
  );
}

function HeroPhone() {
  return (
    <div className="phone-wrap">
      <div className="phone">
        <div className="phone-screen">
          <div className="app-top">
            <span className="app-brand">
              <Mark />
              Paylix
            </span>
            <span className="app-avatar" aria-hidden="true">PL</span>
          </div>
          <p className="app-greet">Good evening</p>
          <div className="app-total">
            <span>Verified today · example</span>
            <strong>৳1,250.00</strong>
            <em>Not a real payment</em>
          </div>
          <div className="verify-card">
            <span className="verify-check">
              <svg viewBox="0 0 20 20" aria-hidden="true" focusable="false">
                <path d="M4.5 10.4l3.4 3.4L15.6 6" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round" />
              </svg>
            </span>
            <b>Payment verified</b>
            <strong>৳1,250.00</strong>
            <small>TrxID FAKE12345A · bKash</small>
          </div>
          <div className="app-list-head">
            <strong>Recent</strong>
            <span>Example data</span>
          </div>
          <div className="app-row">
            <span className="app-dot bkash" aria-hidden="true">bK</span>
            <div>
              <strong>bKash · ৳1,250</strong>
              <span>TrxID FAKE12345A</span>
            </div>
            <em>Verified</em>
          </div>
          <div className="app-row">
            <span className="app-dot nagad" aria-hidden="true">Na</span>
            <div>
              <strong>Nagad · ৳500</strong>
              <span>Waiting for sender</span>
            </div>
            <em>Waiting</em>
          </div>
          <div className="app-tabs" aria-hidden="true">
            <span><i /> Home</span>
            <span><i /> Messages</span>
            <span><i /> Settings</span>
            <span><i /> More</span>
          </div>
        </div>
      </div>
    </div>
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
              <span className="eyebrow">Payment verification for sellers</span>
              <h1>Know the payment is real, before you ship.</h1>
              <p className="hero-lede">
                Paylix reads payment SMS on the seller&apos;s own phone and answers one question for
                your store: did this payment arrive, for this amount, under this TrxID?
              </p>
              <div className="hero-actions">
                <Link className="button" href="/register">
                  Create an account
                </Link>
                <a className="button button-secondary" href="#how-it-works">
                  See how it works
                </a>
              </div>
              <p className="hero-proof">
                <span><Check /> No money passes through Paylix</span>
                <span><Check /> OTP and PIN messages stay on the phone</span>
              </p>
            </div>
            <div className="hero-visual">
              <span className="hero-glow" aria-hidden="true" />
              <span className="chip chip--bkash"><i aria-hidden="true">bK</i> bKash</span>
              <HeroPhone />
              <span className="chip chip--nagad"><i aria-hidden="true">Na</i> Nagad</span>
              <p className="phone-caption">App preview · example data</p>
            </div>
          </div>
        </section>

        <section className="features" id="features">
          <div className="shell">
            <div className="section-head">
              <span className="eyebrow">Built for one job</span>
              <h2>Everything you need. Nothing you do not.</h2>
              <p>
                A small set of tools for sellers who ship after the money arrives. No wallet, no
                balance, no payout button.
              </p>
            </div>
            <div className="feature-grid">
              <article className="feature-card">
                <span className="feature-icon"><ShieldIcon /></span>
                <h3>Private by default</h3>
                <p>
                  The phone checks the sender against your allowlist. Messages from other senders
                  never leave the device.
                </p>
              </article>
              <article className="feature-card">
                <span className="feature-icon"><BoltIcon /></span>
                <h3>Instant checks</h3>
                <p>
                  The amount and the TrxID are read the moment the payment message arrives, without
                  a screenshot.
                </p>
              </article>
              <article className="feature-card">
                <span className="feature-icon"><PhoneIcon /></span>
                <h3>One clear answer</h3>
                <p>
                  Verified, not found, amount mismatch, or already used. Your store gets a short
                  answer it can act on.
                </p>
              </article>
              <article className="feature-card">
                <span className="feature-icon"><CodeIcon /></span>
                <h3>Developer ready</h3>
                <p>
                  A small REST API with hashed keys, one-time pairing, and a strict CORS allowlist.
                </p>
              </article>
            </div>
          </div>
        </section>

        <section className="showcase" id="app">
          <div className="shell showcase-grid">
            <div>
              <span className="eyebrow">Our app</span>
              <h2>Powerful on mobile, careful with your data.</h2>
              <p className="showcase-lede">
                Pair the phone you already carry. The app shows what it read, what it sent, and what
                it kept, in plain language.
              </p>
              <ul className="check-list">
                <li><Check /> A sender allowlist you control, not a full inbox scan.</li>
                <li><Check /> A visible notification while the service runs.</li>
                <li><Check /> An encrypted queue, so a lost signal does not lose a payment.</li>
                <li><Check /> Raw messages deleted on the server after 30 days.</li>
              </ul>
              <div className="showcase-actions">
                <Link className="button" href="/register">
                  Start with a phone
                </Link>
                <a className="button button-secondary" href="#how-it-works">
                  Read the steps
                </a>
              </div>
            </div>
            <div className="phones">
              <div className="phone" aria-hidden="true">
                <div className="phone-screen">
                  <div className="app-top">
                    <span className="app-brand"><Mark /> Paylix</span>
                    <span className="app-avatar">PL</span>
                  </div>
                  <p className="mini-title">Good evening</p>
                  <p className="mini-sub">Recent activity</p>
                  <div className="mini-row"><span className="app-dot bkash">bK</span> bKash payment <span>Verified</span></div>
                  <div className="mini-row"><span className="app-dot nagad">Na</span> Nagad payment <span>Waiting</span></div>
                  <div className="mini-row"><Mark /> Sender allowlist <span>3 senders</span></div>
                  <div className="mini-note">This preview uses example amounts. No real payment data is shown.</div>
                </div>
              </div>
              <div className="phone" aria-hidden="true">
                <div className="phone-screen">
                  <div className="app-top">
                    <span className="app-brand"><Mark /> Paylix</span>
                    <span className="app-avatar">PL</span>
                  </div>
                  <p className="mini-title">SMS setup</p>
                  <p className="mini-sub">Only allowed senders</p>
                  <div className="mini-row"><PhoneIcon /> bKash sender <span className="mini-toggle" /></div>
                  <div className="mini-row"><PhoneIcon /> Nagad sender <span>In progress</span></div>
                  <div className="mini-row"><ShieldIcon /> OTP and PIN <span>Dropped</span></div>
                  <div className="mini-note">OTP and PIN messages are dropped on this phone and never reach Paylix.</div>
                </div>
              </div>
            </div>
          </div>
        </section>

        <section className="stats">
          <div className="shell stats-grid">
            <div>
              <span className="eyebrow">Our impact, honestly</span>
              <h2>Early, and open about it.</h2>
              <p className="stats-copy">
                Paylix is in early development. We do not publish customer counts or testimonials
                that do not exist yet. These are the limits the product is built on.
              </p>
            </div>
            <div className="stat-tiles">
              <div className="stat-tile">
                <strong>৳0</strong>
                <span>Money held by Paylix</span>
              </div>
              <div className="stat-tile">
                <strong>30</strong>
                <span>Days before raw SMS is deleted</span>
              </div>
              <div className="stat-tile">
                <strong>5</strong>
                <span>Details read from one message</span>
              </div>
            </div>
          </div>
        </section>

        <section className="steps" id="how-it-works">
          <div className="shell">
            <div className="section-head">
              <span className="eyebrow">How it works</span>
              <h2>Get started in three small steps.</h2>
              <p>A one-time pairing, a strict sender list, and a quiet check before you ship.</p>
            </div>
            <ol className="step-grid">
              <li className="step">
                <span className="step-number">1</span>
                <h3>Pair your phone</h3>
                <p>Scan a one-time code from the dashboard. The code expires in five minutes.</p>
              </li>
              <li className="step">
                <span className="step-number">2</span>
                <h3>Allow your senders</h3>
                <p>Add the bKash or Nagad sender IDs you trust. Everything else stays on the phone.</p>
              </li>
              <li className="step">
                <span className="step-number">3</span>
                <h3>Start verifying</h3>
                <p>Your store asks the API, and Paylix answers from the message on your phone.</p>
              </li>
            </ol>
          </div>
        </section>

        <section className="faq" id="questions">
          <div className="shell faq-grid">
            <div className="faq-intro">
              <span className="eyebrow">FAQs</span>
              <h2>Frequently asked questions.</h2>
              <p>Short answers, including the ones that keep this product honest.</p>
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
                    No. Paylix is independent and not affiliated with either provider. Provider
                    names are used only to describe which messages the software can read.
                  </p>
                </details>
                <details>
                  <summary>
                    Does the app read all my SMS?
                    <Plus />
                  </summary>
                  <p className="faq-answer">
                    No. The Android app checks the sender against your allowlist first. Messages
                    from other senders stay on the phone. OTP and PIN messages are dropped on the
                    phone. Raw payment messages are encrypted on the server and deleted after 30
                    days.
                  </p>
                </details>
                <details>
                  <summary>
                    What happens if my phone is offline?
                    <Plus />
                  </summary>
                  <p className="faq-answer">
                    The app keeps allowed payment messages in an encrypted local queue and retries
                    with backoff. A payment shows as not found until the message arrives.
                  </p>
                </details>
                <details>
                  <summary>
                    Is Paylix available for live orders?
                    <Plus />
                  </summary>
                  <p className="faq-answer">
                    Not yet. Paylix is in early development, and the parser is unconfirmed until
                    real, anonymized payment messages are tested. Do not use it as the only check
                    before shipping.
                  </p>
                </details>
              </div>
            </div>
            <aside className="support-card">
              <span className="support-icon"><HeadsetIcon /></span>
              <h3>Still have questions?</h3>
              <p>Read the API notes, or open an issue on GitHub. We answer in the open.</p>
              <a
                className="button button-secondary button-small"
                href="https://github.com/explorearafat"
                rel="noreferrer noopener"
                target="_blank"
              >
                Contact support
              </a>
            </aside>
          </div>
        </section>

        <section className="cta">
          <div className="shell">
            <div className="cta-card">
              <span className="eyebrow">Get started today</span>
              <h2>Ready to check a payment the quiet way?</h2>
              <p>
                Create an account, pair the phone in your pocket, and let your store ask one clear
                question before it ships.
              </p>
              <div className="cta-actions">
                <Link className="button" href="/register">
                  Create an account
                </Link>
                <Link className="button button-secondary" href="/login">
                  Sign in
                </Link>
              </div>
            </div>
          </div>
        </section>
      </main>
      <Footer />
    </>
  );
}
