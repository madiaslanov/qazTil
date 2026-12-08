/*
 * Упражнения урока — ровно то, что отдаёт GET /lessons/{id}.
 * Правильного ответа в них нет: проверка на сервере.
 * Идентификаторы упражнений — числа; id внутри упражнения (вариант, колонка,
 * плитка) — локальные строки вроде "o1", "l2", "t3".
 */

export type ExerciseItem = { id: string; text: string };

type ExerciseBase = {
  id: number;
  lesson_id: number;
  position: number;
};

export type ChoiceExercise = ExerciseBase & {
  kind: "choice";
  prompt: string;
  options: ExerciseItem[];
};

export type TranslateExercise = ExerciseBase & {
  kind: "translate";
  prompt: string;
};

export type MatchExercise = ExerciseBase & {
  kind: "match";
  prompt?: string;
  pairs_left: ExerciseItem[];
  pairs_right: ExerciseItem[];
};

export type AssembleExercise = ExerciseBase & {
  kind: "assemble";
  prompt: string;
  tiles: ExerciseItem[];
};

/**
 * Сцена: собеседник говорит реплику (prompt, по-казахски), ученик собирает
 * ответ из слов, как в assemble. hint — русский смысл реплики, чтобы можно
 * было следить за сценой. Верных ответов несколько: сервер принимает любой.
 */
export type DialogueExercise = ExerciseBase & {
  kind: "dialogue";
  prompt: string;
  speaker: string;
  hint: string;
  /** Что нужно сказать, по-русски: «Закажи чай и самсу». */
  goal: string;
  /** Необязательная подсказка к сложной реплике: смысл слов, не ответ. */
  help?: string;
  tiles: ExerciseItem[];
};

/**
 * На слух: фраза audio звучит через /tts, текст скрыт до «Показать текст».
 * listen_choice — выбрать перевод, listen_assemble — собрать фразу из плиток.
 */
export type ListenChoiceExercise = ExerciseBase & {
  kind: "listen_choice";
  prompt: string;
  audio: string;
  options: ExerciseItem[];
};

export type ListenAssembleExercise = ExerciseBase & {
  kind: "listen_assemble";
  prompt: string;
  audio: string;
  tiles: ExerciseItem[];
};

export type Exercise =
  | ChoiceExercise
  | TranslateExercise
  | MatchExercise
  | AssembleExercise
  | DialogueExercise
  | ListenChoiceExercise
  | ListenAssembleExercise;

/** Упражнения с вариантами и с плитками: общий UI у обычных и «на слух». */
export type OptionsExercise = ChoiceExercise | ListenChoiceExercise;
export type TilesExercise =
  | AssembleExercise
  | DialogueExercise
  | ListenAssembleExercise;

export function isListening(
  exercise: Exercise,
): exercise is ListenChoiceExercise | ListenAssembleExercise {
  return exercise.kind === "listen_choice" || exercise.kind === "listen_assemble";
}

/** GET /exercises/{id}/hint: одно поле по типу упражнения. */
export type ExerciseHint = {
  remove_option_id?: string;
  first_tile_id?: string;
  first_letter?: string;
};

/** Тело POST /exercises/{id}/answers: форма зависит от типа. */
export type ExerciseAnswer = (
  | { kind: "choice" | "listen_choice"; option_id: string; answer?: string }
  | { kind: "dialogue"; tile_ids: string[] }
  | { kind: "translate"; answer: string }
  | { kind: "match"; pairs: [string, string][] }
  | { kind: "assemble" | "listen_assemble"; tile_ids: string[] }
) & {
  /** Ученик открыл подсказку: верный ответ даст половину XP. */
  hint_used?: boolean;
};

/** correct / near (регистр, буква, опечатка, две соседние плитки) / wrong. */
export type Verdict = "correct" | "near" | "wrong";

/** Кусок сравнения: общее, недостающее (есть только в верном) и лишнее. */
export type DiffPart = { op: "same" | "missing" | "extra"; text: string };

/** Один ответ на все типы. `expected` приходит всегда и готово к показу. */
export type ExerciseResult = {
  /** true и для «почти»: жизнь цела, XP начислен. */
  correct: boolean;
  verdict: Verdict;
  expected: string;
  /** Разбор по символам или словам; пусто для выбора и пар. */
  diff: DiffPart[];
  /** Остаток жизней после этого ответа. */
  lives: number;
  max_lives: number;
  /** Ушла последняя жизнь: урок остановлен. */
  lesson_failed: boolean;
  /** На все упражнения урока дан хотя бы один ответ. */
  lesson_completed: boolean;
  /** Сколько XP принёс именно этот ответ, а не общая сумма. */
  xp_earned: number;
  streak: number;
  /** false, если урок уже закрывали сегодня. */
  streak_increased: boolean;
  /** Открывшийся урок; null в конце пути. */
  next_lesson_id: number | null;
};
