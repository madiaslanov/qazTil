"use client";

import { Flame } from "lucide-react";
import {
  Bar,
  BarChart,
  Cell,
  LabelList,
  ReferenceLine,
  Tooltip,
  XAxis,
  YAxis,
  type TooltipContentProps,
} from "recharts";

import type { Activity, DayActivity } from "@/entities/progress";
import { cn } from "@/shared/lib/cn";
import { Card } from "@/shared/ui";

const WEEKDAYS = ["Пн", "Вт", "Ср", "Чт", "Пт", "Сб", "Вс"];
const MONTHS = [
  "январь", "февраль", "март", "апрель", "май", "июнь",
  "июль", "август", "сентябрь", "октябрь", "ноябрь", "декабрь",
];

/** Цвета графика — те же токены, что в CSS (Recharts рисует SVG и классы не читает). */
const CHART = {
  goalMet: "#13283d",
  below: "#48bfa7",
  axis: "#5f5e59",
  line: "#e9e7e0",
};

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

function weekday(date: string) {
  return WEEKDAYS[(parse(date).getUTCDay() + 6) % 7];
}

/**
 * Календарь месяца: огонёк — день с пройденным уроком, персиковый — только
 * XP, тёмная рамка — сегодня, будущие дни приглушены.
 */
export function StreakCalendar({ activity }: { activity: Activity }) {
  const today = activity.days.at(-1);
  if (!today) return null;
  const now = parse(today.date);
  const year = now.getUTCFullYear();
  const month = now.getUTCMonth();
  const byDate = new Map(activity.days.map((day) => [day.date, day]));
  const lead = (new Date(Date.UTC(year, month, 1)).getUTCDay() + 6) % 7;
  const length = new Date(Date.UTC(year, month + 1, 0)).getUTCDate();
  const cells: (DayActivity | null)[] = [
    ...Array.from({ length: lead }, () => null),
    ...Array.from({ length }, (_, i) => {
      const date = `${year}-${String(month + 1).padStart(2, "0")}-${String(i + 1).padStart(2, "0")}`;
      return byDate.get(date) ?? { date, xp: 0, lessons: 0 };
    }),
  ];

  return (
    <Card className="flex flex-col gap-2.5 px-4 py-3.5">
      <div className="flex items-center gap-3">
        <span className="flex size-11 shrink-0 items-center justify-center rounded-control bg-accent-soft">
          <Flame className="size-5.5 text-streak" />
        </span>
        <div className="flex-1">
          <p className="text-stat font-extrabold text-heading">
            {activity.current_streak} {days(activity.current_streak)} подряд
          </p>
          <p className="text-eyebrow text-muted">
            Лучшая серия — {activity.best_streak} · {MONTHS[month]} {year}
          </p>
        </div>
      </div>

      <div role="grid" aria-label={`Календарь занятий, ${MONTHS[month]}`} className="grid grid-cols-7 gap-x-1 gap-y-1.5">
        {WEEKDAYS.map((day) => (
          <span key={day} className="text-center text-micro font-bold text-muted">
            {day}
          </span>
        ))}
        {cells.map((cell, i) => {
          if (!cell) return <span key={`pad-${i}`} />;
          const future = cell.date > today.date;
          const label = `${Number(cell.date.slice(8))} ${MONTHS[month]}: ${
            cell.lessons ? `уроков ${cell.lessons}, ${cell.xp} XP` : cell.xp ? `${cell.xp} XP` : "без занятий"
          }`;
          return (
            <span
              key={cell.date}
              role="gridcell"
              aria-label={label}
              title={label}
              className={cn(
                // Квадрат, а не растянутая плашка: ширина колонки на телефоне ~44 px.
                "mx-auto flex aspect-square w-full max-w-10 items-center justify-center rounded-chip text-caption tabular-nums",
                cell.lessons > 0
                  ? "bg-streak font-extrabold text-white"
                  : cell.xp > 0
                    ? "bg-accent-soft font-bold text-near-strong"
                    : future
                      ? "text-muted/60"
                      : "text-muted",
                cell.date === today.date && "ring-2 ring-primary ring-offset-1 ring-offset-surface",
              )}
            >
              {Number(cell.date.slice(8))}
            </span>
          );
        })}
      </div>
    </Card>
  );
}

