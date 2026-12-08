"use client";

import { Check, X } from "lucide-react";

import type { DiffPart, Verdict } from "../model/types";
import { cn } from "@/shared/lib/cn";
import { capitalize } from "@/shared/lib/text";
import { Button, SpeakButton } from "@/shared/ui";

const copy = {
  correct: {
    title: "Дұрыс! Верно",
    text: "Фраза звучит естественно — так держать.",
    note: "Правильный ответ",
  },
  near: {
    title: "Дерлік! Почти верно",
    text: "Засчитано — жизнь цела. Посмотри, что отличалось.",
    note: "Правильно",
  },
  wrong: {
    title: "Пока не то",
    text: "Сравни с правильным вариантом и попробуй ещё раз.",
    note: "Правильно",
  },
} as const;

const surface: Record<Verdict, string> = {
  correct: "bg-success-surface shadow-success",
  near: "bg-near-surface shadow-near",
  wrong: "bg-danger-surface shadow-danger",
};

const badge: Record<Verdict, string> = {
  correct: "bg-success text-white",
  near: "bg-near text-heading",
  wrong: "bg-danger text-white",
};

/** Ответ ученика: лишнее зачёркнуто. Пробел между словами, если сравнивали слова. */
function Yours({ diff, words }: { diff: DiffPart[]; words: boolean }) {
  const parts = diff.filter((part) => part.op !== "missing");
  return (
    <p lang="kk" className="text-lead text-foreground">
      {parts.map((part, i) => (
        <span key={i}>
          {i > 0 && words && " "}
          {part.op === "extra" ? (
            <s className="rounded-sm bg-danger-soft px-0.5 text-accent-strong">{part.text}</s>
          ) : (
            part.text
          )}
        </span>
      ))}
    </p>
  );
}

/** Верный ответ: то, чего не хватало, выделено. */
function Expected({ diff, words }: { diff: DiffPart[]; words: boolean }) {
  const parts = diff.filter((part) => part.op !== "extra");
  return (
    <p lang="kk" className="text-lead font-semibold text-primary">
      {parts.map((part, i) => (
        <span key={i}>
          {i > 0 && words && " "}
          {part.op === "missing" ? (
            <span className="rounded-sm bg-success-soft px-0.5 font-extrabold text-success-strong">
              {part.text}
            </span>
          ) : (
            part.text
          )}
        </span>
      ))}
    </p>
  );
}

/** Панель разбора снизу: «верно» мятная, «почти» жёлтая, «ошибка» коралловая. */
export function AnswerFeedback({
  verdict,
  answer,
  diff,
  speak,
  byWords,
  isLast,
  finishLabel = "Завершить урок",
  canRetry = true,
  onNext,
  onRetry,
}: {
  verdict: Verdict;
  /** Правильный вариант ответа. */
  answer: string;
  diff: DiffPart[];
  /** Казахская фраза для 🔊 и 🐢; null — озвучивать нечего (пары, перевод). */
  speak: string | null;
  /** Плитки сравниваются по словам, введённый текст — по буквам. */
  byWords: boolean;
  isLast: boolean;
  /** Подпись последней кнопки: урок или повторение. */
  finishLabel?: string;
  /** Повтор недоступен, когда на этом ответе кончились жизни. */
  canRetry?: boolean;
  onNext: () => void;
  onRetry: () => void;
}) {
  const text = copy[verdict];
  const Icon = verdict === "wrong" ? X : Check;
  const showDiff = verdict !== "correct" && diff.length > 0;

  return (
    <section
      role="status"
      aria-live="polite"
      className={cn(
        "absolute inset-x-0 bottom-0 z-10 flex flex-col gap-4 rounded-t-sheet px-gutter pt-3 pb-7 animate-sheet-in",
        surface[verdict],
      )}
    >
      <div aria-hidden className="flex justify-center">
        <span
          className={cn(
            "h-1.25 w-11 rounded-full opacity-45",
            verdict === "correct" ? "bg-success" : verdict === "near" ? "bg-near" : "bg-danger",
          )}
        />
      </div>

      <div className="flex items-center gap-3.5">
        <span
          className={cn(
            "flex size-13.5 shrink-0 items-center justify-center rounded-full",
            badge[verdict],
          )}
        >
          {verdict === "near" ? (
            <span className="text-title font-black" aria-hidden>
              ≈
            </span>
          ) : (
            <Icon className="size-6.25" />
          )}
        </span>
        <div className="flex flex-col gap-1">
          <p className="text-title text-heading">{text.title}</p>
          <p
            className={cn(
              "text-caption",
              verdict === "near" ? "font-semibold text-near-strong" : "text-muted",
            )}
          >
            {text.text}
          </p>
        </div>
      </div>

      <div className="flex flex-col gap-3 rounded-control bg-surface/75 px-3.75 py-3.25">
        {showDiff && (
          <div className="flex flex-col gap-0.75">
            <p className="text-nano font-extrabold text-muted uppercase">Твой ответ</p>
            <Yours diff={diff} words={byWords} />
          </div>
        )}
        <div className="flex items-center justify-between gap-3">
          <div className="flex flex-col gap-0.75">
            <p
              className={cn(
                "text-nano font-extrabold uppercase",
                verdict === "correct"
                  ? "text-success-strong"
                  : verdict === "near"
                    ? "text-near-strong"
                    : "text-accent-strong",
              )}
            >
              {text.note}
            </p>
            {showDiff ? (
              <Expected diff={diff} words={byWords} />
            ) : (
              <p lang="kk" className="text-lead text-primary">
                {capitalize(answer)}
              </p>
            )}
          </div>
          {speak && (
            <div className="flex gap-1.5">
              <SpeakButton text={speak} tone="soft" className="bg-surface" />
              <SpeakButton text={speak} slow tone="soft" className="bg-surface" />
            </div>
          )}
        </div>
      </div>

      {verdict !== "wrong" ? (
        <Button onClick={onNext}>{isLast ? finishLabel : "Продолжить"}</Button>
      ) : !canRetry ? (
        <Button onClick={onNext}>Продолжить</Button>
      ) : (
        <>
          <Button onClick={onRetry}>Попробовать ещё раз</Button>
          <Button variant="ghost" size="sm" onClick={onNext} className="self-center text-primary">
            Дальше — вернусь в «Повторить»
          </Button>
        </>
      )}
    </section>
  );
}
