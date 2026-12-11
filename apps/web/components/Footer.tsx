import Link from "next/link";
import { getServerT } from "@/lib/i18n/server";
import { Brand } from "./Brand";

export async function Footer() {
  const t = await getServerT();
  return (
    <footer className="site-footer">
      <div className="shell footer-grid">
        <div className="footer-brand">
          <Brand small />
          <p>{t("footer.tagline")}</p>
          <p className="fine">{t("footer.disclaimer")}</p>
        </div>
        <div className="footer-links">
          <div>
            <p className="footer-heading">{t("footer.product")}</p>
            <Link href="/#how-it-works">{t("footer.how")}</Link>
            <Link href="/#questions">{t("footer.questions")}</Link>
            <Link href="/dashboard">{t("footer.dashboard")}</Link>
          </div>
          <div>
            <p className="footer-heading">{t("footer.elsewhere")}</p>
            <a href="https://github.com/explorearafat" rel="noreferrer noopener" target="_blank">
              {t("footer.github")}
            </a>
            <a href="https://facebook.com/exploreeyasin" rel="noreferrer noopener" target="_blank">
              {t("footer.facebook")}
            </a>
            <Link href="/policy">{t("footer.policy")}</Link>
          </div>
        </div>
      </div>
      <div className="shell footer-base">
        <span>{t("footer.rights")}</span>
        <span>{t("footer.built")}</span>
      </div>
    </footer>
  );
}
