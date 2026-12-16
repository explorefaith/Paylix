import type { Metadata } from "next";
import Link from "next/link";

import { ErrorScreen } from "@/components/ErrorScreen";
import { getServerT } from "@/lib/i18n/server";


export const metadata: Metadata = {
  title: "Page not found",
  robots: { index: false, follow: false },
};


export default async function NotFoundPage() {
  const t = await getServerT();
  return (
    <ErrorScreen
      code={t("error.notFoundCode")}
      title={t("error.notFoundTitle")}
      body={t("error.notFoundBody")}
      note={t("error.notFoundNote")}
      actions={
        <>
          <Link className="button" href="/">
            {t("error.home")}
          </Link>
          <Link className="button button-secondary" href="/dashboard">
            {t("error.dashboard")}
          </Link>
        </>
      }
      links={
        <>
          <Link href="/login">{t("nav.signin")}</Link>
          <Link href="/policy">{t("error.policy")}</Link>
        </>
      }
    />
  );
}