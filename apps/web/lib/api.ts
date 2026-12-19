export class ApiError extends Error {
  status: number;
  
  retryable: boolean;

  constructor(message: string, status: number, retryable = false) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.retryable = retryable;
  }
}

function csrfToken() {
  const match = document.cookie.match(/(?:^|; )swippay_csrf=([^;]*)/) || document.cookie.match(/(?:^|; )paylix_csrf=([^;]*)/);
  return match ? decodeURIComponent(match[1]) : "";
}

export async function api<T>(
  path: string,
  options: { method?: string; body?: unknown; signal?: AbortSignal } = {},
): Promise<T> {
  const method = options.method ?? "GET";
  const headers: Record<string, string> = {};
  if (options.body !== undefined) headers["Content-Type"] = "application/json";
  if (method !== "GET" && method !== "HEAD") {
    const token = csrfToken();
    if (token) headers["X-CSRF-Token"] = token;
  }

  let response: Response;
  try {
    response = await fetch(`/backend${path}`, {
      method,
      headers,
      body: options.body === undefined ? undefined : JSON.stringify(options.body),
      credentials: "same-origin",
      cache: "no-store",
      signal: options.signal,
    });
  } catch (cause) {
    if (cause instanceof DOMException && cause.name === "AbortError") throw cause;
    throw new ApiError("The network is unavailable. Check your connection and try again.", 0, true);
  }

  if (!response.ok) {
    let message = "";
    try {
      const data = (await response.json()) as { error?: string };
      if (data?.error) message = data.error;
    } catch {
      
    }
    const waking = response.status === 502 || response.status === 503 || response.status === 504;
    if (!message) {
      if (waking) {
        message = "The server is starting up. This can take up to a minute on the free plan.";
      } else if (response.status === 404) {
        message = "This feature is not available on the server yet. Try again later.";
      } else {
        message = "Something went wrong. Try again.";
      }
    }
    if (response.status === 401 && typeof window !== "undefined") {
      
      
      window.dispatchEvent(new CustomEvent("swippay:unauthorized"));
    }
    throw new ApiError(message, response.status, waking);
  }
  if (response.status === 204) return undefined as T;
  return (await response.json()) as T;
}