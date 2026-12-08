import type { DiffPart, Exercise, Verdict } from "@/entities/exercise";

/** Откуда карточка: ошибка или «почти» из урока, слово из словаря. */
export type ReviewSource = "mistake" | "near" | "word";

/** Счёт практики с прошлой жизни за практику: 8 верных из 10 — жизнь. */
export type Practice = {
  correct: number;
  total: number;
  needed: number;
  window: number;
  can_earn_life: boolean;
};

export type ReviewCard = {
  item_id: number;
  source: ReviewSource;
  /** Коробка Лейтнера 1–5: 1, 3, 7, 14, 30 дней. */
  box: number;
  exercise: Exercise;
};

export type ReviewDue = {
  due_count: number;
  cards: ReviewCard[];
  practice: Practice;
};

export type ReviewAnswer =
  | { item_id: number; option_id: string }
  | { item_id: number; tile_ids: string[] }
  | { item_id: number; pairs: [string, string][] }
  | { item_id: number; answer: string };

export type ReviewResult = {
  correct: boolean;
  verdict: Verdict;
  expected: string;
  diff: DiffPart[];
  box: number;
  due_at: string;
  practice: Practice;
};

export type WordStatus = "new" | "learning" | "known";

/** Полка «коробок памяти»: new — ещё не отвечали, дальше — через сколько дней вернётся. */
export type ReviewShelf = { key: "new" | "1d" | "3d" | "7d" | "14d"; count: number };

export type ReviewLine = {
  item_id: number;
  source: ReviewSource;
  box: number;
  due_at: string;
  kazakh: string;
  russian: string;
};

/** GET /review/summary. */
export type ReviewSummary = { total: number; shelves: ReviewShelf[]; recent: ReviewLine[] };
