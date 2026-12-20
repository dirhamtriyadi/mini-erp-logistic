"use client";
import { useEffect } from "react";

// Only one scheduled request runs at a time. Hidden tabs have no polling timer;
// returning to the tab refreshes immediately. Unmount cancels future work.
export function useVisiblePolling(
  refresh: () => Promise<void>,
  enabled: boolean,
  interval: number,
) {
  useEffect(() => {
    if (!enabled) return;
    let stopped = false;
    let running = false;
    let timer: ReturnType<typeof setTimeout> | undefined;
    const run = async () => {
      if (stopped || running || document.visibilityState !== "visible") return;
      running = true;
      try {
        await refresh();
      } finally {
        running = false;
        if (!stopped && document.visibilityState === "visible") {
          timer = setTimeout(() => void run(), interval);
        }
      }
    };
    const visibility = () => {
      clearTimeout(timer);
      if (document.visibilityState === "visible") void run();
    };
    timer = setTimeout(() => void run(), 250);
    document.addEventListener("visibilitychange", visibility);
    return () => {
      stopped = true;
      clearTimeout(timer);
      document.removeEventListener("visibilitychange", visibility);
    };
  }, [enabled, interval, refresh]);
}
