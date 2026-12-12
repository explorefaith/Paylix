import type { Metadata } from "next";
import { AuthForm } from "@/components/AuthForm";
import { SiteHeader } from "@/components/SiteHeader";
import { getServerT } from "@/lib/i18n/server";
import "../auth-stage.css";

export const metadata: Metadata = { title: "Create an account" };

const proofIcons = [
  <svg key="lock" viewBox="0 0 20 20" aria-hidden="true" focusable="false">
    <rect x="4" y="9" width="12" height="8.5" rx="1.8" fill="none" stroke="currentColor" strokeWidth="1.4" />
    <path d="M6.8 9V6.6a3.2 3.2 0 016.4 0V9" fill="none" stroke="currentColor" strokeWidth="1.4" />
    <circle cx="10" cy="13.2" r="1" fill="currentColor" />
  </svg>,
  <svg key="eye" viewBox="0 0 20 20" aria-hidden="true" focusable="false">
    <path d="M1.8 10c2-3.3 4.8-5 8.2-5s6.2 1.7 8.2 5c-2 3.3-4.8 5-8.2 5s-6.2-1.7-8.2-5z" fill="none" stroke="currentColor" strokeWidth="1.4" strokeLinejoin="round" />
    <circle cx="10" cy="10" r="2.5" fill="none" stroke="currentColor" strokeWidth="1.4" />
  </svg>,
  <svg key="bolt" viewBox="0 0 20 20" aria-hidden="true" focusable="false">
    <path d="M11 2L4 11.5h4.4L8 18l7-9.5H10.6L11 2z" fill="none" stroke="currentColor" strokeWidth="1.4" strokeLinejoin="round" />
  </svg>,
];

export default async function RegisterPage() {
  const t = await getServerT();
  const proofs = [t("hero.proof1"), t("hero.proof2"), t("showcase.3")];

  return (
    <>
      <a className="skip-link" href="#main">
        {t("a11y.skip")}
      </a>
      <SiteHeader />
      <main className="auth-page auth-page--signup" id="main">
        <div className="auth-bg" aria-hidden="true" />
        <div className="auth-shade" aria-hidden="true" />
        <div className="auth-inner">
          <div className="auth-copy">
            <h1 className="auth-title">{t("auth.registerTitle")}</h1>
            <p className="auth-intro">{t("auth.registerIntro")}</p>
            <ul className="auth-proof">
              {proofs.map((proof, index) => (
                <li key={proof}>
                  {proofIcons[index % proofIcons.length]}
                  <span>{proof}</span>
                </li>
              ))}
            </ul>
            <AuthForm mode="register" />
          </div>
        </div>
      </main>
    </>
  );
}
