"use client";

import { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Check } from "lucide-react";

import { profileApi, profileQueries, type Voice } from "@/entities/learner";
import { AuthGuard } from "@/features/auth";
import { cn } from "@/shared/lib/cn";
import { resetSpeech } from "@/shared/lib/speech";
import { Button, Card, FieldHint, Screen, SpeakButton, Switch } from "@/shared/ui";

const SAMPLE = "Сәлеметсіз бе!";

const voices: { id: Voice; name: string; hint: string }[] = [
  { id: "amira", name: "Амира", hint: "женский" },
  { id: "madi", name: "Мади", hint: "мужской" },
];

/**
 * Шаг 3 из 3, сразу после регистрации: как будет звучать казахский.
 * До регистрации голос не прослушать — озвучка только с токеном.
 */
export function VoiceSetupPage() {
  return (
    <AuthGuard>
      <VoiceSetup />
    </AuthGuard>
  );
}

function VoiceSetup() {
  const router = useRouter();
  const queryClient = useQueryClient();
  const profile = useQuery(profileQueries.current());
  const [voice, setVoice] = useState<Voice | null>(null);
  const [autoplay, setAutoplay] = useState<boolean | null>(null);
  const chosen = voice ?? profile.data?.voice ?? "amira";
  const auto = autoplay ?? profile.data?.autoplay ?? false;

  const save = useMutation({
    mutationFn: () => profileApi.update({ voice: chosen, autoplay: auto }),
    onSuccess: (data) => {
      resetSpeech();
      queryClient.setQueryData(profileQueries.current().queryKey, data);
      router.replace("/learn");
    },
  });

  return (
    <Screen className="px-gutter pt-6 pb-7">
      <header className="flex h-11 items-center justify-end">
        <p className="text-caption font-bold text-accent-strong">Шаг 3 из 3</p>
      </header>
      <div className="mt-2.5 flex gap-1.5" aria-hidden>
        <span className="h-1.5 flex-1 rounded-full bg-primary" />
        <span className="h-1.5 flex-1 rounded-full bg-primary" />
        <span className="h-1.5 flex-1 rounded-full bg-primary" />
      </div>

      <main className="mt-6.5 flex flex-col gap-4">
        <div className="flex flex-col gap-2">
          <h1 className="text-h1 font-semibold text-heading">Как будет звучать казахский?</h1>
          <p className="text-body-sm text-muted">
            Выбери голос для фраз и слов. Поменять можно в любой момент: Профиль → Звук.
          </p>
        </div>

        {voices.map((item) => {
          const selected = item.id === chosen;
          return (
            <div
              key={item.id}
              className={cn(
                "flex items-center gap-3.5 rounded-card p-4",
                selected ? "border-2 border-primary bg-highlight-soft shadow-selected" : "border border-line bg-surface",
              )}
            >
              <SpeakButton
                text={SAMPLE}
                voice={item.id}
                tone={selected ? "solid" : "soft"}
                className="size-14"
                label={`Прослушать голос ${item.name}`}
              />
              <button
                type="button"
                onClick={() => setVoice(item.id)}
                aria-pressed={selected}
                className="flex min-h-14 flex-1 items-center justify-between gap-2 text-left"
              >
                <span>
                  <span className="block text-title font-bold text-heading">
                    {item.name} <span className="text-caption font-medium text-muted">· {item.hint}</span>
                  </span>
                  <span lang="kk" className="block text-body-sm text-primary">
                    «{SAMPLE}»
                  </span>
                </span>
                <span
                  className={cn(
                    "flex size-6 shrink-0 items-center justify-center rounded-full",
                    selected ? "bg-primary text-white" : "border-2 border-line",
                  )}
                >
                  {selected && <Check className="size-3.5" strokeWidth={3} />}
                </span>
              </button>
            </div>
          );
        })}

        <Card className="flex items-center gap-3 px-4 py-3">
          <div className="flex-1">
            <p className="text-body font-semibold">Сразу проигрывать фразы</p>
            <p className="text-eyebrow text-muted">Удобно в наушниках. По умолчанию выкл.</p>
          </div>
          <Switch label="Автопроигрывание" checked={auto} onChange={setAutoplay} />
        </Card>
        {save.isError && <FieldHint tone="error">Не получилось сохранить. Попробуй ещё раз.</FieldHint>}
      </main>

      <div className="mt-auto flex flex-col gap-1.5 pt-6">
        <Button onClick={() => save.mutate()} disabled={save.isPending}>
          {save.isPending ? "Сохраняем…" : "Продолжить"}
        </Button>
        <Button asChild variant="ghost" size="sm" className="h-11 self-center">
          <Link href="/learn">Пропустить, выберу потом</Link>
        </Button>
      </div>
    </Screen>
  );
}
