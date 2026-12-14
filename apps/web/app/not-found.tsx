import type { Metadata } from "next";
import Link from "next/link";

import { ErrorScreen } from "@/components/ErrorScreen";
import { getServerT } from "@/lib/i18n/server";

/** A missing page is not search content, and it says so. */
export const metadata: Metadata = {
  title: "Page not found",
  robots: { index: false, follow: false },
};

/**
 * The 404. It is a Server Component, so the words arrive in the visitor's own
 * language without shipping a dictionary to the browser and without waiting for
 * a client render.
 */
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