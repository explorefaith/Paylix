

let warmed = false;
let warming: Promise<unknown> | null = null;


export function warmApi(): Promise<unknown> {
  if (warmed) return warming ?? Promise.resolve();
  warmed = true;
  try {
    warming = fetch("/backend/health", {
      credentials: "omit",
      cache: "no-store",
      
      keepalive: true,
    }).catch(() => undefined);
  } catch {
    warming = Promise.resolve();
  }
  return warming;
}


export function resetApiWarm() {
  warmed = false;
  warming = null;
}


export function warmOnIntent() {
  return {
    onMouseEnter: () => void warmApi(),
    onFocus: () => void warmApi(),
    onTouchStart: () => void warmApi(),
  };
}
