"use client";

import { useState } from "react";
import { Flame } from "lucide-react";

import type { Activity, DayActivity } from "@/entities/progress";
import { cn } from "@/shared/lib/cn";
import { Card } from "@/shared/ui";

const WEEKDAYS = ["Пн", "Вт", "Ср", "Чт", "Пт", "Сб", "Вс"];
const MONTHS = [
  "январь", "февраль", "март", "апрель", "май", "июнь",
  "июль", "август", "сентябрь", "октябрь", "ноябрь", "декабрь",
];

function days(count: number) {
  const tail = count % 10;
  if (count % 100 > 10 && count % 100 < 20) return "дней";
  if (tail === 1) return "день";
  if (tail >= 2 && tail <= 4) return "дня";
  return "дней";
}

function parse(date: string) {
  const [y, m, d] = date.split("-").map(Number);
  return new Date(Date.UTC(y, m - 1, d));
}

/** Календарь месяца: дни с пройденным уроком закрашены, сегодня обведён. */
export function StreakCalendar({ activity }: { activity: Activity }) {
  const today = activity.days.at(-1);
  if (!today) return null;
  const now = parse(today.date);
  const year = now.getUTCFullYear();
  const month = now.getUTCMonth();
  const byDate = new Map(activity.days.map((day) => [day.date, day]));
  const first = new Date(Date.UTC(year, month, 1));
  const lead = (first.getUTCDay() + 6) % 7; // понедельник — первый
  const length = new Date(Date.UTC(year, month + 1, 0)).getUTCDate();
  const cells: (DayActivity | null)[] = [
    ...Array.from({ length: lead }, () => null),
    ...Array.from({ length }, (_, i) => {
      const date = `${year}-${String(month + 1).padStart(2, "0")}-${String(i + 1).padStart(2, "0")}`;
      return byDate.get(date) ?? { date, xp: 0, lessons: 0 };
    }),
  ];

  return (
    <Card className="flex flex-col gap-3 p-5">
      <div className="flex items-center gap-3">
        <span className="flex size-11 items-center justify-center rounded-full bg-accent-soft">
          <Flame className="size-5.5 text-streak" />
        </span>
        <div>
          <p className="text-title font-bold text-heading">
            {activity.current_streak} {days(activity.current_streak)} подряд
          </p>
          <p className="text-caption text-muted">
            Лучшая серия — {activity.best_streak} · {MONTHS[month]} {year}
          </p>
        </div>
      </div>

      <div className="grid grid-cols-7 gap-1 text-center" role="grid" aria-label={`Календарь занятий: ${MONTHS[month]}`}>
        {WEEKDAYS.map((day) => (
          <span key={day} className="text-micro font-bold text-muted">
            {day}
          </span>
        ))}
        {cells.map((cell, i) =>
          cell === null ? (
            <span key={`pad-${i}`} />
          ) : (
            <span
              key={cell.date}
              role="gridcell"
              aria-label={`${Number(cell.date.slice(8))}: ${cell.lessons ? `уроков ${cell.lessons}, ${cell.xp} XP` : "без занятий"}`}
              className={cn(
                "flex aspect-square items-center justify-center rounded-full text-caption tabular-nums",
                cell.lessons > 0
                  ? "bg-primary font-bold text-primary-foreground"
                  : cell.xp > 0
                    ? "bg-highlight-soft text-heading"
                    : "text-muted",
                cell.date === today.date && "ring-2 ring-accent ring-offset-1",
                cell.date > today.date && "opacity-40",
              )}
            >
              {Number(cell.date.slice(8))}
            </span>
          ),
        )}
      </div>
      <p className="flex items-center gap-3 text-eyebrow text-muted">
        <span className="flex items-center gap-1">
          <span className="size-2.5 rounded-full bg-primary" /> урок пройден
        </span>
        <span className="flex items-center gap-1">
          <span className="size-2.5 rounded-full bg-highlight-soft" /> только XP
        </span>
      </p>
    </Card>
  );
}

/**
 * XP за 7 дней: одна серия — столбцы, линия дневной цели. Значение дня —
 * по наведению или фокусу, подписан только сегодняшний столбец.
 */
export function WeekXP({ activity }: { activity: Activity }) {
  const week = activity.days.slice(-7);
  const [active, setActive] = useState<number | null>(null);
  const total = week.reduce((sum, day) => sum + day.xp, 0);
  const max = Math.max(activity.goal_xp, ...week.map((day) => day.xp), 1);
  const height = 120;
  const goalY = height - (activity.goal_xp / max) * height;

  return (
    <Card className="flex flex-col gap-3 p-5">
      <div>
        <p className="text-eyebrow font-bold text-muted uppercase">XP за неделю</p>
        <p className="text-stat text-heading">
          {total} XP <span className="text-caption font-normal text-muted">· цель {activity.goal_xp} в день</span>
        </p>
      </div>

      <div className="relative" style={{ height: height + 22 }}>
        {activity.goal_xp > 0 && (
          <div
            aria-hidden
            className="absolute inset-x-0 border-t border-dashed border-muted"
            style={{ top: goalY }}
          >
            <span className="absolute -top-4.5 right-0 text-micro text-muted">цель</span>
          </div>
        )}
        <div className="absolute inset-x-0 top-0 flex items-end gap-0.5" style={{ height }}>
          {week.map((day, i) => {
            const barHeight = day.xp > 0 ? Math.max(4, (day.xp / max) * height) : 0;
            const isToday = i === week.length - 1;
            const label = `${WEEKDAYS[(parse(day.date).getUTCDay() + 6) % 7]}: ${day.xp} XP`;
            return (
              <button
                key={day.date}
                type="button"
                aria-label={label}
                onMouseEnter={() => setActive(i)}
                onMouseLeave={() => setActive(null)}
                onFocus={() => setActive(i)}
                onBlur={() => setActive(null)}
                className="relative flex h-full flex-1 items-end justify-center outline-none"
              >
                {(active === i || (active === null && isToday)) && (
                  <span
                    className="absolute z-10 rounded-option bg-primary px-1.5 py-0.5 text-micro font-bold whitespace-nowrap text-primary-foreground"
                    style={{ bottom: barHeight + 4 }}
                  >
                    {day.xp} XP
                  </span>
                )}
                <span
                  className={cn(
                    "w-full max-w-7 rounded-t-[4px]",
                    day.xp >= activity.goal_xp && activity.goal_xp > 0 ? "bg-primary" : "bg-highlight",
                    active !== null && active !== i && "opacity-55",
                  )}
                  style={{ height: barHeight }}
                />
              </button>
            );
          })}
        </div>
        <div className="absolute inset-x-0 bottom-0 flex gap-0.5 border-t border-line pt-1">
          {week.map((day) => (
            <span key={day.date} className="flex-1 text-center text-micro text-muted">
              {WEEKDAYS[(parse(day.date).getUTCDay() + 6) % 7]}
            </span>
          ))}
        </div>
      </div>
      <p className="text-eyebrow text-muted">Тёмный столбец — дневная цель выполнена.</p>
    </Card>
  );
}
