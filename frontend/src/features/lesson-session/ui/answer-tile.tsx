import { cn } from "@/shared/lib/cn";
import { SpeakButton } from "@/shared/ui";

const letters = ["A", "B", "C", "D", "E", "F"] as const;

type Tone = "idle" | "selected" | "correct" | "wrong";

function toneOf({
  index,
  selected,
  correctIndex,
}: {
  index: number;
  selected: number | null;
  correctIndex: number | null;
}): Tone {
  if (correctIndex === null) return selected === index ? "selected" : "idle";
  if (index === correctIndex) return "correct";
  if (index === selected) return "wrong";
  return "idle";
}

const tones: Record<Tone, string> = {
  idle: "border-line bg-surface hover:border-primary/30",
  selected: "border-2 border-primary bg-highlight-soft",
  correct: "border-transparent bg-success-soft",
  wrong: "border-transparent bg-danger-soft",
};

/**
 * Вариант ответа: буква, текст и (для казахских вариантов) 🔊 справа.
 * removed — вариант убран подсказкой.
 */
export function AnswerTile({
  index,
  option,
  speak = false,
  removed = false,
  selected,
  correctIndex,
  disabled,
  onSelect,
}: {
  index: number;
  option: string;
  /** Вариант по-казахски: рядом кнопка прослушивания. */
  speak?: boolean;
  removed?: boolean;
  selected: number | null;
  correctIndex: number | null;
  disabled: boolean;
  onSelect: (index: number) => void;
}) {
  const tone = toneOf({ index, selected, correctIndex });

  return (
    <div className="flex items-center gap-2">
      <button
        type="button"
        onClick={() => onSelect(index)}
        disabled={disabled || removed}
        aria-pressed={selected === index}
        className={cn(
          "flex h-answer min-w-0 flex-1 items-center gap-3 rounded-control border px-4 text-left transition-colors outline-none",
          tones[tone],
          removed && "opacity-40",
        )}
      >
        <span className="flex size-7 shrink-0 items-center justify-center rounded-option bg-line text-eyebrow font-extrabold text-foreground">
          {letters[index] ?? index + 1}
        </span>
        <span
          lang={speak ? "kk" : undefined}
          className={cn("text-lead text-foreground", removed && "line-through")}
        >
          {option}
        </span>
      </button>
      {speak && <SpeakButton text={option} tone="soft" />}
    </div>
  );
}
