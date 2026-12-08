import { ReviewSession } from "@/features/review-session";
import { Screen } from "@/shared/ui";

/** Сессия повторения на весь экран, без вкладок — как урок. */
export default function Page() {
  return (
    <Screen className="h-dvh bg-surface-muted">
      <ReviewSession />
    </Screen>
  );
}
