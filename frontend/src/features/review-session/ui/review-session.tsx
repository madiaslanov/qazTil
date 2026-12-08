"use client";

import { useState } from "react";
import Link from "next/link";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Heart, X } from "lucide-react";

import {
  AnswerFeedback,
  AnswerTile,
  ListenCard,
  MatchBoard,
  PhraseBuilder,
  type Exercise,
} from "@/entities/exercise";
import { profileApi, profileQueries } from "@/entities/learner";
import { reviewApi, reviewQueries, type ReviewCard, type ReviewResult } from "@/entities/review";
import { ApiError } from "@/shared/api";
import { cn } from "@/shared/lib/cn";
import { playAnswerSound } from "@/shared/lib/ui-sounds";
import { Button, Eyebrow, FieldHint, Input, SpeakButton, StateNote } from "@/shared/ui";

/** source = word: карточка слова, в prompt казахское слово, варианты — переводы. */
function titleOf(exercise: Exercise, source: ReviewCard["source"]) {
  switch (exercise.kind) {
    case "choice":
      return source === "word"
        ? { eyebrow: "Выбери перевод", title: exercise.prompt, kk: true }
        : { eyebrow: "Выбери перевод", title: `Как сказать «${exercise.prompt}»?`, kk: false };
    case "listen_choice":
      return { eyebrow: "Послушай и выбери перевод", title: "Что прозвучало?", kk: false };
    case "listen_assemble":
      return { eyebrow: "Послушай и собери", title: "Собери фразу на слух", kk: false };
    case "assemble":
      return { eyebrow: "Собери фразу", title: exercise.prompt.replace(/^Соберите:\s*/, ""), kk: false };
    case "dialogue":
      return { eyebrow: "Ответь собеседнику", title: exercise.goal, kk: false };
    case "match":
      return { eyebrow: "Найди пару", title: "Соедини фразу с переводом", kk: false };
    case "translate":
      return { eyebrow: "Переведи на казахский", title: `«${exercise.prompt}»`, kk: false };
  }
}

type Draft = { selected: number | null; tiles: string[]; pairs: [string, string][]; text: string };
const empty: Draft = { selected: null, tiles: [], pairs: [], text: "" };

/**
 * Сессия повторения: карточки из GET /review/due по одной. Без жизней и XP:
 * верный ответ двигает карточку в следующую коробку, ошибка — в первую.
 */
