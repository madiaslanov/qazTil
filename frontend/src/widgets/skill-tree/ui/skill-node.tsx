import { CircleCheck, Lock, Play, Sparkles } from "lucide-react";

import { cn } from "@/shared/lib/cn";

export type SkillState = "completed" | "current" | "locked" | "open";

const icons = {
  completed: CircleCheck,
  current: Play,
  locked: Lock,
  open: Sparkles,
} as const;

const circles: Record<SkillState, string> = {
  completed:
    "size-15.5 border-2 border-surface bg-primary text-primary-foreground shadow-chip",
  current:
    "size-19 border-4 border-surface bg-highlight-strong text-foreground shadow-glow",
  // Светлый кружок легко тонет в фоновых пятнах: белая обводка и тень его держат.
  locked: "size-15.5 border-2 border-surface bg-glow text-black shadow-chip",
  // Необязательный урок вводного модуля: доступен, но путь не держит.
  open: "size-15.5 border-2 border-dashed border-primary bg-surface text-primary shadow-chip",
};

/**
 * Узел пути: пройдено, текущий, необязательный или закрыто. Закрытый
 * нажимается тоже — и объясняет, почему закрыт (title на тачскрине не видно).
 */
export function SkillNode({
  label,
  state,
  onSelect,
  onLocked,
  className,
}: {
  label: string;
  state: SkillState;
  onSelect: () => void;
  /** Нажали на закрытый урок. */
  onLocked?: () => void;
  className?: string;
}) {
  const Icon = icons[state];
  const locked = state === "locked";

  return (
    <button
      type="button"
      onClick={locked ? onLocked : onSelect}
      aria-disabled={locked || undefined}
      aria-current={state === "current" ? "step" : undefined}
      aria-label={locked ? `${label} — закрыт: пройди предыдущий урок` : undefined}
      className={cn(
        "group flex flex-col items-center gap-2 outline-none aria-disabled:cursor-not-allowed",
        state === "current" && "py-2.25",
        className,
      )}
    >
      <span
        className={cn(
          "flex items-center justify-center rounded-full transition-transform group-active:scale-95 group-disabled:group-active:scale-100",
          circles[state],
        )}
      >
        <Icon className="size-6.5" />
      </span>
      <span className="text-caption font-bold whitespace-nowrap text-foreground">
        {label}
      </span>
    </button>
  );
}
