"use client";

import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { BookOpen, Heart, RotateCcw } from "lucide-react";

import { useLives } from "@/entities/learner";
import { reviewQueries } from "@/entities/review";
import { Button, Card, Progress, StateNote } from "@/shared/ui";

function phrases(count: number) {
  const tail = count % 10;
  if (count % 100 > 10 && count % 100 < 20) return "фраз ждут";
  if (tail === 1) return "фраза ждёт";
  if (tail >= 2 && tail <= 4) return "фразы ждут";
  return "фраз ждут";
}

/** Вкладка «Повторить»: сколько карточек к сроку и практика за жизнь. */
export function ReviewPage() {
  const due = useQuery(reviewQueries.due(10));
  const { lives } = useLives();

  if (due.isPending) return <StateNote text="Считаем карточки…" />;
  if (due.isError) return <StateNote text={due.error.message} />;

  const { due_count: count, practice } = due.data;
  const minutes = Math.max(1, Math.round(Math.min(count, 10) * 0.5));

  return (
    <div className="flex flex-col gap-4 px-gutter pt-6 pb-8">
      <h1 className="text-h3 text-heading">Повторить</h1>

      <section className="flex flex-col gap-3 rounded-card bg-primary p-5 text-primary-foreground shadow-float">
        <p className="text-eyebrow font-extrabold uppercase opacity-80">Сегодня</p>
        {count > 0 ? (
          <>
            <p className="text-h2 font-bold">
              {count} {phrases(count)}
            </p>
            <p className="text-body-sm opacity-80">
              ≈ {minutes} мин · слушай, выбирай, собирай
            </p>
            <Button asChild variant="secondary" className="mt-1">
              <Link href="/practice">
                <RotateCcw className="size-4.5" />
                Начать повторение
              </Link>
            </Button>
          </>
        ) : (
          <>
            <p className="text-title font-bold">Всё повторено</p>
            <p className="text-body-sm opacity-80">
              Карточки вернутся по расписанию: через 1, 3, 7, 14 и 30 дней.
            </p>
          </>
        )}
      </section>

      {lives !== undefined && lives < 5 && (
        <Card className="flex flex-col gap-2.5 p-4">
          <p className="flex items-center gap-2 text-body font-bold text-heading">
            <Heart className="size-5 fill-lives text-lives" />
            Жизнь за практику
          </p>
          <p className="text-caption text-muted">
            {practice.needed} верных из {practice.window} ответов в повторении вернут 1 жизнь.
          </p>
          <Progress
            tone="highlight"
            value={(Math.min(practice.correct, practice.needed) / practice.needed) * 100}
            aria-label="Практика за жизнь"
          />
          <span className="text-eyebrow text-muted">
            Верно {practice.correct} из {practice.total}
          </span>
        </Card>
      )}

      <Card className="flex items-start gap-3 p-4">
        <BookOpen className="mt-0.5 size-5 shrink-0 text-primary" />
        <div className="flex flex-col gap-1">
          <p className="text-body font-bold text-heading">Откуда карточки</p>
          <p className="text-caption text-muted">
            Ошибки из уроков попадают сюда сами, «почти» — на следующий день. Слова добавляй из
            словаря кнопкой «В повторение».
          </p>
          <Link href="/words" className="mt-1 text-caption font-bold text-primary underline">
            Открыть словарь
          </Link>
        </div>
      </Card>
    </div>
  );
}
