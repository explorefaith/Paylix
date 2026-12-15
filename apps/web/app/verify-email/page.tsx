import type { Metadata } from "next";

import { VerifyEmailPanel } from "@/components/Recovery";
import { SiteHeader } from "@/components/SiteHeader";
import { getServerT } from "@/lib/i18n/server";
import "../auth-stage.css";

export const metadata: Metadata = {
  title: "Verify your email",
  robots: { index: false, follow: false },
};

export default async function VerifyEmailPage({
  searchParams,
}: {
  searchParams: Promise<{ token?: string }>;
}) {
  const t = await getServerT();
  const { token } = await searchParams;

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
            <h1 className="auth-title">{t("auth.verifyHeading")}</h1>
            <p className="auth-intro">{t("auth.verifyIntro")}</p>
            <VerifyEmailPanel token={typeof token === "string" ? token : ""} />
          </div>
        </div>
      </main>
    </>
  );
}
