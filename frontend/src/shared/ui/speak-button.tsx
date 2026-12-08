"use client";

import { useState } from "react";
import { LoaderCircle, Snail, Volume2, VolumeX } from "lucide-react";

import { cn } from "@/shared/lib/cn";
import { canSpeak, playSpeech, type SpeechOptions } from "@/shared/lib/speech";

type Status = "idle" | "loading" | "playing" | "error";

/**
 * Кнопка «послушать»: казахская фраза голосом из профиля или заданным.
 * slow — кнопка 🐢 (0.75×). Тап-зона 44 px.
 */
export function SpeakButton({
  text,
  voice,
  slow = false,
  label,
  tone = "plain",
  className,
}: {
  text: string;
  voice?: SpeechOptions["voice"];
  slow?: boolean;
  label?: string;
  /** plain — без фона, soft — мятный круг, solid — тёмный круг. */
  tone?: "plain" | "soft" | "solid";
  className?: string;
}) {
  const [status, setStatus] = useState<Status>("idle");
  const name = label ?? (slow ? `Медленно: ${text}` : `Послушать: ${text}`);

  const play = async () => {
    setStatus("loading");
    try {
      await playSpeech(text, { voice, rate: slow ? 0.75 : undefined }, () =>
        setStatus("playing"),
      );
      setStatus("idle");
    } catch {
      setStatus("error");
    }
  };

  // Короткое слово не озвучиваем — кнопки просто нет.
  if (!canSpeak(text)) return null;

  const Icon =
    status === "loading"
      ? LoaderCircle
      : status === "error"
        ? VolumeX
        : slow
          ? Snail
          : Volume2;

  return (
    <button
      type="button"
      onClick={play}
      disabled={status === "loading"}
      aria-label={status === "error" ? "Озвучка недоступна, попробовать снова" : name}
      title={status === "error" ? "Озвучка недоступна" : undefined}
      className={cn(
        "flex size-11 shrink-0 items-center justify-center rounded-full text-primary transition-opacity",
        tone === "soft" && "bg-highlight-soft",
        tone === "solid" && "bg-primary text-primary-foreground",
        status === "playing" && "opacity-60",
        status === "error" && "text-accent-strong",
        className,
      )}
    >
      <Icon className={cn("size-5", status === "loading" && "animate-spin")} />
    </button>
  );
}
