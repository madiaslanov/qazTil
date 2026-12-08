import { cn } from "@/shared/lib/cn";

/** Переключатель настройки. Тап-зона 44 px вокруг дорожки 52×32. */
export function Switch({
  checked,
  onChange,
  label,
  disabled,
}: {
  checked: boolean;
  onChange: (checked: boolean) => void;
  label: string;
  disabled?: boolean;
}) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      aria-label={label}
      disabled={disabled}
      onClick={() => onChange(!checked)}
      className="flex h-11 shrink-0 items-center disabled:opacity-50"
    >
      <span
        className={cn(
          "flex h-8 w-13 items-center rounded-full p-0.75 transition-colors",
          checked ? "justify-end bg-primary" : "justify-start bg-line",
        )}
      >
        <span className="size-6.5 rounded-full bg-white shadow-chip" />
      </span>
    </button>
  );
}
