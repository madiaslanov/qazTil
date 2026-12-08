"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useQuery } from "@tanstack/react-query";
import { BookOpen, ChartColumn, House, RotateCcw, User } from "lucide-react";

import { reviewQueries } from "@/entities/review";
import { cn } from "@/shared/lib/cn";

const items = [
  { href: "/learn", label: "Путь", Icon: House },
  { href: "/review", label: "Повторить", Icon: RotateCcw },
  { href: "/words", label: "Словарь", Icon: BookOpen },
  { href: "/progress", label: "Прогресс", Icon: ChartColumn },
  { href: "/profile", label: "Профиль", Icon: User },
] as const;

/** Нижняя навигация на пять разделов. У «Повторить» — счётчик карточек к сроку. */
export function BottomNav() {
  const pathname = usePathname();
  const due = useQuery(reviewQueries.count());

  return (
    <nav className="flex h-nav shrink-0 items-center border-t border-line bg-surface px-1.5 pb-2">
      {items.map(({ href, label, Icon }) => {
        const active = pathname === href || pathname.startsWith(`${href}/`);
        const badge = href === "/review" && due.data ? due.data : 0;
        return (
          <Link
            key={href}
            href={href}
            aria-current={active ? "page" : undefined}
            aria-label={badge ? `${label}: ${badge} к повторению` : undefined}
            className={cn(
              "flex min-h-14 flex-1 flex-col items-center justify-center gap-1 text-micro",
              active ? "font-extrabold text-accent-strong" : "font-medium text-muted",
            )}
          >
            <span
              className={cn(
                "relative flex h-7 w-11 items-center justify-center rounded-full",
                active && "bg-danger-soft",
              )}
            >
              <Icon className={cn("size-5", active ? "text-accent-strong" : "text-foreground")} />
              {badge > 0 && (
                <span className="absolute -top-1 -right-2.5 flex h-4.5 min-w-4.5 items-center justify-center rounded-full bg-accent-strong px-1.25 text-micro font-extrabold text-white">
                  {badge > 99 ? "99+" : badge}
                </span>
              )}
            </span>
            {label}
          </Link>
        );
      })}
    </nav>
  );
}
