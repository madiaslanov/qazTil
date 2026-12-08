package domain

import "time"

// MaxActivityDays caps how far back the activity calendar reaches.
const MaxActivityDays = 120

// DayActivity is what the learner did on one day of their own calendar.
type DayActivity struct {
	Date    string // YYYY-MM-DD in the learner's time zone
	XP      int
	Lessons int
}

// Activity backs the progress screen: a calendar, a weekly XP chart and the
// best streak.
type Activity struct {
	Days          []DayActivity
	GoalXP        int
	CurrentStreak int
	BestStreak    int
}

// FillDays returns one entry per day from today-(days-1) to today, oldest
// first, taking what was recorded and zero for the rest.
func FillDays(recorded []DayActivity, today time.Time, days int) []DayActivity {
	byDate := make(map[string]DayActivity, len(recorded))
	for _, day := range recorded {
		byDate[day.Date] = day
	}
	out := make([]DayActivity, 0, days)
	start := today.AddDate(0, 0, -(days - 1))
	for i := 0; i < days; i++ {
		date := start.AddDate(0, 0, i).Format(time.DateOnly)
		day, ok := byDate[date]
		if !ok {
			day = DayActivity{Date: date}
		}
		out = append(out, day)
	}
	return out
}

// BestStreak is the longest run of consecutive dates (YYYY-MM-DD, any order).
func BestStreak(dates []string) int {
	seen := make(map[string]bool, len(dates))
	for _, date := range dates {
		seen[date] = true
	}
	best := 0
	for date := range seen {
		day, err := time.Parse(time.DateOnly, date)
		if err != nil {
			continue
		}
		// Считаем только от начала серии.
		if seen[day.AddDate(0, 0, -1).Format(time.DateOnly)] {
			continue
		}
		run := 1
		for seen[day.AddDate(0, 0, run).Format(time.DateOnly)] {
			run++
		}
		best = max(best, run)
	}
	return best
}
