"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { Lightbulb } from "lucide-react";

import type { Exercise, MatchExercise } from "@/entities/exercise";
import { profileQueries } from "@/entities/learner";
import type { Lesson } from "@/entities/lesson";
import { cn } from "@/shared/lib/cn";
import { Button, Eyebrow, FieldHint, Input, StateNote } from "@/shared/ui";

import {
  useLessonSession,
  type LessonMistake,
  type LessonSummary,
} from "../model/use-lesson-session";
import { AnswerFeedback } from "./answer-feedback";
import { AnswerTile } from "./answer-tile";
import { DialogueChat, DialogueHelp } from "./dialogue-chat";
import { LessonHeader } from "./lesson-header";
import { ListenCard } from "./listen-card";
import { LivesOut } from "./lives-out";
import { MatchBoard } from "./match-board";
import { PhraseBuilder } from "./phrase-builder";

const voiceNames = { amira: "Амира", madi: "Мади" } as const;

function headingOf(step: Exercise) {
  switch (step.kind) {
    case "choice":
      return { eyebrow: "Выбери перевод", title: `Как сказать «${step.prompt}»?` };
    case "translate":
      return { eyebrow: "Переведи на казахский", title: `«${step.prompt}»` };
    case "dialogue":
      return { eyebrow: "Твоя цель", title: step.goal };
    case "assemble":
      return {
        eyebrow: "Собери фразу",
        // Старый сид пишет «Соберите: «…»» — оставляем только саму фразу.
        title: step.prompt.replace(/^Соберите:\s*/, ""),
      };
    case "match":
      return { eyebrow: "Найди пару", title: "Соедини фразу с переводом" };
    case "listen_choice":
      return { eyebrow: "Послушай и выбери перевод", title: "Что прозвучало?" };
    case "listen_assemble":
      return { eyebrow: "Послушай и собери", title: "Собери фразу на слух" };
  }
}

/** Казахская фраза для 🔊 в разборе: у «на слух» это сама аудиофраза. */
function speakOf(step: Exercise, expected: string): string | null {
  switch (step.kind) {
    case "listen_choice":
    case "listen_assemble":
      return step.audio;
    case "choice":
    case "assemble":
    case "dialogue":
      return expected.split(" / ")[0];
    default:
      return null;
  }
}

type Draft = {
  key: string;
  tiles: string[];
  pairs: [string, string][];
  text: string;
};

