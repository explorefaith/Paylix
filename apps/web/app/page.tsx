import Link from "next/link";
import { Footer } from "@/components/Footer";
import { SiteHeader } from "@/components/SiteHeader";
import { getServerLocale, getServerT } from "@/lib/i18n/server";
import { PhoneStatusBar } from "@/components/PhoneStatusBar";
import type { Locale } from "@/lib/i18n/core";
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

type T = Awaited<ReturnType<typeof getServerT>>;

function HeroPhone({ t, locale }: { t: T; locale: Locale }) {
  return (
    <div className="phone-wrap">
      <div className="phone">
        <div className="phone-screen">
          <PhoneStatusBar locale={locale} />
          <div className="app-top">
            <span className="app-brand">
              <Mark />
              Paylix
            </span>
            <span className="app-avatar" aria-hidden="true">PL</span>
          </div>
          <p className="app-greet">{t("phone.greet")}</p>
          <div className="app-total">
            <span>{t("phone.verifiedToday")}</span>
            <strong>৳1,250.00</strong>
            <em>{t("phone.notReal")}</em>
          </div>
          <div className="verify-card">
            <span className="verify-check">
              <svg viewBox="0 0 20 20" aria-hidden="true" focusable="false">
                <path d="M4.5 10.4l3.4 3.4L15.6 6" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round" />
              </svg>
            </span>
            <b>{t("phone.verified")}</b>
            <strong>৳1,250.00</strong>
            <small>TrxID FAKE12345A · bKash</small>
          </div>
          <div className="app-list-head">
            <strong>{t("phone.recent")}</strong>
            <span>{t("phone.exampleData")}</span>
          </div>
          <div className="app-row">
            <img src="/logos/bkash.png" alt="bKash" className="app-dot bkash" />
            <div>
              <strong>bKash · ৳1,250</strong>
              <span>TrxID FAKE12345A</span>
            </div>
            <em>{t("phone.verifiedTag")}</em>
          </div>
          <div className="app-row">
            <img src="/logos/nagad.png" alt="Nagad" className="app-dot nagad" />
            <div>
              <strong>Nagad · ৳500</strong>
              <span>{t("phone.waitingSender")}</span>
            </div>
            <em>{t("phone.waiting")}</em>
          </div>
          <div className="app-row">
            <img src="/logos/rocket.png" alt="Rocket" className="app-dot rocket" />
            <div>
              <strong>Rocket · ৳750</strong>
              <span>TrxID FAKE67890B</span>
            </div>
            <em>{t("phone.verifiedTag")}</em>
          </div>
          <div className="app-row">
            <img src="/logos/upay.png" alt="Upay" className="app-dot upay" />
            <div>
              <strong>Upay · ৳300</strong>
              <span>{t("phone.waitingSender")}</span>
            </div>
            <em>{t("phone.waiting")}</em>
          </div>
          <div className="app-tabs" aria-hidden="true">
            <span><i /> {t("phone.tabHome")}</span>
            <span><i /> {t("phone.tabMessages")}</span>
            <span><i /> {t("phone.tabSettings")}</span>
            <span><i /> {t("phone.tabMore")}</span>
          </div>
          <div className="phone-home" aria-hidden="true" />
        </div>
      </div>
    </div>
  );
}

