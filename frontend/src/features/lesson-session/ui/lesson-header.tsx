"use client";

import { useState } from "react";
import Link from "next/link";
import { Heart, X } from "lucide-react";

import { cn } from "@/shared/lib/cn";
import { BottomSheet, Button } from "@/shared/ui";

import type { StepMark } from "../model/use-lesson-session";

/**
 * Шапка урока: выход с подтверждением, сегменты прогресса (сегмент —
 * упражнение, ошибка — коралловая точка, «почти» — жёлтая), счётчик и жизни.
 */
export function LessonHeader({
  index,
  total,
  marks,
  lives,
  maxLives,
}: {
  index: number;
  total: number;
  marks: StepMark[];
  lives: number;
  maxLives: number;
}) {
  const [confirm, setConfirm] = useState(false);

  return (
    <header className="flex h-18 shrink-0 items-center gap-2.5 bg-surface pr-4 pl-2">
      <button
        type="button"
        onClick={() => setConfirm(true)}
        aria-label="Выйти из урока"
        className="flex size-11 shrink-0 items-center justify-center rounded-full text-foreground"
      >
        <X className="size-5.5" />
      </button>

      <div
        role="progressbar"
        aria-label={`Упражнение ${Math.min(index + 1, total)} из ${total}`}
        aria-valuemin={0}
        aria-valuemax={total}
        aria-valuenow={index}
        className="flex flex-1 gap-1"
      >
        {Array.from({ length: total }, (_, i) => (
          <span
            key={i}
            className={cn(
              "relative h-2 flex-1 rounded-full",
              i < index ? "bg-primary" : i === index ? "bg-highlight" : "bg-line",
            )}
          >
            {(marks[i] === "wrong" || marks[i] === "near") && (
              <span
                aria-hidden
                className={cn(
                  "absolute -top-0.75 -right-px size-1.75 rounded-full ring-2 ring-surface",
                  marks[i] === "wrong" ? "bg-danger" : "bg-near",
                )}
              />
            )}
          </span>
        ))}
      </div>

      <span className="text-caption font-extrabold text-muted tabular-nums">
        {Math.min(index + 1, total)}/{total}
      </span>
      <b
        className="ml-1.5 flex items-center gap-1 text-body font-extrabold text-foreground tabular-nums"
        aria-label={`Жизни: ${lives} из ${maxLives}`}
      >
        <Heart className="size-5 fill-lives text-lives" />
        {lives}
      </b>

      <BottomSheet open={confirm} onOpenChange={setConfirm} title="Выйти из урока?">
        <div className="flex flex-col gap-1.5">
          <h2 className="text-title text-heading">Выйти из урока?</h2>
          <p className="text-body-sm text-muted">
            Ответы сохранены — потом продолжишь с этого же упражнения.
          </p>
        </div>
        <div className="flex flex-col gap-2">
          <Button onClick={() => setConfirm(false)}>Остаться</Button>
          <Button asChild variant="ghost" size="sm">
            <Link href="/learn">Выйти</Link>
          </Button>
        </div>
      </BottomSheet>
    </header>
  );
}
