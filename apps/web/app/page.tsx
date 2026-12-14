import { Footer } from "@/components/Footer";
import { SiteHeader } from "@/components/SiteHeader";
import { getServerT } from "@/lib/i18n/server";
import { WarmLink } from "@/components/WarmLink";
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

export default async function Home() {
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
            <div className="hero-copy">
              <h1>{t("hero.title")}</h1>
              <p className="hero-lede">{t("hero.lede")}</p>
              <div className="hero-actions">
                <WarmLink className="button" href="/register">
                  {t("hero.ctaPrimary")}
                </WarmLink>
                <a className="button button-secondary" href="#how-it-works">
                  {t("hero.ctaSecondary")}
                </a>
              </div>
              <p className="hero-proof">
                <span><Check /> {t("hero.proof1")}</span>
                <span><Check /> {t("hero.proof2")}</span>
              </p>
              <p className="hero-caption">{t("hero.caption")}</p>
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
            <ol className="feature-list">
              <li className="feature-row">
                <span className="feature-num" aria-hidden="true">01</span>
                <div className="feature-text">
                  <h3>{t("features.1.title")}</h3>
                  <p>{t("features.1.body")}</p>
                </div>
                <span className="feature-icon"><ShieldIcon /></span>
              </li>
              <li className="feature-row">
                <span className="feature-num" aria-hidden="true">02</span>
                <div className="feature-text">
                  <h3>{t("features.2.title")}</h3>
                  <p>{t("features.2.body")}</p>
                </div>
                <span className="feature-icon"><BoltIcon /></span>
              </li>
              <li className="feature-row">
                <span className="feature-num" aria-hidden="true">03</span>
                <div className="feature-text">
                  <h3>{t("features.3.title")}</h3>
                  <p>{t("features.3.body")}</p>
                </div>
                <span className="feature-icon"><PhoneIcon /></span>
              </li>
              <li className="feature-row">
                <span className="feature-num" aria-hidden="true">04</span>
                <div className="feature-text">
                  <h3>{t("features.4.title")}</h3>
                  <p>{t("features.4.body")}</p>
                </div>
                <span className="feature-icon"><CodeIcon /></span>
              </li>
            </ol>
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
                <WarmLink className="button" href="/register">
                  {t("showcase.ctaPrimary")}
                </WarmLink>
                <a className="button button-secondary" href="#how-it-works">
                  {t("showcase.ctaSecondary")}
                </a>
              </div>
            </div>
          </div>
        </section>

        <section className="stats">
          <div className="shell">
            <div className="stats-head">
              <span className="eyebrow">{t("stats.eyebrow")}</span>
              <h2>{t("stats.title")}</h2>
              <p className="stats-copy">{t("stats.body")}</p>
            </div>
            <div className="stair" role="list">
              <div className="stair-step" role="listitem">
                <span className="stair-label">{t("stats.1")}</span>
                <strong className="stair-value">৳0</strong>
              </div>
              <div className="stair-step" role="listitem">
                <span className="stair-label">{t("stats.2")}</span>
                <strong className="stair-value">30</strong>
              </div>
              <div className="stair-step" role="listitem">
                <span className="stair-label">{t("stats.3")}</span>
                <strong className="stair-value">5</strong>
              </div>
              <span className="stair-tick" aria-hidden="true">✓</span>
            </div>
          </div>
        </section>

        <section className="steps" id="how-it-works">
          <div className="shell steps-sheet">
            <div className="section-head steps-head">
              <span className="eyebrow">{t("steps.eyebrow")}</span>
              <h2>{t("steps.title")}</h2>
              <p>{t("steps.lede")}</p>
            </div>
            <ol className="step-grid">
              <li className="step">
                <span className="step-number">1</span>
                <h3>{t("steps.1.title")}</h3>
                <p>{t("steps.1.body")}</p>
                <span className="step-arrow" aria-hidden="true">
                  <svg viewBox="0 0 48 28" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round">
                    <path d="M3 21C14 6 28 3 42 12" strokeDasharray="1 5" />
                    <path d="M34 5l9 6-12 3" />
                  </svg>
                </span>
              </li>
              <li className="step">
                <span className="step-number">2</span>
                <h3>{t("steps.2.title")}</h3>
                <p>{t("steps.2.body")}</p>
                <span className="step-arrow" aria-hidden="true">
                  <svg viewBox="0 0 48 28" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round">
                    <path d="M3 8C15 22 29 25 42 17" strokeDasharray="1 5" />
                    <path d="M33 12l10 4-7 8" />
                  </svg>
                </span>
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
            <div className="section-head cta-head">
              <h2>{t("cta.title")}</h2>
              <p>{t("cta.body")}</p>
            </div>
            <div className="cta-actions">
              <WarmLink className="button" href="/register">
                {t("cta.primary")}
              </WarmLink>
              <WarmLink className="button button-secondary" href="/login">
                {t("cta.secondary")}
              </WarmLink>
            </div>
            <ul className="check-list cta-proof">
              <li><Check /> {t("hero.proof1")}</li>
              <li><Check /> {t("hero.proof2")}</li>
            </ul>
          </div>
        </section>
      </main>
      <Footer />
    </>
  );
}