export default async function Home() {
  const locale = await getServerLocale();
  const t = await getServerT();
  return (
    <>
      <a className="skip-link" href="#main">
        {t("a11y.skip")}
      </a>
      <SiteHeader />
      <main className="landing-main" id="main">
        <section className="hero">
          <div className="shell hero-grid">
            <div>
              <h1>{t("hero.title")}</h1>
              <p className="hero-lede">{t("hero.lede")}</p>
              <div className="hero-actions">
                <Link className="button" href="/register">
                  {t("hero.ctaPrimary")}
                </Link>
                <a className="button button-secondary" href="#how-it-works">
                  {t("hero.ctaSecondary")}
                </a>
              </div>
              <p className="hero-proof">
                <span><Check /> {t("hero.proof1")}</span>
                <span><Check /> {t("hero.proof2")}</span>
              </p>
            </div>
            <div className="hero-visual">
              <span className="hero-glow" aria-hidden="true" />
              <img src="/logos/bkash.png" alt="bKash" className="chip chip--bkash" />
              <HeroPhone t={t} locale={locale} />
              <img src="/logos/nagad.png" alt="Nagad" className="chip chip--nagad" />
              <img src="/logos/rocket.png" alt="Rocket" className="chip chip--rocket" />
              <img src="/logos/upay.png" alt="Upay" className="chip chip--upay" />
              <p className="phone-caption">{t("hero.caption")}</p>
            </div>
          </div>
        </section>

        <section className="features" id="features">
          <div className="shell">
            <div className="section-head">
              <span className="eyebrow">{t("features.eyebrow")}</span>
              <h2>{t("features.title")}</h2>
              <p>{t("features.lede")}</p>
            </div>
            <div className="feature-grid">
              <article className="feature-card">
                <span className="feature-icon"><ShieldIcon /></span>
                <h3>{t("features.1.title")}</h3>
                <p>{t("features.1.body")}</p>
              </article>
              <article className="feature-card">
                <span className="feature-icon"><BoltIcon /></span>
                <h3>{t("features.2.title")}</h3>
                <p>{t("features.2.body")}</p>
              </article>
              <article className="feature-card">
                <span className="feature-icon"><PhoneIcon /></span>
                <h3>{t("features.3.title")}</h3>
                <p>{t("features.3.body")}</p>
              </article>
              <article className="feature-card">
                <span className="feature-icon"><CodeIcon /></span>
                <h3>{t("features.4.title")}</h3>
                <p>{t("features.4.body")}</p>
              </article>
            </div>
          </div>
        </section>

        <section className="showcase" id="app">
          <div className="shell showcase-grid">
            <div>
              <span className="eyebrow">{t("showcase.eyebrow")}</span>
              <h2>{t("showcase.title")}</h2>
              <p className="showcase-lede">{t("showcase.lede")}</p>
              <ul className="check-list">
                <li><Check /> {t("showcase.1")}</li>
                <li><Check /> {t("showcase.2")}</li>
                <li><Check /> {t("showcase.3")}</li>
                <li><Check /> {t("showcase.4")}</li>
              </ul>
              <div className="showcase-actions">
                <Link className="button" href="/register">
                  {t("showcase.ctaPrimary")}
                </Link>
                <a className="button button-secondary" href="#how-it-works">
                  {t("showcase.ctaSecondary")}
                </a>
              </div>
            </div>
            <div className="phones">
              <div className="phone" aria-hidden="true">
                <div className="phone-screen">
                  <PhoneStatusBar locale={locale} />
                  <div className="app-top">
                    <span className="app-brand"><Mark /> Paylix</span>
                    <span className="app-avatar">PL</span>
                  </div>
                  <p className="mini-title">{t("phone.greet")}</p>
                  <p className="mini-sub">{t("mini.activity")}</p>
                  <div className="mini-row"><img src="/logos/bkash.png" alt="bKash" className="app-dot bkash" /> {t("mini.bkashPayment")} <span>{t("phone.verifiedTag")}</span></div>
                  <div className="mini-row"><img src="/logos/nagad.png" alt="Nagad" className="app-dot nagad" /> {t("mini.nagadPayment")} <span>{t("phone.waiting")}</span></div>
                  <div className="mini-row"><Mark /> {t("mini.allowlist")} <span>{t("mini.senders")}</span></div>
                  <div className="mini-note">{t("mini.previewNote")}</div>
                  <div className="phone-home" aria-hidden="true" />
                </div>
              </div>
              <div className="phone" aria-hidden="true">
                <div className="phone-screen">
                  <PhoneStatusBar locale={locale} />
                  <div className="app-top">
                    <span className="app-brand"><Mark /> Paylix</span>
                    <span className="app-avatar">PL</span>
                  </div>
                  <p className="mini-title">{t("mini.smsSetup")}</p>
                  <p className="mini-sub">{t("mini.onlyAllowed")}</p>
                  <div className="mini-row"><PhoneIcon /> {t("mini.bkashSender")} <span className="mini-toggle" /></div>
                  <div className="mini-row"><PhoneIcon /> {t("mini.nagadSender")} <span>{t("mini.inProgress")}</span></div>
                  <div className="mini-row"><ShieldIcon /> {t("mini.otpPin")} <span>{t("mini.dropped")}</span></div>
                  <div className="mini-note">{t("mini.droppedNote")}</div>
                  <div className="phone-home" aria-hidden="true" />
                </div>
              </div>
            </div>
          </div>
        </section>

        <section className="stats">
          <div className="shell stats-grid">
            <div>
              <span className="eyebrow">{t("stats.eyebrow")}</span>
              <h2>{t("stats.title")}</h2>
              <p className="stats-copy">{t("stats.body")}</p>
            </div>
            <div className="stat-tiles">
              <div className="stat-tile">
                <strong>৳0</strong>
                <span>{t("stats.1")}</span>
              </div>
              <div className="stat-tile">
                <strong>30</strong>
                <span>{t("stats.2")}</span>
              </div>
              <div className="stat-tile">
                <strong>5</strong>
                <span>{t("stats.3")}</span>
              </div>
            </div>
          </div>
        </section>

        <section className="steps" id="how-it-works">
          <div className="shell">
            <div className="section-head">
              <span className="eyebrow">{t("steps.eyebrow")}</span>
              <h2>{t("steps.title")}</h2>
              <p>{t("steps.lede")}</p>
            </div>
            <ol className="step-grid">
              <li className="step">
                <span className="step-number">1</span>
                <h3>{t("steps.1.title")}</h3>
                <p>{t("steps.1.body")}</p>
              </li>
              <li className="step">
                <span className="step-number">2</span>
                <h3>{t("steps.2.title")}</h3>
                <p>{t("steps.2.body")}</p>
              </li>
              <li className="step">
                <span className="step-number">3</span>
                <h3>{t("steps.3.title")}</h3>
                <p>{t("steps.3.body")}</p>
              </li>
            </ol>
          </div>
        </section>

        <section className="faq" id="questions">
          <div className="shell faq-grid">
            <div className="faq-intro">
              <span className="eyebrow">{t("faq.eyebrow")}</span>
              <h2>{t("faq.title")}</h2>
              <p>{t("faq.lede")}</p>
              <div className="faq-list">
                <details>
                  <summary>
                    {t("faq.1.q")}
                    <Plus />
                  </summary>
                  <p className="faq-answer">{t("faq.1.a")}</p>
                </details>
                <details>
                  <summary>
                    {t("faq.2.q")}
                    <Plus />
                  </summary>
                  <p className="faq-answer">{t("faq.2.a")}</p>
                </details>
                <details>
                  <summary>
                    {t("faq.3.q")}
                    <Plus />
                  </summary>
                  <p className="faq-answer">{t("faq.3.a")}</p>
                </details>
                <details>
                  <summary>
                    {t("faq.4.q")}
                    <Plus />
                  </summary>
                  <p className="faq-answer">{t("faq.4.a")}</p>
                </details>
                <details>
                  <summary>
                    {t("faq.5.q")}
                    <Plus />
                  </summary>
                  <p className="faq-answer">{t("faq.5.a")}</p>
                </details>
              </div>
            </div>
            <aside className="support-card">
              <span className="support-icon"><HeadsetIcon /></span>
              <h3>{t("faq.support.title")}</h3>
              <p>{t("faq.support.body")}</p>
              <a
                className="button button-secondary button-small"
                href="https://github.com/explorearafat"
                rel="noreferrer noopener"
                target="_blank"
              >
                {t("faq.support.cta")}
              </a>
            </aside>
          </div>
        </section>

        <section className="cta">
          <div className="shell">
            <div className="cta-card">
              <span className="eyebrow">{t("cta.eyebrow")}</span>
              <h2>{t("cta.title")}</h2>
              <p>{t("cta.body")}</p>
              <div className="cta-actions">
                <Link className="button" href="/register">
                  {t("cta.primary")}
                </Link>
                <Link className="button button-secondary" href="/login">
                  {t("cta.secondary")}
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
