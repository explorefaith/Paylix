"use client";

import { useEffect, useRef, useState } from "react";

const sms =
  "You have received Tk 1,250.00 from 01700000000. TrxID FAKE12345A. Reference: order-8.";

function ReplayIcon() {
  return (
    <svg viewBox="0 0 20 20" aria-hidden="true" focusable="false">
      <path d="M4.2 7.3A6.4 6.4 0 1 1 3.8 12" fill="none" stroke="currentColor" strokeWidth="1.4" strokeLinecap="round" />
      <path d="M3.4 3.8v4.1h4.1" fill="none" stroke="currentColor" strokeWidth="1.4" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

export function ExampleMessage() {
  const [phase, setPhase] = useState<"sms" | "fields">("sms");
  const [run, setRun] = useState(0);
  const reduced = useRef(false);

  useEffect(() => {
    reduced.current = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    if (reduced.current) {
      setPhase("fields");
      return;
    }
    const timer = window.setTimeout(() => setPhase("fields"), 2400);
    return () => window.clearTimeout(timer);
  }, [run]);

  function replay() {
    setPhase(reduced.current ? "fields" : "sms");
    setRun((value) => value + 1);
  }

  return (
    <figure className="example" aria-label="Example of a payment SMS becoming verified details">
      <div className="example-top">
        <span className="example-label">Example, not a real payment</span>
        <span className="example-provider">bKash</span>
      </div>
      <div className="example-stage" aria-live="polite">
        {phase === "sms" ? (
          <div className="sms">
            <p className="sms-sender">bKash</p>
            <p className="sms-text">{sms}</p>
            <p className="sms-meta">Received just now</p>
          </div>
        ) : (
          <div className="extracted">
            <div className="field">
              <span>Amount</span>
              <strong className="amount">৳1,250.00</strong>
            </div>
            <div className="field">
              <span>Transaction ID</span>
              <strong>FAKE12345A</strong>
            </div>
            <div className="field">
              <span>Sender</span>
              <strong>01700000000</strong>
            </div>
            <div className="field">
              <span>Reference</span>
              <strong>order-8</strong>
            </div>
            <div className="match">
              <svg viewBox="0 0 20 20" aria-hidden="true" focusable="false">
                <path d="M3.5 10.5l4.2 4.2L16.8 5" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round" />
              </svg>
              <span>Matches the order</span>
            </div>
          </div>
        )}
      </div>
      <figcaption className="example-bottom">
        <span>{phase === "sms" ? "Five details, read from one message." : "Amount and TrxID both must match."}</span>
        <button className="replay" type="button" onClick={replay}>
          <ReplayIcon />
          Replay
        </button>
      </figcaption>
    </figure>
  );
}
