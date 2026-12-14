"use client";

import Link from "next/link";

import { ErrorScreen } from "@/components/ErrorScreen";
import { useT } from "@/components/LanguageProvider";

/**
 * What a visitor sees when a page throws while rendering.
 *
 * The message is deliberately the same for every failure: in production Next
 * forwards a generic message for server errors, and a payments site should not
 * guess at a cause it cannot see. The digest is the exception — it is the one
 * piece of information that lets a report be matched to the server's log, so it
 * is shown when it exists and left out when it does not.
 */
export default function ErrorPage({ error, retry }: { error: unknown; retry: () => void }) {
  const t = useT();
  const digest =
    error !== null && typeof error === "object" && "digest" in error
      ? String((error as { digest?: string }).digest ?? "")
      : "";

  return (
    <ErrorScreen
      eyebrow={t("error.errorCode")}
      title={t("error.errorTitle")}
      body={t("error.errorBody")}
      note={t("error.errorNote")}
      reference={digest ? `${t("error.reference")}: ${digest}` : undefined}
      actions={
        <>
          <button className="button" type="button" onClick={() => retry()}>
            {t("error.retry")}
          </button>
          <Link className="button button-secondary" href="/">
            {t("error.home")}
          </Link>
        </>
      }
      links={
        <>
          <Link href="/dashboard">{t("error.dashboard")}</Link>
          <Link href="/policy">{t("error.policy")}</Link>
        </>
      }
    />
  );
}