/** Экран прохождения урока: прогресс, задание, ответ и его разбор. */
export function LessonSession({
  lesson,
  onFinished,
  onResume,
}: {
  lesson: Lesson;
  onFinished: (summary: LessonSummary) => void;
  /** Жизнь вернулась, ученик жмёт «Продолжить»: страница откроет урок заново. */
  onResume: () => void;
}) {
  const session = useLessonSession(lesson);
  const profile = useQuery(profileQueries.current());
  const autoplay = profile.data?.autoplay ?? false;
  const { status, summary } = session;

  // Черновик ответа живёт, пока не сменился шаг или попытка.
  const stepKey = `${session.index}-${session.attempt}`;
  const [stored, setStored] = useState<Draft>({ key: "", tiles: [], pairs: [], text: "" });
  const draft: Draft =
    stored.key === stepKey ? stored : { key: stepKey, tiles: [], pairs: [], text: "" };
  const patch = (update: (current: Draft) => Partial<Draft>) =>
    setStored((previous) => {
      const base =
        previous.key === stepKey ? previous : { key: stepKey, tiles: [], pairs: [], text: "" };
      return { ...base, ...update(base) };
    });

  useEffect(() => {
    if (status === "finished") onFinished(summary);
  }, [onFinished, summary, status]);

  if (status === "failed") {
    return <LivesOut onResume={onResume} />;
  }

  const { step } = session;
  if (!step) {
    return (
      <StateNote
        text="В этом уроке пока нет упражнений"
        action={
          <Button asChild size="md" variant="secondary" className="w-auto">
            <Link href="/learn">Вернуться к пути</Link>
          </Button>
        }
      />
    );
  }

  const heading = headingOf(step);
  const locked = session.checked || session.checking;
  const removedOption = session.hint?.remove_option_id;

  /** Что ученик ответил — для разбора ошибок в итоге урока. */
  function mistakeOf(yours: string): Omit<LessonMistake, "expected"> {
    return {
      exerciseId: step!.id,
      task: heading.title,
      yours,
      speak: step!.kind === "listen_choice" || step!.kind === "listen_assemble" ? step!.audio : null,
    };
  }

  function tileText(ids: string[]) {
    if (!step || !("tiles" in step)) return "";
    const byId = new Map(step.tiles.map((tile) => [tile.id, tile.text]));
    return ids.map((id) => byId.get(id) ?? "").join(" ");
  }

  function check() {
    if (!step) return;
    switch (step.kind) {
      case "choice":
      case "listen_choice": {
        if (session.selected === null) return;
        const option = step.options[session.selected];
        session.submit(
          { kind: step.kind, option_id: option.id, answer: option.text },
          mistakeOf(option.text),
        );
        return;
      }
      case "dialogue":
      case "assemble":
      case "listen_assemble":
        session.submit({ kind: step.kind, tile_ids: draft.tiles }, mistakeOf(tileText(draft.tiles)));
        return;
      case "translate":
        session.submit({ kind: "translate", answer: draft.text.trim() }, mistakeOf(draft.text.trim()));
        return;
      case "match":
        session.submit({ kind: "match", pairs: draft.pairs }, mistakeOf("пары собраны неверно"));
        return;
    }
  }

  async function takeHint() {
    const hint = await session.requestHint();
    if (!hint) return;
    if (hint.first_tile_id) {
      const first = hint.first_tile_id;
      patch((current) => ({ tiles: [first, ...current.tiles.filter((id) => id !== first)] }));
    }
    if (hint.first_letter && !draft.text) {
      patch(() => ({ text: hint.first_letter ?? "" }));
    }
    if (hint.remove_option_id && step && "options" in step) {
      const removed = step.options.findIndex((option) => option.id === hint.remove_option_id);
      if (removed === session.selected) session.select(null);
    }
  }

  const ready =
    step.kind === "choice" || step.kind === "listen_choice"
      ? session.selected !== null
      : step.kind === "translate"
        ? draft.text.trim() !== ""
        : step.kind === "match"
          ? draft.pairs.length === step.pairs_left.length
          : draft.tiles.length > 0;

  const hasHint = step.kind !== "match" && !(step.kind === "dialogue" && step.help);
  const failedNow = session.result?.lesson_failed ?? false;
  const voice = profile.data?.voice;

  return (
    <div className="relative flex min-h-0 flex-1 flex-col">
      <LessonHeader
        index={session.index}
        total={session.total}
        marks={session.marks}
        lives={session.lives}
        maxLives={session.maxLives}
      />

      <div className="relative flex min-h-0 flex-1 flex-col">
        <div
          className={cn(
            "flex flex-1 flex-col gap-6 overflow-y-auto px-gutter pt-7 pb-6 transition-opacity",
            session.checked && "opacity-68",
          )}
        >
          <div className="flex flex-col gap-2">
            <Eyebrow>{heading.eyebrow}</Eyebrow>
            <h1 className="text-h2 text-heading">{heading.title}</h1>
          </div>

          {(step.kind === "listen_choice" || step.kind === "listen_assemble") && (
            <ListenCard
              key={step.id}
              text={step.audio}
              autoplay={autoplay}
              voiceName={voice ? voiceNames[voice] : undefined}
            />
          )}

          {step.kind === "dialogue" && (
            <>
              <DialogueChat turns={session.turns} step={step} autoplay={autoplay} />
              {step.help && <DialogueHelp key={step.id} text={step.help} />}
            </>
          )}

          {(step.kind === "choice" || step.kind === "listen_choice") && (
            <div className="flex flex-col gap-3">
              {step.options.map((option, index) => (
                <AnswerTile
                  key={`${step.id}-${option.id}`}
                  index={index}
                  option={option.text}
                  // У обычного выбора варианты казахские — их можно послушать.
                  speak={step.kind === "choice"}
                  removed={option.id === removedOption}
                  selected={session.selected}
                  correctIndex={session.correctIndex}
                  disabled={locked}
                  onSelect={session.select}
                />
              ))}
            </div>
          )}

          {step.kind === "translate" && (
            <form
              onSubmit={(event) => {
                event.preventDefault();
                if (ready && !locked) check();
              }}
            >
              <Input
                key={stepKey}
                lang="kk"
                value={draft.text}
                onChange={(event) => patch(() => ({ text: event.target.value }))}
                placeholder="Напиши по-казахски"
                autoComplete="off"
                autoCapitalize="off"
                spellCheck={false}
                disabled={locked}
                aria-label="Перевод"
              />
            </form>
          )}

          {(step.kind === "assemble" || step.kind === "dialogue" || step.kind === "listen_assemble") && (
            <PhraseBuilder
              exercise={step}
              value={draft.tiles}
              disabled={locked}
              onChange={(update) => patch((current) => ({ tiles: update(current.tiles) }))}
            />
          )}

          {step.kind === "match" && (
            <MatchBoard
              key={stepKey}
              exercise={step as MatchExercise}
              pairs={draft.pairs}
              disabled={locked}
              onChange={(pairs) => patch(() => ({ pairs }))}
            />
          )}

          {session.hint && (
            <p className="text-caption text-near-strong">
              Подсказка открыта: верный ответ даст половину XP.
            </p>
          )}
          {session.error && <FieldHint tone="error">{session.error}</FieldHint>}
        </div>

        {session.checked && (
          <div aria-hidden className="absolute inset-0 bg-scrim animate-fade-in" />
        )}
      </div>

      <footer className="flex shrink-0 gap-2.5 bg-surface px-gutter pt-4 pb-7">
        {hasHint && (
          <button
            type="button"
            onClick={takeHint}
            disabled={locked || session.hint !== null || session.hintLoading}
            aria-label="Подсказка (половина XP)"
            className="flex size-control shrink-0 items-center justify-center rounded-control border border-line bg-surface text-primary disabled:opacity-40"
          >
            <Lightbulb className="size-5.5" />
          </button>
        )}
        <Button onClick={check} disabled={!ready || locked} className="flex-1">
          {session.checking
            ? "Проверяем…"
            : step.kind === "match" && !ready
              ? "Соедини все пары"
              : "Проверить"}
        </Button>
      </footer>

      {session.result && (
        <AnswerFeedback
          verdict={session.result.verdict ?? (session.result.correct ? "correct" : "wrong")}
          answer={session.result.expected}
          diff={session.result.diff ?? []}
          speak={speakOf(step, session.result.expected)}
          byWords={step.kind !== "translate"}
          isLast={session.isLast && !failedNow}
          canRetry={!failedNow}
          onNext={session.next}
          onRetry={session.retry}
        />
      )}
    </div>
  );
}
