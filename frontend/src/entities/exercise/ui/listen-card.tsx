"use client";

import { useEffect, useState } from "react";
import { Eye, EyeOff, Snail, Volume2, LoaderCircle, VolumeX } from "lucide-react";

import { cn } from "@/shared/lib/cn";
import { playSpeech } from "@/shared/lib/speech";

type Status = "idle" | "loading" | "playing" | "error";

/** Декоративная «волна»: высоты столбиков стабильны для одной фразы. */
const BARS = [10, 18, 26, 14, 30, 22, 12, 28, 20, 16, 24, 10, 18, 26, 12, 8];

/**
 * Карточка «на слух»: большая кнопка проигрывания, 🐢 0.75× и «Показать
 * текст». Автоплей — по настройке профиля, один раз на упражнение.
 */
export function ListenCard({
  text,
  autoplay,
  voiceName,
}: {
  text: string;
  autoplay: boolean;
  voiceName?: string;
}) {
  const [status, setStatus] = useState<Status>("idle");
  const [plays, setPlays] = useState(0);
  const [shown, setShown] = useState(false);

  const play = async (slow: boolean) => {
    setStatus("loading");
    try {
      await playSpeech(text, { rate: slow ? 0.75 : undefined }, () => {
        setStatus("playing");
        setPlays((value) => value + 1);
      });
      setStatus("idle");
    } catch {
      setStatus("error");
    }
  };

  useEffect(() => {
    if (!autoplay) return;
    let alive = true;
    // Автоплей может запретить браузер до первого касания — тогда просто ждём кнопку.
    playSpeech(text, {}, () => {
      if (!alive) return;
      setStatus("playing");
      setPlays((value) => value + 1);
    })
      .then(() => alive && setStatus("idle"))
      .catch(() => {});
    return () => {
      alive = false;
    };
  }, [text, autoplay]);

  const Icon =
    status === "loading" ? LoaderCircle : status === "error" ? VolumeX : Volume2;

  return (
    <div className="flex flex-col gap-3.5 rounded-card bg-surface p-4.5 shadow-float">
      <div className="flex items-center gap-3.5">
        <button
          type="button"
          onClick={() => play(false)}
          aria-label="Прослушать фразу"
          className="flex size-18 shrink-0 items-center justify-center rounded-full bg-primary text-primary-foreground shadow-button"
        >
          <Icon className={cn("size-7.5", status === "loading" && "animate-spin")} />
        </button>
        <div aria-hidden className="flex h-8 flex-1 items-center gap-0.75">
          {BARS.map((height, i) => (
            <span
              key={i}
              style={{ height }}
              className={cn(
                "w-1 rounded-full transition-colors",
                status === "playing" ? "animate-pulse bg-primary" : i < 9 ? "bg-primary" : "bg-highlight-strong",
              )}
            />
          ))}
        </div>
        <button
          type="button"
          onClick={() => play(true)}
          aria-label="Медленнее, 0.75×"
          className="flex size-13 shrink-0 flex-col items-center justify-center gap-px rounded-control bg-highlight-soft text-micro font-extrabold text-primary"
        >
          <Snail className="size-5" />
          0.75×
        </button>
      </div>

      <div className="flex items-center justify-between border-t border-line pt-3">
        <span className="text-caption text-muted">
          {status === "error"
            ? "Озвучка недоступна — можно открыть текст"
            : `${voiceName ? `Голос: ${voiceName} · ` : ""}сыграно ${plays} ${plays === 1 ? "раз" : plays >= 2 && plays <= 4 ? "раза" : "раз"}`}
        </span>
        <button
          type="button"
          onClick={() => setShown((value) => !value)}
          aria-expanded={shown}
          className="flex h-11 items-center gap-1.5 text-caption font-bold text-primary"
        >
          {shown ? <EyeOff className="size-4" /> : <Eye className="size-4" />}
          {shown ? "Скрыть текст" : "Показать текст"}
        </button>
      </div>
      {shown && (
        <p lang="kk" className="text-lead text-heading">
          {text}
        </p>
      )}
    </div>
  );
}
