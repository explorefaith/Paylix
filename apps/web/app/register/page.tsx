import type { Metadata } from "next";
import { AuthForm } from "@/components/AuthForm";
import { SiteHeader } from "@/components/SiteHeader";
import { getServerT } from "@/lib/i18n/server";

export const metadata: Metadata = { title: "Create an account" };

export default async function RegisterPage() {
  const t = await getServerT();
  return (
    <>
      <a className="skip-link" href="#main">
        {t("a11y.skip")}
      </a>
      <SiteHeader />
      <main className="auth-page auth-page--signup" id="main">
        <div className="auth-card">
          <h1 className="auth-title">{t("auth.registerTitle")}</h1>
          <p className="auth-intro">{t("auth.registerIntro")}</p>
          <AuthForm mode="register" />
        </div>
      </main>
    </>
  );
}
