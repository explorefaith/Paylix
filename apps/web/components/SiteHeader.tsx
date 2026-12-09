import Link from "next/link";
import { Brand } from "./Brand";

export function SiteHeader() {
  return (
    <header className="site-header">
      <div className="shell site-header-inner">
        <Brand />
        <nav className="site-nav" aria-label="Main">
          <Link className="site-nav-link site-nav-secondary" href="/#how-it-works">
            How it works
          </Link>
          <Link className="site-nav-link site-nav-secondary" href="/#questions">
            Questions
          </Link>
          <Link className="site-nav-link" href="/login">
            Sign in
          </Link>
          <Link className="button button-small" href="/register">
            Start
          </Link>
        </nav>
      </div>
    </header>
  );
}
