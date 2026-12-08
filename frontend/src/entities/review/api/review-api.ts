import { queryOptions } from "@tanstack/react-query";

import { request } from "@/shared/api";

import type {
  ReviewAnswer,
  ReviewDue,
  ReviewResult,
  ReviewSummary,
  WordStatus,
} from "../model/types";

type WordStatusRow = { word_id: number; status: Exclude<WordStatus, "new"> };

export const reviewQueries = {
  due: (limit = 10) =>
    queryOptions({
      queryKey: ["review", "due", limit],
      queryFn: () => request<ReviewDue>(`/review/due?limit=${limit}`),
    }),
  /** Только счётчик для бейджа вкладки: одна карточка, due_count — все. */
  count: () =>
    queryOptions({
      queryKey: ["review", "count"],
      queryFn: async () => (await request<ReviewDue>("/review/due?limit=1")).due_count,
    }),
  summary: () =>
    queryOptions({
      queryKey: ["review", "summary"],
      queryFn: () => request<ReviewSummary>("/review/summary"),
    }),
  words: () =>
    queryOptions({
      queryKey: ["review", "words"],
      queryFn: async () => {
        const rows = await request<WordStatusRow[]>("/review/words");
        return new Map<number, WordStatus>(rows.map((row) => [row.word_id, row.status]));
      },
    }),
};

export const reviewApi = {
  answer: (body: ReviewAnswer) =>
    request<ReviewResult>("/review/answers", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  addWord: (wordId: number) =>
    request<{ item_id: number }>("/review/words", {
      method: "POST",
      body: JSON.stringify({ word_id: wordId }),
    }),
};