type WeekPoint = { date: string; day: string; xp: number; met: boolean; today: boolean };

function WeekTooltip({ active, payload }: TooltipContentProps) {
  const point = payload?.[0]?.payload as WeekPoint | undefined;
  if (!active || !point) return null;
  return (
    <div className="rounded-option bg-primary px-2.5 py-1.5 text-caption font-bold text-primary-foreground shadow-float">
      {point.day}, {Number(point.date.slice(8))}: {point.xp} XP
      {point.met ? " · цель ✓" : ""}
    </div>
  );
}

/** XP за 7 дней: одна серия, пунктир — дневная цель, значения подписаны. */
export function WeekXP({ activity }: { activity: Activity }) {
  const goal = activity.goal_xp;
  const data: WeekPoint[] = activity.days.slice(-7).map((day) => ({
    date: day.date,
    day: weekday(day.date),
    xp: day.xp,
    met: goal > 0 && day.xp >= goal,
    today: false,
  }));
  if (data.length) data[data.length - 1].today = true;
  const total = data.reduce((sum, point) => sum + point.xp, 0);
  const top = Math.max(goal, ...data.map((point) => point.xp), 5);

  return (
    <Card className="flex flex-col gap-2 px-4 py-3.5">
      <div className="flex items-baseline justify-between">
        <p className="text-eyebrow font-extrabold text-muted uppercase">XP за неделю</p>
        <span className="text-eyebrow text-muted">цель {goal} в день</span>
      </div>
      <p className="text-stat font-extrabold text-heading">{total} XP</p>

      <BarChart
        responsive
        data={data}
        style={{ width: "100%", height: 180 }}
        margin={{ top: 20, right: 4, bottom: 0, left: 4 }}
        barCategoryGap="22%"
        accessibilityLayer
      >
        <XAxis
          dataKey="day"
          axisLine={{ stroke: CHART.line }}
          tickLine={false}
          tick={({ x, y, payload, index }) => (
            <text
              x={x}
              y={Number(y) + 12}
              textAnchor="middle"
              fontSize={11}
              fontWeight={data[index]?.today ? 800 : 500}
              fill={data[index]?.today ? CHART.goalMet : CHART.axis}
            >
              {payload.value}
            </text>
          )}
        />
        <YAxis hide domain={[0, Math.ceil(top * 1.15)]} />
        <Tooltip content={WeekTooltip} cursor={{ fill: "rgb(19 40 61 / 0.05)" }} />
        {goal > 0 && (
          <ReferenceLine
            y={goal}
            stroke={CHART.axis}
            strokeDasharray="4 4"
            label={{ value: "цель", position: "insideTopLeft", fill: CHART.axis, fontSize: 11 }}
          />
        )}
        {/* Пустой день — тонкий серый «пенёк», чтобы неделя читалась целиком. */}
        <Bar dataKey="xp" radius={[6, 6, 6, 6]} maxBarSize={30} minPointSize={4} isAnimationActive={false}>
          {data.map((point) => (
            <Cell
              key={point.date}
              fill={point.xp === 0 ? CHART.line : point.met ? CHART.goalMet : CHART.below}
            />
          ))}
          <LabelList
            dataKey="xp"
            position="top"
            fill={CHART.axis}
            fontSize={11}
            formatter={(value) => (Number(value) > 0 ? value : "")}
          />
        </Bar>
      </BarChart>
      <p className="flex gap-3 text-eyebrow text-muted">
        <span className="flex items-center gap-1">
          <span className="size-2.5 rounded-sm bg-primary" /> цель выполнена
        </span>
        <span className="flex items-center gap-1">
          <span className="size-2.5 rounded-sm bg-success" /> ниже цели
        </span>
      </p>
    </Card>
  );
}
