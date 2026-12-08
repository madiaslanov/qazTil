export type LessonProgress = {
  lesson_id: number;
  completed: boolean;
  correct: number;
  total: number;
};

export type UnitProgress = {
  unit_id: number;
  completed_lessons: number;
  total_lessons: number;
};

export type CourseProgress = {
  lessons: LessonProgress[];
  units: UnitProgress[];
};

/** День в календаре ученика (его часовой пояс). */
export type DayActivity = { date: string; xp: number; lessons: number };

/** GET /me/activity: дни от старых к новым, пустые с нулями. */
export type Activity = {
  days: DayActivity[];
  goal_xp: number;
  current_streak: number;
  best_streak: number;
};
