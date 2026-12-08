"use client";

import { useEffect, useState } from "react";
import { CloudOff, LoaderCircle } from "lucide-react";

import { useServerStatus } from "@/shared/api";

/**
 * Плашка поверх экрана, пока сервер просыпается (холодный старт Render до
 * минуты) или пропал интернет. Сама исчезает, как только пришёл ответ.
 */
export function ServerWake() {
  const { status, since } = useServerStatus();
  const [now, setNow] = useState(() => Date.now());

  useEffect(() => {
    if (status !== "waking") return;
    const timer = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(timer);
  }, [status]);

  if (status === "ok") return null;

  const seconds = since ? Math.max(0, Math.round((now - since) / 1000) + 8) : 8;

  return (
    <div
      role="status"
      aria-live="polite"
      className="fixed inset-x-0 top-3 z-50 mx-auto flex w-[calc(100%-24px)] max-w-phone items-center gap-3 rounded-tile bg-primary px-4 py-3 text-primary-foreground shadow-float animate-pop-in"
    >
      {status === "offline" ? (
        <>
          <CloudOff className="size-5 shrink-0" />
          <div>
            <p className="text-body font-bold">Нет интернета</p>
            <p className="text-caption opacity-80">Ответы не потеряются — продолжим, когда сеть вернётся.</p>
          </div>
        </>
      ) : (
        <>
          <LoaderCircle className="size-5 shrink-0 animate-spin" />
          <div className="flex-1">
            <p className="text-body font-bold">Сервер просыпается</p>
            <p className="text-caption opacity-80">
              Прошло {seconds} с · обычно до 60 с. Дальше всё будет быстро.
            </p>
          </div>
        </>
      )}
    </div>
  );
}
