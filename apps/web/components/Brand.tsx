"use client";

import Link from "next/link";
import { useState } from "react";

export function Brand({ small = false }: { small?: boolean }) {
  const [redraw, setRedraw] = useState(0);
  return (
    <Link
      href="/"
      className={`brand${small ? " brand--small" : ""}`}
      aria-label="Paylix home"
      onClick={() => setRedraw((value) => value + 1)}
    >
      <svg
        key={redraw}
        className={redraw > 0 ? "brand-mark brand-mark--redraw" : "brand-mark"}
        viewBox="0 0 48 48"
        aria-hidden="true"
        focusable="false"
      >
        <path className="brand-stroke" pathLength="1" d="M11 41V7h13.5c8 0 12.5 4.2 12.5 11.2 0 7.3-5.1 11.6-12.9 11.6H11" />
        <path className="brand-stroke brand-check" pathLength="1" d="M25.5 30.5l6.7 7.5L45 22" />
      </svg>
      <span className="brand-name">Paylix</span>
    </Link>
  );
}
