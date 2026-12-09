"use client";

import { useState } from "react";
import Link from "next/link";
import { BookOpen, Check, Flame, Heart, Target } from "lucide-react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import {
  levelTitle,
  profileApi,
  profileQueries,
  useLives,
  type DailyGoal,
  type Profile,
  type ProfileUpdate,
  type SpeechRate,
  type Voice,
} from "@/entities/learner";
import { useSignOut } from "@/features/auth";
import { LevelPicker, MotivationPicker } from "@/features/onboarding";
import { SWAGGER_URL } from "@/shared/config/env";
import { cn } from "@/shared/lib/cn";
import { resetSpeech } from "@/shared/lib/speech";
import {
  Button,
  Card,
  IconBadge,
  Progress,
  Segmented,
  SpeakButton,
  StateNote,
  Switch,
} from "@/shared/ui";

type Tab = "account" | "learning" | "sound";

const goals: DailyGoal[] = [5, 10, 15];

const voices: { id: Voice; name: string; hint: string }[] = [
  { id: "amira", name: "Амира", hint: "женский" },
  { id: "madi", name: "Мади", hint: "мужской" },
];

/** Фраза для прослушивания голоса до выбора. */
const VOICE_SAMPLE = "Сәлеметсіз бе! Қош келдіңіз.";

/** Профиль: шапка ученика и три раздела — аккаунт, обучение, звук. */
export function ProfilePage() {
  const queryClient = useQueryClient();
  const profile = useQuery(profileQueries.current());
  const [tab, setTab] = useState<Tab>("account");

  const update = useMutation({
    mutationFn: (patch: ProfileUpdate) => profileApi.update(patch),
    onSuccess: (data, patch) => {
      // Уже скачанная озвучка сделана прежним голосом или скоростью.
      if (patch.voice || patch.speech_rate) resetSpeech();
      queryClient.setQueryData(profileQueries.current().queryKey, data);
      // Уровень решает, какие уроки открыты: путь и прогресс надо перечитать,
      // иначе путь покажет урок открытым, а сервер ответит «закрыт».
      if (patch.level) {
        for (const key of [["path"], ["progress"], ["lessons"]]) {
          void queryClient.invalidateQueries({ queryKey: key });
        }
      }
    },
  });

  if (profile.isPending) return <StateNote text="Открываем профиль…" />;
  if (profile.isError) return <StateNote text={profile.error.message} />;
  const data = profile.data;

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto px-5 pt-5 pb-8">
      <div className="flex items-center gap-3">
        <span className="flex size-12 shrink-0 items-center justify-center rounded-full bg-highlight-strong text-title font-black text-heading">
          {(data.display_name || data.email).slice(0, 1).toUpperCase()}
        </span>
        <div className="min-w-0 flex-1">
          <h1 className="truncate text-title text-heading">{data.display_name || "Ученик"}</h1>
          <p className="text-caption text-muted">
            {levelTitle(data.level)} · цель {data.daily_goal} XP · {data.xp} XP всего
          </p>
        </div>
      </div>

      <Segmented
        role="tablist"
        label="Разделы профиля"
        value={tab}
        onChange={setTab}
        options={[
          { value: "account", label: "Аккаунт" },
          { value: "learning", label: "Обучение" },
          { value: "sound", label: "Звук" },
        ]}
      />

      {tab === "account" && <AccountPanel profile={data} />}
      {tab === "learning" && (
        <LearningPanel profile={data} busy={update.isPending} onChange={(patch) => update.mutate(patch)} />
      )}
      {tab === "sound" && (
        <SoundPanel profile={data} busy={update.isPending} onChange={(patch) => update.mutate(patch)} />
      )}
    </div>
  );
}

