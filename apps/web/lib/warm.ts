/**
 * Warming the API so sign-in never has to wait for it to wake up.
 *
 * The backend runs on a free host that sleeps when idle. A cold start there
 * takes up to a minute, which dwarfs everything else on the sign-in path — the
 * password check itself is about a second — so the useful move is to start that
 * minute earlier: when the landing page or an auth page first opens, and again
 * the moment a visitor shows intent (hover or focus on a sign-in link, typing
 * into the form). By the time the button is pressed the instance is usually
 * already awake.
 *
 * Every function here is fire-and-forget. Nothing is awaited, nothing carries a
 * credential, and a failed ping costs nothing.
 */

let warmed = false;
let warming: Promise<unknown> | null = null;

/** Ping the health endpoint once per page load. Safe to call on every render. */
export function warmApi(): Promise<unknown> {
  if (warmed) return warming ?? Promise.resolve();
  warmed = true;
  try {
    warming = fetch("/backend/health", {
      credentials: "omit",
      cache: "no-store",
      // keepalive lets the ping survive a navigation that follows immediately.
      keepalive: true,
    }).catch(() => undefined);
  } catch {
    warming = Promise.resolve();
  }
  return warming;
}

/** Forget that we warmed, so the next page load can do it again. */
export function resetApiWarm() {
  warmed = false;
  warming = null;
}

/**
 * Handlers for intent signals. Spread onto a sign-in / sign-up link so hovering
 * or tabbing to it starts the wake-up before the click lands.
 */
export function warmOnIntent() {
  return {
    onMouseEnter: () => void warmApi(),
    onFocus: () => void warmApi(),
    onTouchStart: () => void warmApi(),
  };
}
