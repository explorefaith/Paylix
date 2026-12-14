import type { ReactNode } from "react";

import { Brand } from "@/components/Brand";

/**
 * The one shape for a page that could not be delivered: a missing route or a
 * failure while drawing one.
 *
 * It is deliberately not a dashboard panel. A visitor who lands here is often
 * lost rather than signed in — a mistyped link, an old bookmark, a shop's
 * checkout that has been replaced — so the page carries its own navigation and
 * says what did *not* happen. "Nothing was charged" is the sentence that matters
 * most on a payments site: the reader's first worry is their money, and the page
 * can answer it immediately.
 */
export function ErrorScreen({
  code,
  eyebrow,
  title,
  body,
  note,
  reference,
  actions,
  links,
}: {
  /** The big display mark — 404 for a missing page, nothing for a failure. */
  code?: string;
  /** A small label above the title, used when there is no code to show. */
  eyebrow?: string;
  title: string;
  body: string;
  /** A handwritten aside under the actions. */
  note?: string;
  /** The digest of a crash, so a report can be matched to the server log. */
  reference?: string;
  /** The two buttons this page is really offering. */
  actions: ReactNode;
  /** Quiet links, for the reader who came here looking for something else. */
  links?: ReactNode;
}) {
  return (
    <main className="oops" id="main">
      <article className="oops-card">
        <div className="oops-brand">
          <Brand />
        </div>

        {code ? (
          <p className="oops-code">
            {code}
            <svg className="oops-scribble" viewBox="0 0 180 12" aria-hidden="true" focusable="false">
              <path d="M2 8c22-6 44 4 66-1s44-6 66 1 30 2 44-3" />
            </svg>
          </p>
        ) : null}
        {eyebrow ? <p className="oops-eyebrow">{eyebrow}</p> : null}

        <h1 className="oops-title">{title}</h1>
        <p className="oops-body">{body}</p>

        <div className="oops-actions">{actions}</div>
        {links ? <div className="oops-links">{links}</div> : null}

        {/* The digest sits above the note because the note tells the reader to
            quote it, and every translation of that line says "above". */}
        {reference ? <p className="oops-reference">{reference}</p> : null}
        {note ? <p className="oops-note">{note}</p> : null}
      </article>
    </main>
  );
}