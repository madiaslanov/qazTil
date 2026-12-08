package usecase

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/madiaslanov/qazTil/internal/domain"
)

// ProfileUpdate is a partial edit of identity and prefs. Nil fields stay as-is.
type ProfileUpdate struct {
	DisplayName *string
	DailyGoal   *int
	Level       *domain.Level
	Motivation  *domain.Motivation
	Voice       *domain.Voice
	SpeechRate  *float64
	Autoplay    *bool
	UISounds    *bool
}

// ProfileService reads and updates the learner profile shown on /profile.
type ProfileService struct {
	users    domain.UserRepository
	profiles domain.ProfileRepository
	stats    domain.LearnerStatsRepository
	now      func() time.Time
}

func NewProfileService(
	users domain.UserRepository,
	profiles domain.ProfileRepository,
	stats domain.LearnerStatsRepository,
) *ProfileService {
	return &ProfileService{users: users, profiles: profiles, stats: stats, now: time.Now}
}

// Get assembles identity, prefs and live stats for one learner.
func (s *ProfileService) Get(ctx context.Context, userID int64) (domain.Profile, error) {
	if userID <= 0 {
		return domain.Profile{}, domain.ErrInvalid
	}
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return domain.Profile{}, err
	}
	prefs, err := s.profiles.Get(ctx, userID)
	if err != nil {
		return domain.Profile{}, err
	}
	stats, err := s.stats.Current(ctx, userID, s.now())
	if err != nil {
		return domain.Profile{}, err
	}
	daily, err := s.daily(ctx, userID, prefs)
	if err != nil {
		return domain.Profile{}, err
	}
	return domain.Profile{
		UserID:      user.ID,
		Email:       user.Email,
		DisplayName: user.DisplayName,
		CreatedAt:   user.CreatedAt,
		Prefs:       prefs,
		Stats:       stats,
		Daily:       daily,
	}, nil
}

// Update applies a partial profile edit and returns the fresh profile.
func (s *ProfileService) Update(ctx context.Context, userID int64, patch ProfileUpdate) (domain.Profile, error) {
	if userID <= 0 {
		return domain.Profile{}, domain.ErrInvalid
	}
	prefs, err := s.profiles.Get(ctx, userID)
	if err != nil {
		return domain.Profile{}, err
	}

	if patch.DailyGoal != nil {
		prefs.DailyGoal = *patch.DailyGoal
	}
	if patch.Level != nil {
		prefs.Level = *patch.Level
	}
	if patch.Motivation != nil {
		prefs.Motivation = *patch.Motivation
	}
	if patch.Voice != nil {
		if !patch.Voice.Valid() {
			return domain.Profile{}, domain.ErrInvalid
		}
		prefs.Voice = *patch.Voice
	}
	if patch.SpeechRate != nil {
		if !domain.ValidSpeechRate(*patch.SpeechRate) {
			return domain.Profile{}, domain.ErrInvalid
		}
		prefs.SpeechRate = *patch.SpeechRate
	}
	if patch.Autoplay != nil {
		prefs.Autoplay = *patch.Autoplay
	}
	if patch.UISounds != nil {
		prefs.UISounds = *patch.UISounds
	}
	if !prefs.Valid() {
		return domain.Profile{}, domain.ErrInvalid
	}
	// Правка любого из трёх ответов означает, что ученик прошёл онбординг.
	if patch.DailyGoal != nil || patch.Level != nil || patch.Motivation != nil {
		prefs.Onboarded = true
	}
	if err := s.profiles.Save(ctx, userID, prefs); err != nil {
		return domain.Profile{}, err
	}

	if patch.DisplayName != nil {
		name := strings.TrimSpace(*patch.DisplayName)
		if name == "" || utf8.RuneCountInString(name) > maxDisplayNameRune {
			return domain.Profile{}, domain.ErrInvalid
		}
		if _, err := s.users.UpdateDisplayName(ctx, userID, name); err != nil {
			return domain.Profile{}, err
		}
	}
	return s.Get(ctx, userID)
}

// Daily is progress against the learner's own goal for their own day.
func (s *ProfileService) Daily(ctx context.Context, userID int64) (domain.DailyProgress, error) {
	if userID <= 0 {
		return domain.DailyProgress{}, domain.ErrInvalid
	}
	prefs, err := s.profiles.Get(ctx, userID)
	if err != nil {
		return domain.DailyProgress{}, err
	}
	return s.daily(ctx, userID, prefs)
}

// Activity builds the progress calendar: the last `days` days in the learner's
// own time zone, oldest first, plus the current and the best streak.
func (s *ProfileService) Activity(ctx context.Context, userID int64, days int) (domain.Activity, error) {
	if userID <= 0 {
		return domain.Activity{}, domain.ErrInvalid
	}
	if days <= 0 || days > domain.MaxActivityDays {
		days = 35
	}
	prefs, err := s.profiles.Get(ctx, userID)
	if err != nil {
		return domain.Activity{}, err
	}
	zone, err := time.LoadLocation(prefs.Timezone)
	if err != nil {
		zone, _ = time.LoadLocation(domain.DefaultTimezone)
	}
	local := s.now().In(zone)
	today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
	from := today.AddDate(0, 0, -(days - 1))
	recorded, err := s.profiles.Activity(ctx, userID, prefs.Timezone, from)
	if err != nil {
		return domain.Activity{}, err
	}
	lessonDays, err := s.profiles.LessonDays(ctx, userID, prefs.Timezone)
	if err != nil {
		return domain.Activity{}, err
	}
	stats, err := s.stats.Current(ctx, userID, s.now())
	if err != nil {
		return domain.Activity{}, err
	}
	return domain.Activity{
		Days:          domain.FillDays(recorded, today, days),
		GoalXP:        prefs.DailyGoal,
		CurrentStreak: stats.Streak,
		BestStreak:    max(domain.BestStreak(lessonDays), stats.Streak),
	}, nil
}

// daily fills the goal from the prefs, so the caller gets both what the learner
// earned and what they were aiming for in one object.
func (s *ProfileService) daily(ctx context.Context, userID int64, prefs domain.ProfilePrefs) (domain.DailyProgress, error) {
	daily, err := s.profiles.Daily(ctx, userID, prefs.Timezone, s.now())
	if err != nil {
		return domain.DailyProgress{}, err
	}
	daily.GoalXP = prefs.DailyGoal
	daily.GoalMet = prefs.DailyGoal > 0 && daily.XPEarned >= prefs.DailyGoal
	return daily, nil
}
