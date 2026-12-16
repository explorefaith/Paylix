"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { ApiError, api } from "./api";




const CACHE_STALE_MS = 15_000;
const cache = new Map<string, { data: unknown; at: number }>();


export function clearApiCache() {
  cache.clear();
}


export function seedApiCache<T>(path: string, data: T) {
  cache.set(path, { data, at: Date.now() });
}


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
        
        if (cause instanceof ApiError && cause.retryable && attempt < 2) {
          attempt += 1;
          window.setTimeout(run, 900 * attempt);
          return;
        }
        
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