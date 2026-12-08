import { Fragment } from "react";

import type { PathLesson, PathUnit } from "@/entities/path";
import { cn } from "@/shared/lib/cn";
import { SkillNode } from "./skill-node";
import { UnitBanner, type UnitBannerState } from "./unit-banner";

/** Сдвиг узлов от центра, чтобы путь шёл змейкой, как в макете. */
const offsets = [
  "-translate-x-9.5",
  "translate-x-3.75",
  "-translate-x-13.5",
  "translate-x-11",
  "translate-x-0",
] as const;

const sections: Record<PathUnit["level"], { title: string; note: string }> = {
  A0: { title: "A0 · Основы", note: "Буквы, числа, «я и ты»" },
  A1: { title: "A1 · Бытовые ситуации", note: "Кафе, магазин, дорога, семья, время" },
  A2: { title: "A2 · Разговоры", note: "Работа, учёба, звонки, врач, аренда" },
  B1: { title: "B1", note: "" },
  B2: { title: "B2", note: "" },
};

/** Заголовок секции пути. «Твой уровень» — там, откуда ученик начинает. */
function SectionHeader({ level, mine }: { level: PathUnit["level"]; mine: boolean }) {
  const section = sections[level];
  return (
    <div className="flex w-full items-end justify-between gap-3 border-b border-line pb-2">
      <div>
        <h2 className="text-title font-bold text-heading">{section.title}</h2>
        {section.note && <p className="text-caption text-muted">{section.note}</p>}
      </div>
      {mine && (
        <span className="shrink-0 rounded-full bg-highlight-soft px-2.5 py-1 text-eyebrow font-extrabold text-primary">
          твой уровень
        </span>
      )}
    </div>
  );
}

function bannerState(unit: PathUnit): UnitBannerState {
  if (unit.lessons.every((lesson) => lesson.state === "completed")) return "completed";
  if (unit.lessons.every((lesson) => lesson.state === "locked")) return "locked";
  return "open";
}

/** Куда ведёт стрелка модуля: текущий урок, затем непройденный, иначе первый. */
function entryLesson(unit: PathUnit): PathLesson | undefined {
  return (
    unit.lessons.find((lesson) => lesson.state === "current") ??
    unit.lessons.find((lesson) => lesson.state === "open") ??
    unit.lessons[0]
  );
}

/**
 * Путь обучения: юниты и уроки приходят из GET /path уже по порядку,
 * а состояние каждого урока считает сервер.
 */
export function SkillTree({
  units,
  level,
  onSelect,
  onLocked,
}: {
  units: PathUnit[];
  /** Уровень ученика: его секция помечена. */
  level?: string;
  onSelect: (lesson: PathLesson, unit: PathUnit) => void;
  onLocked?: () => void;
}) {
  let nodeIndex = 0;

  return (
    <ol className="flex flex-col items-center gap-3">
      {units.map((unit, unitIndex) => (
        <Fragment key={unit.id}>
          {(unitIndex === 0 || units[unitIndex - 1].level !== unit.level) && (
            <li className={cn("w-full", unitIndex > 0 && "mt-8")}>
              <SectionHeader level={unit.level} mine={unit.level === level} />
            </li>
          )}
          <li className={cn("w-full", unitIndex > 0 && "my-4")}>
            <UnitBanner
              number={unitIndex + 1}
              title={unit.title_ru}
              description={unit.description}
              state={bannerState(unit)}
              onStart={() => {
                const lesson = entryLesson(unit);
                if (lesson) onSelect(lesson, unit);
              }}
            />
          </li>
          {unit.lessons.map((lesson) => {
            const offset = offsets[nodeIndex++ % offsets.length];
            return (
              <li key={lesson.id} className={cn(offset)}>
                <SkillNode
                  label={lesson.title_ru}
                  state={lesson.state}
                  onSelect={() => onSelect(lesson, unit)}
                  onLocked={onLocked}
                />
              </li>
            );
          })}
        </Fragment>
      ))}
    </ol>
  );
}
