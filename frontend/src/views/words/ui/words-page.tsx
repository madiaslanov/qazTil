"use client";

import { useMemo, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Check, Plus, Search } from "lucide-react";

import { categoryQueries } from "@/entities/category";
import { reviewApi, reviewQueries, type WordStatus } from "@/entities/review";
import { wordQueries, type Word } from "@/entities/word";
import { cn } from "@/shared/lib/cn";
import { Button, Card, Input, SpeakButton, StateNote } from "@/shared/ui";

const statusCopy: Record<WordStatus, { label: string; className: string }> = {
  new: { label: "Новое", className: "bg-surface-muted text-muted" },
  learning: { label: "Учу", className: "bg-near-surface text-near-strong" },
  known: { label: "Знаю", className: "bg-success-soft text-success-strong" },
};

/** Поиск без регистра и без различия казахских и русских букв: «рахмет» найдёт «Рақмет». */
function fold(value: string) {
  return value
    .toLowerCase()
    .replace(/[әғқңөұүһіё]/g, (ch) => ({ ә: "а", ғ: "г", қ: "к", ң: "н", ө: "о", ұ: "у", ү: "у", һ: "х", і: "и", ё: "е" })[ch] ?? ch);
}

/** Словарь: поиск, категории, озвучка, статус и «В повторение». */
export function WordsPage() {
  const queryClient = useQueryClient();
  const [categoryId, setCategoryId] = useState<number | null>(null);
  const [query, setQuery] = useState("");
  const categories = useQuery(categoryQueries.all());
  const words = useQuery(wordQueries.list(categoryId));
  const statuses = useQuery(reviewQueries.words());

  const add = useMutation({
    mutationFn: reviewApi.addWord,
    onSuccess: () => void queryClient.invalidateQueries({ queryKey: ["review"] }),
  });

  const found = useMemo(() => {
    const needle = fold(query.trim());
    if (!words.data || !needle) return words.data ?? [];
    return words.data.filter((word) =>
      [word.kazakh, word.russian, word.transcription].some((field) => fold(field).includes(needle)),
    );
  }, [query, words.data]);

  const learning = statuses.data
    ? [...statuses.data.values()].filter((status) => status === "learning").length
    : 0;

  return (
    <div className="flex flex-1 flex-col gap-4 px-gutter pt-6 pb-8">
      <div>
        <h1 className="text-h3 text-heading">Словарь</h1>
        {words.data && (
          <p className="text-caption text-muted">
            {words.data.length} слов · {learning} учу
          </p>
        )}
      </div>

      <label className="relative">
        <span className="sr-only">Поиск по словарю</span>
        <Search className="pointer-events-none absolute top-1/2 left-4 size-4.5 -translate-y-1/2 text-muted" />
        <Input
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          placeholder="Слово по-казахски, по-русски или латиницей"
          className="pl-11"
        />
      </label>

      <div className="-mx-gutter flex gap-2 overflow-x-auto px-gutter pb-1">
        <Chip active={categoryId === null} onClick={() => setCategoryId(null)}>
          Все
        </Chip>
        {categories.data?.map((category) => (
          <Chip
            key={category.id}
            active={categoryId === category.id}
            onClick={() => setCategoryId(category.id)}
          >
            {category.name_ru}
          </Chip>
        ))}
      </div>

      {words.isPending && <StateNote text="Открываем словарь…" />}
      {words.isError && (
        <StateNote
          text={words.error.message}
          action={
            <Button size="md" variant="secondary" className="w-auto" onClick={() => words.refetch()}>
              Повторить
            </Button>
          }
        />
      )}
      {words.data && found.length === 0 && (
        <StateNote text={query ? "Ничего не нашлось." : "В этой категории пусто."} />
      )}

      {found.map((word) => (
        <WordCard
          key={word.id}
          word={word}
          status={statuses.data?.get(word.id) ?? "new"}
          adding={add.isPending && add.variables === word.id}
          onAdd={() => add.mutate(word.id)}
        />
      ))}
    </div>
  );
}

function WordCard({
  word,
  status,
  adding,
  onAdd,
}: {
  word: Word;
  status: WordStatus;
  adding: boolean;
  onAdd: () => void;
}) {
  const copy = statusCopy[status];
  return (
    <Card className="flex flex-col gap-2.5 p-4">
      <div className="flex items-start gap-2">
        <div className="flex min-w-0 flex-1 flex-col gap-0.5">
          <p lang="kk" className="text-stat text-heading">
            {word.kazakh}
          </p>
          <p className="text-body text-foreground">{word.russian}</p>
          {word.transcription && (
            <p className="text-caption text-muted italic">{word.transcription}</p>
          )}
        </div>
        <span className={cn("rounded-full px-2.5 py-1 text-eyebrow font-extrabold", copy.className)}>
          {copy.label}
        </span>
      </div>

      {word.example_kk && (
        <div className="flex items-center gap-2 rounded-control bg-surface-muted px-3 py-2">
          <div className="min-w-0 flex-1">
            <p lang="kk" className="text-body-sm text-heading">
              {word.example_kk}
            </p>
            <p className="text-caption text-muted">{word.example_ru}</p>
          </div>
          <SpeakButton text={word.example_kk} label={`Послушать пример: ${word.example_kk}`} />
        </div>
      )}

      <div className="flex items-center gap-1.5">
        <SpeakButton text={word.kazakh} tone="soft" />
        <SpeakButton text={word.kazakh} slow tone="soft" />
        <span className="flex-1" />
        {status === "new" ? (
          <Button size="md" variant="secondary" className="h-11 w-auto" onClick={onAdd} disabled={adding}>
            <Plus className="size-4.5" />
            В повторение
          </Button>
        ) : (
          <span className="flex items-center gap-1 text-caption font-bold text-success-strong">
            <Check className="size-4" />
            В повторении
          </span>
        )}
      </div>
    </Card>
  );
}

function Chip({
  active,
  onClick,
  children,
}: {
  active: boolean;
  onClick: () => void;
  children: React.ReactNode;
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      aria-pressed={active}
      className={cn(
        "h-11 shrink-0 rounded-full border px-4 text-caption font-bold whitespace-nowrap",
        active
          ? "border-primary bg-highlight-soft text-heading"
          : "border-line bg-surface text-muted",
      )}
    >
      {children}
    </button>
  );
}
