import type { Metadata } from "next";
import { AuthForm } from "@/components/AuthForm";
import { SiteHeader } from "@/components/SiteHeader";
import { getServerT } from "@/lib/i18n/server";

export const metadata: Metadata = { title: "Sign in" };

export default async function LoginPage() {
  const t = await getServerT();
  return (
    <>
      <a className="skip-link" href="#main">
        {t("a11y.skip")}
      </a>
      <SiteHeader />
      <main className="auth-page" id="main">
        <div className="auth-card">
          <h1 className="auth-title">{t("auth.loginTitle")}</h1>
          <p className="auth-intro">{t("auth.loginIntro")}</p>
          <AuthForm mode="login" />
        </div>
      </main>
    </>
  );
}
