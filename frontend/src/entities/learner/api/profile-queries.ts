import { queryOptions } from "@tanstack/react-query";

import { request } from "@/shared/api";

import type { DailyGoal, Level, Motivation, SpeechRate, Voice } from "../model/types";

/** Прогресс против дневной цели, посчитанный в часовом поясе ученика. */
export type DailyProgress = {
  date: string;
  xp_earned: number;
  goal_xp: number;
  goal_met: boolean;
};

/** Ответ GET/PUT /me/profile. */
export type Profile = {
  id: number;
  email: string;
  display_name: string;
  created_at: string;
  daily_goal: DailyGoal;
  level: Level;
  motivation: Motivation;
  xp: number;
  lives: number;
  max_lives: number;
  next_life_at: string | null;
  streak: number;
  last_lesson_on: string | null;
  /**
   * false, пока настройки остаются значениями по умолчанию: их получают все
   * при регистрации, и это ещё не выбор ученика. Сигнал увести на /setup.
   */
  onboarded: boolean;
  /** Зона IANA, в которой у ученика считается день. */
  timezone: string;
  /** Голос озвучки, выбирается в профиле. */
  voice: Voice;
  speech_rate: SpeechRate;
  /** Фраза задания звучит сама, когда оно открывается. */
  autoplay: boolean;
  /** Короткие сигналы «верно» и «ошибка». */
  ui_sounds: boolean;
  today: DailyProgress;
};

export type ProfileUpdate = {
  display_name?: string;
  daily_goal?: DailyGoal;
  level?: Level;
  motivation?: Motivation;
  voice?: Voice;
  speech_rate?: SpeechRate;
  autoplay?: boolean;
  ui_sounds?: boolean;
};

export const profileQueries = {
  current: () =>
    queryOptions({
      queryKey: ["me", "profile"],
      queryFn: () => request<Profile>("/me/profile"),
    }),
};

export const profileApi = {
  /** Жизнь за практику: 8 из 10 верных в повторении, не чаще раза в 30 минут. */
  earnLife: () => request<{ lives: number }>("/me/lives/earn", { method: "POST" }),
  update: (patch: ProfileUpdate) =>
    request<Profile>("/me/profile", {
      method: "PUT",
      body: JSON.stringify(patch),
    }),
};
