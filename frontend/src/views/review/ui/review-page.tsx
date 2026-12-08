"use client";

import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { Heart } from "lucide-react";
import { Bar, BarChart, Cell, LabelList, XAxis, YAxis } from "recharts";

import { useLives } from "@/entities/learner";
import { reviewQueries, type ReviewLine, type ReviewShelf } from "@/entities/review";
import { cn } from "@/shared/lib/cn";
import { Card, Progress, SpeakButton, StateNote } from "@/shared/ui";

const SHELF_LABELS: Record<ReviewShelf["key"], string> = {
  new: "Новые",
  "1d": "1 день",
  "3d": "3 дня",
  "7d": "7 дней",
  "14d": "14+ дн.",
};

function plural(count: number, one: string, few: string, many: string) {
  const tail = count % 10;
  if (count % 100 > 10 && count % 100 < 20) return many;
  if (tail === 1) return one;
  if (tail >= 2 && tail <= 4) return few;
  return many;
}

/** Статус строки: ошибка к сроку, «почти», или через сколько дней вернётся. */
function statusOf(line: ReviewLine): { text: string; className: string } {
  const days = Math.ceil((Date.parse(line.due_at) - Date.now()) / 86_400_000);
  if (days <= 0) {
    return line.source === "word"
      ? { text: "к повтору", className: "bg-highlight-soft text-primary" }
      : { text: line.source === "near" ? "почти" : "ошибка", className: "bg-danger-soft text-accent-strong" };
  }
  return {
    text: `${days} ${plural(days, "день", "дня", "дней")}`,
    className: "bg-near-surface text-near-strong",
  };
}

/** Вкладка «Повторить»: что ждёт сегодня, коробки памяти и последние фразы. */
export function ReviewPage() {
  const due = useQuery(reviewQueries.due(10));
  const summary = useQuery(reviewQueries.summary());
  const { lives } = useLives();

  if (due.isPending) return <StateNote text="Считаем карточки…" />;
  if (due.isError) return <StateNote text={due.error.message} />;

  const { due_count: count, practice } = due.data;
  const minutes = Math.max(1, Math.round(Math.min(count, 10) * 0.5));
  const shelves = summary.data?.shelves ?? [];
  const chart = shelves.map((shelf, i) => ({
    label: SHELF_LABELS[shelf.key],
    count: shelf.count,
    last: i === shelves.length - 1,
  }));

  return (
    <div className="flex flex-col gap-3.5 px-5 pt-5 pb-8">
      <h1 className="text-h3 text-heading">Повторить</h1>

      <section className="flex flex-col gap-3 rounded-card bg-primary p-4.5 text-primary-foreground shadow-float">
        <div>
          <p className="text-eyebrow font-extrabold tracking-wide text-highlight-strong uppercase">Сегодня</p>
          <p className="mt-1 text-title font-extrabold">
            {count > 0 ? `${count} ${plural(count, "фраза ждёт", "фразы ждут", "фраз ждут")}` : "Всё повторено"}
          </p>
          <p className="mt-0.5 text-caption text-glow">
            {count > 0
              ? `≈ ${minutes} мин · слушай, выбирай, собирай`
              : "Фразы вернутся по расписанию: через 1, 3, 7, 14 и 30 дней"}
          </p>
        </div>
        {count > 0 && (
          <Link
            href="/practice"
            className="flex h-13.5 items-center justify-center rounded-control bg-highlight text-lead font-extrabold text-heading shadow-button active:translate-y-0.5 active:shadow-none"
          >
            Начать повторение
          </Link>
        )}
      </section>

      {lives !== undefined && lives < 5 && (
        <Card className="flex flex-col gap-2 px-4 py-3.5">
          <p className="flex items-center gap-2 text-body font-bold text-heading">
            <Heart className="size-5 fill-lives text-lives" />
            Жизнь за практику
            <span className="ml-auto text-caption font-semibold text-muted tabular-nums">
              {practice.correct} / {practice.needed}
            </span>
          </p>
          <Progress
            tone="highlight"
            value={(Math.min(practice.correct, practice.needed) / practice.needed) * 100}
            aria-label="Практика за жизнь"
          />
          <span className="text-eyebrow text-muted">
            {practice.needed} верных из {practice.window} ответов в повторении вернут 1 жизнь
          </span>
        </Card>
      )}

      {summary.data && summary.data.total > 0 && (
        <Card className="flex flex-col gap-1 px-4 py-3.5">
          <div className="flex justify-between">
            <p className="text-eyebrow font-extrabold text-muted uppercase">Коробки памяти</p>
            <span className="text-eyebrow text-muted">
              {summary.data.total} {plural(summary.data.total, "фраза", "фразы", "фраз")}
            </span>
          </div>
          <BarChart
            responsive
            data={chart}
            style={{ width: "100%", height: 128 }}
            margin={{ top: 18, right: 0, bottom: 0, left: 0 }}
            accessibilityLayer
            aria-label="Сколько фраз вернётся через сколько дней"
          >
            <XAxis dataKey="label" axisLine={false} tickLine={false} tick={{ fill: "#5f5e59", fontSize: 11 }} />
            <YAxis hide />
            <Bar dataKey="count" radius={[8, 8, 4, 4]} isAnimationActive={false} minPointSize={3}>
              {chart.map((point) => (
                <Cell key={point.label} fill={point.last ? "#13283d" : "#78d6cf"} />
              ))}
              <LabelList dataKey="count" position="top" fill="#20201e" fontSize={13} fontWeight={700} />
            </Bar>
          </BarChart>
          <p className="text-eyebrow text-muted">Чем правее, тем крепче фраза в памяти.</p>
        </Card>
      )}

      {summary.data && summary.data.recent.length > 0 && (
        <Card className="flex flex-col px-4 py-1">
          <p className="pt-2.5 pb-1.5 text-eyebrow font-extrabold text-muted uppercase">
            Последние фразы · {summary.data.recent.length}
          </p>
          {summary.data.recent.map((line) => {
            const status = statusOf(line);
            return (
              <div key={line.item_id} className="flex items-center gap-3 border-t border-line py-2.5">
                <SpeakButton text={line.kazakh} tone="soft" />
                <div className="min-w-0 flex-1">
                  <p lang="kk" className="truncate text-lead font-semibold text-heading">
                    {line.kazakh}
                  </p>
                  {line.russian && <p className="truncate text-caption text-muted">{line.russian}</p>}
                </div>
                <span className={cn("shrink-0 rounded-chip px-2 py-1 text-micro font-extrabold", status.className)}>
                  {status.text}
                </span>
              </div>
            );
          })}
        </Card>
      )}

      {summary.data?.total === 0 && (
        <Card className="flex flex-col gap-1 p-4">
          <p className="text-body font-bold text-heading">Пока пусто</p>
          <p className="text-caption text-muted">
            Ошибки из уроков попадают сюда сами, «почти» — на следующий день. Слова добавляй из{" "}
            <Link href="/words" className="font-bold text-primary underline">
              словаря
            </Link>
            .
          </p>
        </Card>
      )}
    </div>
  );
}