function AccountPanel({ profile }: { profile: Profile }) {
  const { lives, streak, xp, pending } = useLives();
  const signOut = useSignOut();

  return (
    <>
      <Card className="flex flex-col gap-4 p-5">
        <Stat icon={<Flame strokeWidth={2.2} />} tone="bg-accent-soft text-accent-strong" label="Страйк" value={pending ? "…" : `${streak}`} />
        <div className="h-px w-full bg-line" />
        <Stat icon={<Target strokeWidth={2.2} />} tone="bg-highlight-soft text-primary" label="Опыт" value={pending ? "…" : `${xp} XP`} />
        <div className="h-px w-full bg-line" />
        <Stat
          icon={<Heart strokeWidth={2.2} className="fill-lives text-lives" />}
          tone="bg-danger-soft"
          label="Жизни"
          value={pending || lives === undefined ? "…" : `${lives} из 5`}
        />
      </Card>

      <Card className="flex flex-col gap-1 p-5">
        <p className="text-eyebrow font-bold text-muted uppercase">Почта</p>
        <p className="text-body text-heading">{profile.email}</p>
        <p className="mt-2 text-eyebrow font-bold text-muted uppercase">Часовой пояс</p>
        <p className="text-body text-heading">{profile.timezone}</p>
      </Card>

      <Button variant="secondary" onClick={signOut}>
        Выйти из аккаунта
      </Button>

      {process.env.NODE_ENV === "development" && (
        <a href={SWAGGER_URL} target="_blank" rel="noreferrer" className="text-center text-caption text-muted underline">
          Swagger API (только в разработке)
        </a>
      )}
    </>
  );
}

function LearningPanel({
  profile,
  busy,
  onChange,
}: {
  profile: Profile;
  busy: boolean;
  onChange: (patch: ProfileUpdate) => void;
}) {
  const today = profile.today;

  return (
    <>
      <Card className="flex flex-col gap-3 p-5">
        <div className="flex items-baseline justify-between gap-3">
          <p className="text-eyebrow font-bold text-muted uppercase">Ежедневная цель</p>
          {today.goal_met && <p className="text-caption font-extrabold text-success-strong">Закрыта на сегодня</p>}
        </div>
        <div className="flex flex-col gap-1.5">
          <div className="flex items-baseline justify-between">
            <span className="text-body-sm text-muted">Сегодня</span>
            <span className="text-body-sm font-extrabold text-heading">
              {today.xp_earned} / {today.goal_xp} XP
            </span>
          </div>
          <Progress
            tone="highlight"
            value={today.goal_xp > 0 ? Math.min(100, (today.xp_earned / today.goal_xp) * 100) : 0}
            aria-label="Дневная цель"
          />
        </div>
        <div className="flex gap-2.5">
          {goals.map((goal) => (
            <button
              key={goal}
              type="button"
              disabled={busy}
              onClick={() => onChange({ daily_goal: goal })}
              aria-pressed={profile.daily_goal === goal}
              className={cn(
                "h-13 flex-1 rounded-option border text-body font-extrabold",
                profile.daily_goal === goal ? "border-2 border-primary bg-highlight-soft" : "border-line bg-surface",
              )}
            >
              {goal} XP
            </button>
          ))}
        </div>
      </Card>

      <LevelPicker value={profile.level} onChange={(level) => onChange({ level })} />
      <p className="-mt-2 text-caption text-muted">
        С уровнем A1 и выше вводный модуль «Буквы и приветствия» становится необязательным.
      </p>
      <MotivationPicker value={profile.motivation} onChange={(motivation) => onChange({ motivation })} />

      <Button asChild variant="secondary">
        <Link href="/words">
          <BookOpen className="size-5" strokeWidth={2.2} />
          Словарь
        </Link>
      </Button>
    </>
  );
}

