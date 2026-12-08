"use client";

import Link from "next/link";
import { Flame, Heart } from "lucide-react";

import { useLives } from "@/entities/learner";
import { Logo } from "@/shared/ui";

/** Шапка вкладок: логотип, страйк (ведёт в календарь) и жизни (в повторение). */
export function TopBar() {
  const { lives, streak, pending } = useLives();

  return (
    <header className="flex h-bar shrink-0 items-center justify-between bg-surface px-gutter">
      <Logo />
      <div className="flex items-center gap-2">
        <Counter
          href="/progress"
          label={`Страйк: ${streak}, открыть календарь`}
          value={pending ? "…" : streak}
          icon={<Flame className="size-5 text-streak" />}
        />
        <Counter
          href={lives === 0 ? "/review" : "/learn"}
          label={`Жизни: ${lives ?? "…"} из 5`}
          value={pending || lives === undefined ? "…" : lives}
          icon={<Heart className="size-5 fill-lives text-lives" />}
        />
      </div>
    </header>
  );
}

function Counter({
  href,
  label,
  value,
  icon,
}: {
  href: string;
  label: string;
  value: number | string;
  icon: React.ReactNode;
}) {
  return (
    <Link
      href={href}
      aria-label={label}
      className="flex h-11 min-w-11 items-center gap-1.5 rounded-full bg-surface-muted px-2.5 text-body font-extrabold text-foreground"
    >
      {icon}
      {value}
    </Link>
  );
}
