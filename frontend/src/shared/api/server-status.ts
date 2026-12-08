import { useSyncExternalStore } from "react";

import { API_URL } from "@/shared/config/env";

/**
 * Бесплатный Render засыпает: первый запрос идёт до минуты. Запрос, который
 * висит дольше WAKE_AFTER_MS, переводит статус в waking, и экран честно
 * говорит «сервер просыпается» вместо вечной загрузки.
 */
export type ServerStatus = "ok" | "waking" | "offline";

export const WAKE_AFTER_MS = 8_000;

let status: ServerStatus = "ok";
let wakingSince: number | null = null;
const listeners = new Set<() => void>();

function set(next: ServerStatus) {
  if (next === status) return;
  status = next;
  wakingSince = next === "waking" ? Date.now() : null;
  listeners.forEach((listener) => listener());
}

let pending = 0;
let timer: ReturnType<typeof setTimeout> | null = null;

/** Вызывается клиентом API вокруг каждого запроса. */
export function trackRequest<T>(promise: Promise<T>): Promise<T> {
  pending++;
  timer ??= setTimeout(() => {
    if (pending > 0) set(typeof navigator !== "undefined" && !navigator.onLine ? "offline" : "waking");
  }, WAKE_AFTER_MS);
  return promise.then(
    (value) => {
      done(true);
      return value;
    },
    (error) => {
      done(false);
      throw error;
    },
  );
}

function done(answered: boolean) {
  pending = Math.max(0, pending - 1);
  if (answered) set("ok");
  if (pending === 0 && timer) {
    clearTimeout(timer);
    timer = null;
  }
}

if (typeof window !== "undefined") {
  window.addEventListener("offline", () => set("offline"));
  window.addEventListener("online", () => set(pending > 0 ? "waking" : "ok"));
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

export function useServerStatus() {
  const current = useSyncExternalStore(subscribe, () => status, () => "ok" as const);
  return { status: current, since: wakingSince };
}

/** Разбудить сервер заранее — с экрана приветствия, пока ученик читает. */
export function pingServer() {
  void fetch(`${API_URL.replace(/\/api\/v1$/, "")}/health`, { cache: "no-store" }).catch(() => {});
}
