"use client";

import { useCallback, useEffect, useState } from "react";
import { api } from "./api";

export function useApi<T>(path: string, fallbackError: string) {
  const [data, setData] = useState<T | null>(null);
  const [error, setError] = useState("");
  const [revision, setRevision] = useState(0);

  useEffect(() => {
    let active = true;
    api<T>(path)
      .then((result) => {
        if (!active) return;
        setData(result);
        setError("");
      })
      .catch((cause) => {
        if (active) setError(cause instanceof Error ? cause.message : fallbackError);
      });
    return () => {
      active = false;
    };
  }, [fallbackError, path, revision]);

  const reload = useCallback(() => setRevision((value) => value + 1), []);

  return { data, error, setError, reload };
}
