import Link from "next/link";
import { Brand } from "./Brand";

export function Footer() {
  return (
    <footer className="site-footer">
      <div className="shell footer-grid">
        <div className="footer-brand">
          <Brand small />
          <p>Payment verification for online sellers in Bangladesh.</p>
          <p className="fine">Paylix is not affiliated with bKash or Nagad. No money passes through Paylix.</p>
        </div>
        <div className="footer-links">
          <div>
            <p className="footer-heading">Product</p>
            <Link href="/#how-it-works">How it works</Link>
            <Link href="/#questions">Questions</Link>
            <Link href="/dashboard">Dashboard</Link>
          </div>
          <div>
            <p className="footer-heading">Elsewhere</p>
            <a href="https://github.com/explorearafat" rel="noreferrer noopener" target="_blank">
              GitHub
            </a>
            <a href="https://facebook.com/exploreeyasin" rel="noreferrer noopener" target="_blank">
              Facebook
            </a>
            <Link href="/policy">Policy</Link>
          </div>
        </div>
      </div>
      <div className="shell footer-base">
        <span>© 2026 Paylix</span>
        <span>Built in Bangladesh. Early development.</span>
      </div>
    </footer>
  );
}
