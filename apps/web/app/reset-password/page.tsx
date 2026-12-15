import type { Metadata } from "next";

import { ResetPasswordForm } from "@/components/Recovery";
import { SiteHeader } from "@/components/SiteHeader";
import { getServerT } from "@/lib/i18n/server";
import "../auth-stage.css";

export const metadata: Metadata = {
  title: "Choose a new password",
  robots: { index: false, follow: false },
};

/**
 * The page behind a reset link. The token stays in the URL — it is the
 * credential, and the page never stores or logs it — and the form posts it once.
 */
export default async function ResetPasswordPage({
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
            <h1 className="auth-title">{t("auth.resetTitle")}</h1>
            <ResetPasswordForm token={typeof token === "string" ? token : ""} />
          </div>
        </div>
      </main>
    </>
  );
}
