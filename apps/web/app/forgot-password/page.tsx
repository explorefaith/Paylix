import type { Metadata } from "next";

import { ForgotPasswordForm } from "@/components/Recovery";
import { SiteHeader } from "@/components/SiteHeader";
import { getServerT } from "@/lib/i18n/server";
import "../auth-stage.css";

/** A recovery page is for one person and one moment; it stays out of search. */
export const metadata: Metadata = {
  title: "Reset your password",
  robots: { index: false, follow: false },
};

export default async function ForgotPasswordPage() {
  const t = await getServerT();
  return (
    <>
      <a className="skip-link" href="#main">
        {t("a11y.skip")}
      </a>
      <SiteHeader />
      <main className="auth-page auth-page--signup auth-page--login" id="main">
        <div className="auth-bg" aria-hidden="true" />
        <div className="auth-shade" aria-hidden="true" />
        <div className="auth-inner">
          <div className="auth-copy">
            <h1 className="auth-title">{t("auth.forgotTitle")}</h1>
            <p className="auth-intro">{t("auth.forgotIntro")}</p>
            <ForgotPasswordForm />
          </div>
        </div>
      </main>
    </>
  );
}
