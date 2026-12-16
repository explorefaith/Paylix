import type { ReactNode } from "react";

import { Brand } from "@/components/Brand";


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
  
  code?: string;
  
  eyebrow?: string;
  title: string;
  body: string;
  
  note?: string;
  
  reference?: string;
  
  actions: ReactNode;
  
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

        {}
        {reference ? <p className="oops-reference">{reference}</p> : null}
        {note ? <p className="oops-note">{note}</p> : null}
      </article>
    </main>
  );
}