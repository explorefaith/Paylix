"use client";

import { useEffect, useRef, useState, useSyncExternalStore } from "react";

const steps = [
  "Pair your phone with a one-time code.",
  "Allow the senders you trust.",
  "A payment SMS arrives; OTPs and PINs are dropped on the phone.",
  "SwipPay reads the amount and TrxID.",
  "Your store checks before it ships.",
];

const reducedMotionQuery = "(prefers-reduced-motion: reduce)";

function subscribeToMotion(listener: () => void) {
  const query = window.matchMedia(reducedMotionQuery);
  query.addEventListener("change", listener);
  return () => query.removeEventListener("change", listener);
}

function reducedMotionSnapshot() {
  return window.matchMedia(reducedMotionQuery).matches;
}

export function NotebookStory() {
  const [started, setStarted] = useState(false);
  const [typed, setTyped] = useState<string[]>(() => steps.map(() => ""));
  const [done, setDone] = useState(false);
  const [run, setRun] = useState(0);
  const ref = useRef<HTMLDivElement>(null);
  const reduced = useSyncExternalStore(subscribeToMotion, reducedMotionSnapshot, () => false);
  const finished = reduced || done;

  useEffect(() => {
    const node = ref.current;
    if (!node) return;
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) {
          setStarted(true);
          observer.disconnect();
        }
      },
      { threshold: 0.28 },
    );
    observer.observe(node);
    return () => observer.disconnect();
  }, []);

  useEffect(() => {
    if (!started || reduced) return;
    let cancelled = false;
    let timer = 0;
    const type = (stepIndex: number, charIndex: number) => {
      if (cancelled) return;
      setTyped((current) => {
        const next = [...current];
        next[stepIndex] = steps[stepIndex].slice(0, charIndex);
        return next;
      });
      if (charIndex < steps[stepIndex].length) {
        const delay = 26 + ((charIndex * 11 + stepIndex * 17) % 42);
        timer = window.setTimeout(() => type(stepIndex, charIndex + 1), delay);
      } else if (stepIndex < steps.length - 1) {
        timer = window.setTimeout(() => type(stepIndex + 1, 0), 420);
      } else {
        setDone(true);
      }
    };
    timer = window.setTimeout(() => type(0, 0), 450);
    return () => {
      cancelled = true;
      window.clearTimeout(timer);
    };
  }, [started, reduced, run]);

  function writeAgain() {
    setTyped(steps.map(() => ""));
    setDone(false);
    setStarted(true);
    setRun((value) => value + 1);
  }

  return (
    <div className="notebook" ref={ref}>
      <div className="notebook-inner">
        <p className="notebook-title" aria-hidden="true">
          Five small steps, in ink.
        </p>
        <ol className="notebook-steps">
          {steps.map((step, index) => (
            <li className="notebook-step" key={step}>
              <span className="notebook-number" aria-hidden="true">
                <svg viewBox="0 0 44 40" preserveAspectRatio="none" focusable="false">
                  <path
                    pathLength="1"
                    d="M38.7 8.2c-2.1-4.1-9.2-5.5-18-4.1C11 5.7 4.5 11.4 4.8 20.2c.3 8.3 8.4 13.8 18.3 12.9 9.4-.9 15.9-6.7 15.3-14.7-.3-4.5-2.9-8-6.8-10"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="1.1"
                    strokeLinecap="round"
                  />
                </svg>
                {index + 1}
              </span>
              <span className="sr-only">{step}</span>
              <div className="notebook-text" aria-hidden="true">
                <span>{reduced ? step : typed[index]}</span>
                {!finished && typed[index].length > 0 && typed[index].length < step.length ? (
                  <span className="pen-cursor" />
                ) : null}
              </div>
              <svg
                className={`step-underline${(reduced ? step : typed[index]) === step ? " is-written" : ""}`}
                viewBox="0 0 220 7"
                preserveAspectRatio="none"
                aria-hidden="true"
                focusable="false"
              >
                <path pathLength="1" d="M2 4c42-3 83 2 121 0 32-1.5 64-2 95-1" fill="none" stroke="currentColor" strokeWidth="1.3" strokeLinecap="round" />
              </svg>
              {index < steps.length - 1 ? (
                <svg className="step-arrow" viewBox="0 0 22 28" aria-hidden="true" focusable="false">
                  <path d="M12 2c-5 4 5 8 0 13c-3 3-3 5-2 8" fill="none" stroke="currentColor" strokeWidth="1.2" strokeLinecap="round" />
                  <path d="M6 19l4 5l4-4" fill="none" stroke="currentColor" strokeWidth="1.2" strokeLinecap="round" strokeLinejoin="round" />
                </svg>
              ) : null}
            </li>
          ))}
        </ol>
        <div className={`stamp-wrap${finished ? " is-visible" : ""}`} aria-hidden={!finished}>
          <div className="verified-stamp">Verified</div>
        </div>
        <div className="notebook-actions">
          <button className="write-again" type="button" onClick={writeAgain}>
            <svg viewBox="0 0 20 20" aria-hidden="true" focusable="false">
              <path d="M3.5 12.8A6.5 6.5 0 1 0 5.2 5" fill="none" stroke="currentColor" strokeWidth="1.3" strokeLinecap="round" />
              <path d="M3.2 2.8l.2 4.7 4.6-.3" fill="none" stroke="currentColor" strokeWidth="1.3" strokeLinecap="round" strokeLinejoin="round" />
            </svg>
            Write it again
          </button>
          <span className="notebook-note">No PIN. No OTP. No screenshots.</span>
        </div>
      </div>
    </div>
  );
}
