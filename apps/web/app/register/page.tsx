import type { Metadata } from "next";
import { AuthForm } from "@/components/AuthForm";
import { SiteHeader } from "@/components/SiteHeader";

export const metadata: Metadata = { title: "Create an account" };

export default function RegisterPage() {
  return (
    <>
      <a className="skip-link" href="#main">
        Skip to content
      </a>
      <SiteHeader />
      <main className="auth-page" id="main">
        <div className="auth-card">
          <h1 className="auth-title">Create your account.</h1>
          <p className="auth-intro">
            One account holds your devices, allowed senders, and API keys. Paylix is in early
            development.
          </p>
          <AuthForm mode="register" />
        </div>
      </main>
    </>
  );
}