function SoundPanel({
  profile,
  busy,
  onChange,
}: {
  profile: Profile;
  busy: boolean;
  onChange: (patch: ProfileUpdate) => void;
}) {
  return (
    <>
      <Card className="flex flex-col gap-3 p-4">
        <p className="text-eyebrow font-bold text-muted uppercase">Голос озвучки</p>
        <div className="flex gap-2.5">
          {voices.map((voice) => {
            const selected = profile.voice === voice.id;
            return (
              <div
                key={voice.id}
                className={cn(
                  "flex flex-1 flex-col gap-2.5 rounded-tile p-3",
                  selected ? "border-2 border-primary bg-highlight-soft" : "border border-line bg-surface",
                )}
              >
                <div className="flex items-center justify-between gap-1">
                  <div>
                    <b className="text-lead text-heading">{voice.name}</b>
                    <p className="text-eyebrow text-muted">{voice.hint}</p>
                  </div>
                  <SpeakButton
                    text={VOICE_SAMPLE}
                    voice={voice.id}
                    tone={selected ? "plain" : "soft"}
                    className={selected ? "bg-surface" : undefined}
                    label={`Прослушать голос ${voice.name}`}
                  />
                </div>
                <button
                  type="button"
                  disabled={busy || selected}
                  onClick={() => onChange({ voice: voice.id })}
                  aria-pressed={selected}
                  className={cn(
                    "flex h-9 items-center gap-1 text-eyebrow font-extrabold",
                    selected ? "text-success-strong" : "text-primary underline",
                  )}
                >
                  {selected ? (
                    <>
                      <Check className="size-4" /> Выбран
                    </>
                  ) : (
                    "Выбрать"
                  )}
                </button>
              </div>
            );
          })}
        </div>
      </Card>

      <Card className="flex flex-col px-4 py-1">
        <Row title="Скорость речи" note="Кнопка 🐢 в уроке всегда даёт 0.75×">
          <Segmented<string>
            label="Скорость речи"
            value={String(profile.speech_rate)}
            onChange={(rate) => onChange({ speech_rate: Number(rate) as SpeechRate })}
            options={[
              { value: "0.75", label: "0.75×" },
              { value: "1", label: "1×" },
            ]}
            className="flex-none"
          />
        </Row>
        <Row title="Автопроигрывание" note="Фраза звучит сама, когда появляется задание" border>
          <Switch
            label="Автопроигрывание"
            checked={profile.autoplay}
            disabled={busy}
            onChange={(autoplay) => onChange({ autoplay })}
          />
        </Row>
        <Row title="Звуки интерфейса" note="Сигналы «верно» и «ошибка»" border>
          <Switch
            label="Звуки интерфейса"
            checked={profile.ui_sounds}
            disabled={busy}
            onChange={(ui_sounds) => onChange({ ui_sounds })}
          />
        </Row>
      </Card>

      <div className="flex items-center gap-3 rounded-tile bg-highlight-soft px-3 py-2.5">
        <SpeakButton text="Сәлеметсіз бе!" tone="solid" label="Проверить звук" />
        <div>
          <p lang="kk" className="text-lead font-semibold text-heading">
            Сәлеметсіз бе!
          </p>
          <p className="text-eyebrow text-success-strong">Проверь громкость: «Здравствуйте!»</p>
        </div>
      </div>
    </>
  );
}

function Row({
  title,
  note,
  border,
  children,
}: {
  title: string;
  note: string;
  border?: boolean;
  children: React.ReactNode;
}) {
  return (
    <div className={cn("flex items-center gap-3 py-3", border && "border-t border-line")}>
      <div className="min-w-0 flex-1">
        <p className="text-body font-semibold text-foreground">{title}</p>
        <p className="text-eyebrow text-muted">{note}</p>
      </div>
      {children}
    </div>
  );
}

function Stat({
  icon,
  tone,
  label,
  value,
}: {
  icon: React.ReactNode;
  tone: string;
  label: string;
  value: string;
}) {
  return (
    <div className="flex items-center gap-3">
      <IconBadge className={tone}>{icon}</IconBadge>
      <div className="flex flex-col gap-0.5">
        <p className="text-eyebrow font-bold text-muted uppercase">{label}</p>
        <p className="text-stat text-heading">{value}</p>
      </div>
    </div>
  );
}
