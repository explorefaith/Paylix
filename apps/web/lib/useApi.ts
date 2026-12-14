"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { ApiError, api } from "./api";

// A tiny stale-while-revalidate cache, keyed by request path. Switching between
// dashboard sections then shows the last answer immediately and refreshes it in
// the background, instead of flashing a skeleton and refetching everything.
const CACHE_STALE_MS = 15_000;
const cache = new Map<string, { data: unknown; at: number }>();

/** Clear the cache. Used after a sign-out so another account never sees it. */
export function clearApiCache() {
  cache.clear();
}

/**
 * Seed the cache with an answer the caller already has.
 *
 * Login and register return the signed-in account, and the dashboard's first
 * act used to be asking for that same account again over the network. Seeding
 * it here means the dashboard paints immediately and only refreshes in the
 * background, which is the difference between instant and a second wait.
 */
export function seedApiCache<T>(path: string, data: T) {
  cache.set(path, { data, at: Date.now() });
}

/** Warm the cache for a path without showing anything. Used to prefetch the
    dashboard's first section while the visitor is still on the auth form. */
export function prefetchApi(path: string) {
  const fresh = cache.get(path);
  if (fresh && Date.now() - fresh.at < CACHE_STALE_MS) return;
  void api(path)
    .then((data) => cache.set(path, { data, at: Date.now() }))
    .catch(() => undefined);
}

type Settled<T> = { path: string; data: T | null; error: string; errorStatus: number };

export type ApiState<T> = {
  data: T | null;
  error: string;
  errorStatus: number;
  loading: boolean;
  reload: () => void;
  setError: (message: string) => void;
};

export function useApi<T>(path: string, fallbackError: string): ApiState<T> {
  const [settled, setSettled] = useState<Settled<T>>({
    path: "",
    data: null,
    error: "",
    errorStatus: 0,
  });
  const [revision, setRevision] = useState(0);
  const controllerRef = useRef<AbortController | null>(null);

  // What this path already knows: the settled answer after a request, or the
  // cached one from earlier. It is derived during render, so the effect never has
  // to set state just to show what is already available.
  const cached = path ? (cache.get(path)?.data as T | undefined) : undefined;
  const state: Settled<T> =
    settled.path === path
      ? settled
      : { path, data: cached ?? null, error: "", errorStatus: 0 };
  const data = state.data;
  const error = state.error;
  const errorStatus = state.errorStatus;
  const loading = Boolean(path) && data === null && error === "";

  useEffect(() => {
    if (!path) return;
    const fresh = cache.get(path);
    if (fresh && Date.now() - fresh.at < CACHE_STALE_MS && revision === 0) {
      // The cached answer is recent enough to show as-is.
      return;
    }

    const controller = new AbortController();
    controllerRef.current?.abort();
    controllerRef.current = controller;
    let attempt = 0;

    const run = async (): Promise<void> => {
      try {
        const result = await api<T>(path, { signal: controller.signal });
        cache.set(path, { data: result, at: Date.now() });
        setSettled({ path, data: result, error: "", errorStatus: 0 });
      } catch (cause) {
        if (controller.signal.aborted) return;
        // A cold start is worth retrying twice; the message says it is starting up.
        if (cause instanceof ApiError && cause.retryable && attempt < 2) {
          attempt += 1;
          window.setTimeout(run, 900 * attempt);
          return;
        }
        // Keep whatever we already have on screen when a refresh fails.
        const previous = cache.get(path)?.data as T | undefined;
        setSettled({
          path,
          data: previous ?? null,
          error: cause instanceof Error ? cause.message : fallbackError,
          errorStatus: cause instanceof ApiError ? cause.status : 0,
        });
      }
    };
    void run();

    return () => controller.abort();
  }, [fallbackError, path, revision]);

  const reload = useCallback(() => {
    if (path) cache.delete(path);
    setRevision((value) => value + 1);
  }, [path]);

  const setError = useCallback(
    (message: string) => {
      // Clearing or setting the message must not throw away what is already on
      // screen: a panel that calls setError("") before a mutation would blank
      // itself to a skeleton and never refetch.
      setSettled((previous) =>
        previous.path === path
          ? { ...previous, error: message, errorStatus: 0 }
          : { path, data: null, error: message, errorStatus: 0 },
      );
    },
    [path],
  );

  return { data, error, errorStatus, loading, reload, setError };
}