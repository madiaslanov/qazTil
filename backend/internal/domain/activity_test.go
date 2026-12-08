package domain

import (
	"testing"
	"time"
)

func TestBestStreak(t *testing.T) {
	dates := []string{"2026-12-01", "2026-12-02", "2026-12-03", "2026-12-05", "2026-12-06", "2026-12-02"}
	if got := BestStreak(dates); got != 3 {
		t.Fatalf("best = %d", got)
	}
	if got := BestStreak(nil); got != 0 {
		t.Fatalf("empty = %d", got)
	}
}

func TestFillDays(t *testing.T) {
	today := time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)
	days := FillDays([]DayActivity{{Date: "2026-12-08", XP: 10, Lessons: 1}}, today, 3)
	if len(days) != 3 || days[0].Date != "2026-12-07" || days[1].XP != 10 || days[2].Date != "2026-12-09" {
		t.Fatalf("days = %+v", days)
	}
}
