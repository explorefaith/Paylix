import type { Metadata } from "next";
import { AuthForm } from "@/components/AuthForm";
import { SiteHeader } from "@/components/SiteHeader";

export const metadata: Metadata = { title: "Sign in" };

export default function LoginPage() {
  return (
    <>
      <SiteHeader />
      <main className="auth-page">
        <div className="auth-card">
          <h1 className="auth-title">Sign in to Paylix.</h1>
          <p className="auth-intro">Your devices, sender list, and API keys are waiting.</p>
          <AuthForm mode="login" />
        </div>
      </main>
    </>
  );
}
