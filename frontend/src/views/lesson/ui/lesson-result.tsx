"use client";

import Link from "next/link";
import { Check, Flame, RotateCcw, Target } from "lucide-react";
import { useQuery } from "@tanstack/react-query";

import { profileQueries } from "@/entities/learner";
import { pathQueries } from "@/entities/path";
import type { LessonSummary } from "@/features/lesson-session";
import { cn } from "@/shared/lib/cn";
import { Button, Card, Progress, Screen, SpeakButton } from "@/shared/ui";

function days(count: number) {
  const tail = count % 10;
  if (count % 100 > 10 && count % 100 < 20) return "дней";
  if (tail === 1) return "день";
  if (tail >= 2 && tail <= 4) return "дня";
  return "дней";
}

function Stat({
  icon,
  tone,
  value,
  label,
}: {
  icon: React.ReactNode;
  tone: string;
  value: string;
  label: string;
}) {
  return (
    <div className="flex flex-1 flex-col gap-1.5 rounded-tile border border-line bg-surface p-3">
      <span className={cn("flex size-8 items-center justify-center rounded-chip [&_svg]:size-4.25", tone)}>
        {icon}
      </span>
      <b className="text-stat text-heading">{value}</b>
      <span className="text-eyebrow text-muted">{label}</span>
    </div>
  );
}

/** Экран после урока: XP, точность, страйк, дневная цель и разбор ошибок. */
export function LessonResult({ summary }: { summary: LessonSummary }) {
  const profile = useQuery(profileQueries.current());
  const path = useQuery(pathQueries.all());
  const today = profile.data?.today;
  const next = path.data?.units
    .flatMap((unit) => unit.lessons)
    .find((lesson) => lesson.id === summary.nextLessonId);
  const goalLeft = today ? Math.max(0, today.goal_xp - today.xp_earned) : 0;

  return (
    <Screen className="gap-4.5 overflow-y-auto px-gutter pt-7 pb-7">
      <div className="flex items-center gap-3.5">
        <span className="flex size-15 shrink-0 items-center justify-center rounded-full bg-highlight-strong shadow-glow">
          <Check className="size-7 text-heading" strokeWidth={3} />
        </span>
        <div>
          <p className="text-eyebrow font-extrabold text-muted uppercase">{summary.lessonTitle}</p>
          <h1 className="mt-0.5 text-h1 font-black text-heading">Урок пройден</h1>
        </div>
      </div>

      <div className="flex gap-2">
        <Stat
          icon={<Target />}
          tone="bg-highlight-soft text-primary"
          value={`+${summary.xpEarned} XP`}
          label="за урок"
        />
        <Stat
          icon={<Check />}
          tone="bg-success-soft text-success-strong"
          value={`${summary.correct} / ${summary.total}`}
          label="с первой попытки"
        />
        <Stat
          icon={<Flame />}
          tone="bg-accent-soft text-accent-strong"
          value={`${summary.streak} ${days(summary.streak)}`}
          label={summary.streakIncreased ? "страйк растёт" : "страйк"}
        />
      </div>

      {today && (
        <div className="flex flex-col gap-1.5">
          <div className="flex justify-between text-caption">
            <span className="text-muted">Дневная цель</span>
            <b className="text-heading">
              {today.xp_earned} / {today.goal_xp} XP
            </b>
          </div>
          <Progress
            tone="highlight"
            value={today.goal_xp > 0 ? Math.min(100, (today.xp_earned / today.goal_xp) * 100) : 0}
            aria-label="Дневная цель"
          />
          <span className="text-eyebrow text-muted">
            {today.goal_met ? "Цель на сегодня закрыта" : `До цели ещё ${goalLeft} XP`}
          </span>
        </div>
      )}

      {summary.mistakes.length > 0 && (
        <Card className="flex flex-col px-4 py-1">
          <p className="pt-3 pb-2 text-eyebrow font-extrabold text-muted uppercase">
            Разбор ошибок · {summary.mistakes.length}
          </p>
          {summary.mistakes.map((mistake) => {
            const speak = mistake.speak ?? mistake.expected.split(" / ")[0];
            return (
              <div key={mistake.exerciseId} className="flex items-center gap-2.5 border-t border-line py-3">
                <div className="flex min-w-0 flex-1 flex-col gap-0.75">
                  <span className="text-caption text-muted">{mistake.task}</span>
                  {mistake.yours && (
                    <s lang="kk" className="text-body-sm text-accent-strong">
                      {mistake.yours}
                    </s>
                  )}
                  <b lang="kk" className="text-lead font-semibold text-heading">
                    {mistake.expected}
                  </b>
                </div>
                <SpeakButton text={speak} tone="soft" />
              </div>
            );
          })}
        </Card>
      )}

      <div className="mt-auto flex flex-col gap-2.5 pt-2">
        {summary.mistakes.length > 0 && (
          <Button asChild variant="secondary">
            <Link href="/review">
              <RotateCcw className="size-4.5" />
              Повторить ошибки ({summary.mistakes.length})
            </Link>
          </Button>
        )}
        {summary.nextLessonId !== null ? (
          <Button asChild className="h-16 flex-col gap-0">
            <Link href={`/lesson/${summary.nextLessonId}`}>
              <span>Следующий урок</span>
              {next && (
                <span className="text-eyebrow font-medium opacity-80">
                  <span lang="kk">{next.title_kk}</span> · {next.title_ru}
                </span>
              )}
            </Link>
          </Button>
        ) : (
          <Button asChild>
            <Link href="/learn">К пути</Link>
          </Button>
        )}
      </div>
    </Screen>
  );
}
