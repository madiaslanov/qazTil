"use client";

import { useState } from "react";
import { LoaderCircle, Volume2, VolumeX } from "lucide-react";

import { cn } from "@/shared/lib/cn";
import { playSpeech } from "@/shared/lib/speech";

type Status = "idle" | "loading" | "playing" | "error";

/** Кнопка «послушать»: казахская фраза голосом из профиля или заданным. */
export function SpeakButton({
  text,
  voice,
  label = "Послушать",
  className,
}: {
  text: string;
  /** Явный голос — для прослушивания в настройках. */
  voice?: string;
  label?: string;
  className?: string;
}) {
  const [status, setStatus] = useState<Status>("idle");

  const play = async () => {
    setStatus("loading");
    try {
      await playSpeech(text, voice, () => setStatus("playing"));
      setStatus("idle");
    } catch {
      setStatus("error");
    }
  };

  const Icon =
    status === "loading" ? LoaderCircle : status === "error" ? VolumeX : Volume2;

  return (
    <button
      type="button"
      onClick={play}
      disabled={status === "loading"}
      aria-label={status === "error" ? "Озвучка недоступна, попробовать снова" : label}
      title={status === "error" ? "Озвучка недоступна" : label}
      className={cn(
        "flex size-9 shrink-0 items-center justify-center rounded-full text-primary transition-opacity",
        status === "playing" && "opacity-60",
        className,
      )}
    >
      <Icon className={cn("size-5.25", status === "loading" && "animate-spin")} />
    </button>
  );
}
