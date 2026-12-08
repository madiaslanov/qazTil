import { cn } from "@/shared/lib/cn";

/** Сегментный выбор: вкладки профиля, скорость речи. */
export function Segmented<T extends string | number>({
  value,
  options,
  onChange,
  label,
  className,
  role = "radiogroup",
}: {
  value: T;
  options: { value: T; label: string }[];
  onChange: (value: T) => void;
  label: string;
  className?: string;
  /** tablist — когда сегменты переключают разделы экрана. */
  role?: "radiogroup" | "tablist";
}) {
  return (
    <div role={role} aria-label={label} className={cn("flex gap-1 rounded-control bg-surface-muted p-1", className)}>
      {options.map((option) => {
        const active = option.value === value;
        return (
          <button
            key={String(option.value)}
            type="button"
            role={role === "tablist" ? "tab" : "radio"}
            aria-selected={role === "tablist" ? active : undefined}
            aria-checked={role === "radiogroup" ? active : undefined}
            onClick={() => onChange(option.value)}
            className={cn(
              "h-10 flex-1 rounded-chip px-3.5 text-body-sm whitespace-nowrap transition-colors",
              active ? "bg-surface font-extrabold text-heading shadow-chip" : "font-semibold text-muted",
            )}
          >
            {option.label}
          </button>
        );
      })}
    </div>
  );
}
