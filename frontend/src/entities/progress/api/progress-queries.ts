import { queryOptions } from "@tanstack/react-query";

import { request } from "@/shared/api";
import type { Activity, CourseProgress } from "../model/types";

export const progressQueries = {
  all: () =>
    queryOptions({
      queryKey: ["progress"],
      queryFn: () => request<CourseProgress>("/progress"),
    }),
  activity: (days = 35) =>
    queryOptions({
      queryKey: ["progress", "activity", days],
      queryFn: () => request<Activity>(`/me/activity?days=${days}`),
    }),
};