export function ReviewSession() {
  const queryClient = useQueryClient();
  const due = useQuery({ ...reviewQueries.due(10), staleTime: Infinity, gcTime: 0 });
  const profile = useQuery(profileQueries.current());
  const [index, setIndex] = useState(0);
  const [draft, setDraft] = useState<Draft>(empty);
  const [result, setResult] = useState<ReviewResult | null>(null);
  const [score, setScore] = useState({ correct: 0, total: 0 });

  const answer = useMutation({
    mutationFn: (body: Parameters<typeof reviewApi.answer>[0]) => reviewApi.answer(body),
    onSuccess: (response) => {
      setResult(response);
      setScore((s) => ({ correct: s.correct + (response.correct ? 1 : 0), total: s.total + 1 }));
      if (profile.data?.ui_sounds ?? true) playAnswerSound(response.verdict);
    },
  });

  const earn = useMutation({
    mutationFn: profileApi.earnLife,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: profileQueries.current().queryKey });
    },
  });

  if (due.isPending) return <StateNote text="Собираем карточки…" />;
  if (due.isError) return <StateNote text={due.error.message} />;

  const cards = due.data.cards;
  const card: ReviewCard | undefined = cards[index];

  if (cards.length === 0) {
    return (
      <Done text="Сейчас повторять нечего: карточки вернутся по расписанию." score={score} />
    );
  }

  if (!card) {
    const practice = result?.practice ?? due.data.practice;
    const lives = profile.data?.lives ?? 5;
    return (
      <Done
        text={`Верно ${score.correct} из ${score.total}. Карточки ушли в следующие коробки.`}
        score={score}
      >
        {lives < 5 && (
          <div className="flex w-full flex-col gap-2 rounded-tile bg-surface p-4">
            <p className="flex items-center gap-2 text-body font-bold text-heading">
              <Heart className="size-5 fill-lives text-lives" />
              Жизнь за практику: {practice.correct} из {practice.total}
            </p>
            <p className="text-caption text-muted">
              Нужно {practice.needed} верных из {practice.window} последних ответов.
            </p>
            <Button
              size="md"
              disabled={!practice.can_earn_life || earn.isPending || earn.isSuccess}
              onClick={() => earn.mutate()}
            >
              {earn.isSuccess ? "Жизнь вернулась" : "Вернуть жизнь"}
            </Button>
            {earn.error && (
              <FieldHint tone="error">
                {earn.error instanceof ApiError ? earn.error.message : "Не получилось"}
              </FieldHint>
            )}
          </div>
        )}
      </Done>
    );
  }

  const exercise = card.exercise;
  const heading = titleOf(exercise, card.source);
  const checked = result !== null;

  function submit() {
    const item_id = card!.item_id;
    switch (exercise.kind) {
      case "choice":
      case "listen_choice":
        if (draft.selected === null) return;
        answer.mutate({ item_id, option_id: exercise.options[draft.selected].id });
        return;
      case "assemble":
      case "listen_assemble":
      case "dialogue":
        answer.mutate({ item_id, tile_ids: draft.tiles });
        return;
      case "match":
        answer.mutate({ item_id, pairs: draft.pairs });
        return;
      case "translate":
        answer.mutate({ item_id, answer: draft.text.trim() });
    }
  }

  function next() {
    setResult(null);
    setDraft(empty);
    setIndex((value) => value + 1);
    void queryClient.invalidateQueries({ queryKey: ["review"] });
  }

  const ready =
    exercise.kind === "choice" || exercise.kind === "listen_choice"
      ? draft.selected !== null
      : exercise.kind === "match"
        ? draft.pairs.length === exercise.pairs_left.length
        : exercise.kind === "translate"
          ? draft.text.trim() !== ""
          : draft.tiles.length > 0;

  const correctIndex =
    checked && (exercise.kind === "choice" || exercise.kind === "listen_choice")
      ? exercise.options.findIndex((option) => option.text === result.expected)
      : -1;
  const speak: string | null =
    exercise.kind === "listen_choice" || exercise.kind === "listen_assemble"
      ? exercise.audio
      : exercise.kind === "match" || exercise.kind === "translate"
        ? null
        : heading.kk
          ? heading.title
          : (result?.expected.split(" / ")[0] ?? null);

  return (
    <div className="relative flex min-h-0 flex-1 flex-col">
      <header className="flex h-18 shrink-0 items-center gap-2.5 bg-surface pr-4 pl-2">
        <Link href="/review" aria-label="Закончить повторение" className="flex size-11 items-center justify-center">
          <X className="size-5.5" />
        </Link>
        <div className="flex flex-1 gap-1" role="progressbar" aria-valuenow={index} aria-valuemax={cards.length}>
          {cards.map((item, i) => (
            <span
              key={item.item_id}
              className={cn("h-2 flex-1 rounded-full", i < index ? "bg-primary" : i === index ? "bg-highlight" : "bg-line")}
            />
          ))}
        </div>
        <span className="text-caption font-extrabold text-muted tabular-nums">
          {index + 1}/{cards.length}
        </span>
      </header>

      <div className={cn("flex flex-1 flex-col gap-6 overflow-y-auto px-gutter pt-7 pb-6", checked && "opacity-68")}>
        <div className="flex flex-col gap-2">
          <Eyebrow>
            {heading.eyebrow} · {card.source === "word" ? "слово" : card.source === "near" ? "почти" : "ошибка из урока"}
          </Eyebrow>
          <div className="flex items-center gap-2">
            <h1 lang={heading.kk ? "kk" : undefined} className="text-h2 text-heading">
              {heading.title}
            </h1>
            {heading.kk && <SpeakButton text={heading.title} tone="soft" />}
          </div>
        </div>

        {(exercise.kind === "listen_choice" || exercise.kind === "listen_assemble") && (
          <ListenCard key={card.item_id} text={exercise.audio} autoplay={profile.data?.autoplay ?? false} />
        )}

        {exercise.kind === "dialogue" && (
          <div className="flex items-center gap-1 self-start rounded-card border border-line bg-surface px-4 py-3">
            <p lang="kk" className="text-lead">{exercise.prompt}</p>
            <SpeakButton text={exercise.prompt} className="-my-2" />
          </div>
        )}

        {(exercise.kind === "choice" || exercise.kind === "listen_choice") && (
          <div className="flex flex-col gap-3">
            {exercise.options.map((option, i) => (
              <AnswerTile
                key={`${card.item_id}-${option.id}`}
                index={i}
                option={option.text}
                speak={exercise.kind === "choice" && !heading.kk}
                selected={draft.selected}
                correctIndex={correctIndex >= 0 ? correctIndex : null}
                disabled={checked || answer.isPending}
                onSelect={(selected) => setDraft((d) => ({ ...d, selected }))}
              />
            ))}
          </div>
        )}

        {(exercise.kind === "assemble" || exercise.kind === "listen_assemble" || exercise.kind === "dialogue") && (
          <PhraseBuilder
            exercise={exercise}
            value={draft.tiles}
            disabled={checked || answer.isPending}
            onChange={(update) => setDraft((d) => ({ ...d, tiles: update(d.tiles) }))}
          />
        )}

        {exercise.kind === "match" && (
          <MatchBoard
            key={card.item_id}
            exercise={exercise}
            pairs={draft.pairs}
            disabled={checked || answer.isPending}
            onChange={(pairs) => setDraft((d) => ({ ...d, pairs }))}
          />
        )}

        {exercise.kind === "translate" && (
          <Input
            lang="kk"
            value={draft.text}
            onChange={(event) => setDraft((d) => ({ ...d, text: event.target.value }))}
            placeholder="Напиши по-казахски"
            disabled={checked}
            aria-label="Перевод"
          />
        )}

        {answer.error && (
          <FieldHint tone="error">
            {answer.error instanceof ApiError ? answer.error.message : "ответ не сохранился"}
          </FieldHint>
        )}
      </div>

      <footer className="shrink-0 bg-surface px-gutter pt-4 pb-7">
        <Button onClick={submit} disabled={!ready || checked || answer.isPending}>
          {answer.isPending ? "Проверяем…" : "Проверить"}
        </Button>
      </footer>

      {result && (
        <AnswerFeedback
          verdict={result.verdict}
          answer={result.expected}
          diff={result.diff ?? []}
          speak={speak}
          byWords={exercise.kind !== "translate"}
          isLast={index + 1 >= cards.length}
          finishLabel="Закончить повторение"
          canRetry={false}
          onNext={next}
          onRetry={next}
        />
      )}
    </div>
  );
}

function Done({
  text,
  score,
  children,
}: {
  text: string;
  score: { correct: number; total: number };
  children?: React.ReactNode;
}) {
  return (
    <div className="flex flex-1 flex-col items-center gap-6 px-gutter pt-20 pb-7">
      <div className="flex flex-col items-center gap-2 text-center">
        <h1 className="text-h1 font-black text-heading">
          {score.total > 0 ? "Повторение готово" : "Всё повторено"}
        </h1>
        <p className="max-w-73 text-body text-muted">{text}</p>
      </div>
      {children}
      <Button asChild className="mt-auto">
        <Link href="/learn">К пути</Link>
      </Button>
    </div>
  );
}
