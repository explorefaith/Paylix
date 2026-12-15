"use client";

import Link from "next/link";
import { useState } from "react";

export function Brand({ small = false }: { small?: boolean }) {
  const [redraw, setRedraw] = useState(0);
  return (
    <Link
      href="/"
      className={`brand${small ? " brand--small" : ""}`}
      aria-label="SwipPay home"
      onClick={() => setRedraw((value) => value + 1)}
    >
      <svg
        key={redraw}
        className={redraw > 0 ? "brand-mark brand-mark--redraw" : "brand-mark"}
        viewBox="56 60 724 480"
        fill="none"
        stroke="currentColor"
        strokeWidth="44"
        strokeLinecap="round"
        strokeLinejoin="round"
        aria-hidden="true"
        focusable="false"
      >
        <path className="brand-stroke" pathLength="1" d="M412 167 L343 102 Q307 74 271 102 L107 263 Q76 298 107 333 L271 494 Q307 522 343 494 L566 273" />
        <path className="brand-stroke" pathLength="1" d="M297 299 L497 103 Q534 74 571 103 L734 263 Q764 298 734 333 L571 494 Q534 522 497 494 L429 429" />
        <path className="brand-stroke" pathLength="1" d="M470 260 L545 262 Q574 264 575 292 L580 371" />
      </svg>
      <span className="brand-name">SwipPay</span>
    </Link>
  );
}
