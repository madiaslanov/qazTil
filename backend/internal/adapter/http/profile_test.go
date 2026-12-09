package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/madiaslanov/qazTil/internal/domain"
	"github.com/madiaslanov/qazTil/internal/usecase"
)

/*
 * Хендлер профиля целиком, от маршрута до JSON. Фейковые репозитории
 * подставляются под настоящий ProfileService, поэтому в тест попадает
 * и сборка профиля, и перевод его в DTO.
 *
 * Смысл именно в последнем шаге: в ноябре прогресс дневной цели считался
 * в usecase и терялся в ProfileResponse, потому что поля today там не было.
 * Тесты уровнем ниже этого не видели — считалось-то верно.
 */

type fakeUsers struct {
	user domain.User
	err  error
}

func (f fakeUsers) Create(context.Context, domain.User) (domain.User, error) {
	return domain.User{}, nil
}
func (f fakeUsers) GetByEmail(context.Context, string) (domain.User, error) {
	return domain.User{}, domain.ErrNotFound
}
func (f fakeUsers) GetByID(context.Context, int64) (domain.User, error) {
	return f.user, f.err
}
func (f fakeUsers) UpdateDisplayName(_ context.Context, _ int64, name string) (domain.User, error) {
	user := f.user
	user.DisplayName = name
	return user, nil
}

type fakeProfiles struct {
	prefs domain.ProfilePrefs
	daily domain.DailyProgress
	saved *domain.ProfilePrefs
}

func (f *fakeProfiles) Get(context.Context, int64) (domain.ProfilePrefs, error) {
	return f.prefs, nil
}
func (f *fakeProfiles) Save(_ context.Context, _ int64, prefs domain.ProfilePrefs) error {
	f.saved = &prefs
	f.prefs = prefs
	return nil
}
func (f *fakeProfiles) Daily(context.Context, int64, string, time.Time) (domain.DailyProgress, error) {
	return f.daily, nil
}
func (f *fakeProfiles) Activity(context.Context, int64, string, time.Time) ([]domain.DayActivity, error) {
	return nil, nil
}
func (f *fakeProfiles) LessonDays(context.Context, int64, string) ([]string, error) {
	return nil, nil
}

type fakeStats struct {
	stats domain.LearnerStats
}

func (f fakeStats) Current(context.Context, int64, time.Time) (domain.LearnerStats, error) {
	return f.stats, nil
}
func (f fakeStats) Apply(context.Context, int64, int64, int64, bool, bool, time.Time) error {
	return nil
}

// handlerWithProfile собирает роутер, у которого работает только профиль.
func handlerWithProfile(users fakeUsers, profiles *fakeProfiles, stats fakeStats) http.Handler {
	api := &API{
		tokens:  stubTokens{token: "good-token", userID: 1},
		origins: []string{"http://localhost:3000"},
		profile: usecase.NewProfileService(users, profiles, stats),
	}
	return NewHandler(api, func(context.Context) error { return nil }, "")
}

func getProfile(t *testing.T, handler http.Handler) (*httptest.ResponseRecorder, ProfileResponse) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me/profile", nil)
	req.Header.Set("Authorization", "Bearer good-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	var body ProfileResponse
	if rec.Code == http.StatusOK {
		if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
			t.Fatalf("ответ не JSON: %v", err)
		}
	}
	return rec, body
}

func TestGetProfileMapsEveryField(t *testing.T) {
	created := time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC)
	prefs := domain.DefaultProfilePrefs()
	prefs.DailyGoal = 10
	prefs.Level = domain.Level("A1")
	prefs.Motivation = domain.Motivation("work")
	prefs.Timezone = "Asia/Almaty"
	prefs.Onboarded = true

	handler := handlerWithProfile(
		fakeUsers{user: domain.User{ID: 1, Email: "a@b.c", DisplayName: "Айдана", CreatedAt: created}},
		&fakeProfiles{prefs: prefs, daily: domain.DailyProgress{Date: "2026-12-09", XPEarned: 5}},
		fakeStats{stats: domain.LearnerStats{UserID: 1, XP: 120, Lives: 4, MaxLives: 5, Streak: 3}},
	)

	rec, body := getProfile(t, handler)
	if rec.Code != http.StatusOK {
		t.Fatalf("ждали 200, получили %d", rec.Code)
	}

	checks := []struct {
		field string
		got   any
		want  any
	}{
		{"id", body.ID, int64(1)},
		{"email", body.Email, "a@b.c"},
		{"display_name", body.DisplayName, "Айдана"},
		{"daily_goal", body.DailyGoal, 10},
		{"level", body.Level, "A1"},
		{"motivation", body.Motivation, "work"},
		{"xp", body.XP, 120},
		{"lives", body.Lives, 4},
		{"max_lives", body.MaxLives, 5},
		{"streak", body.Streak, 3},
		{"onboarded", body.Onboarded, true},
		{"timezone", body.Timezone, "Asia/Almaty"},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s: ждали %v, получили %v", c.field, c.want, c.got)
		}
	}
	if !body.CreatedAt.Equal(created) {
		t.Errorf("created_at: ждали %v, получили %v", created, body.CreatedAt)
	}
}

// Тот самый ноябрьский баг: прогресс считается, но до экрана не доезжает.
func TestGetProfileCarriesDailyProgress(t *testing.T) {
	prefs := domain.DefaultProfilePrefs()
	prefs.DailyGoal = 10
	prefs.Timezone = "Asia/Almaty"

	handler := handlerWithProfile(
		fakeUsers{user: domain.User{ID: 1, Email: "a@b.c"}},
		&fakeProfiles{prefs: prefs, daily: domain.DailyProgress{Date: "2026-12-09", XPEarned: 5}},
		fakeStats{stats: domain.LearnerStats{UserID: 1, Lives: 5, MaxLives: 5}},
	)

	_, body := getProfile(t, handler)
	if body.Today.Date != "2026-12-09" {
		t.Errorf("today.date: получили %q", body.Today.Date)
	}
	if body.Today.XPEarned != 5 {
		t.Errorf("today.xp_earned: ждали 5, получили %d", body.Today.XPEarned)
	}
	if body.Today.GoalXP != 10 {
		t.Errorf("today.goal_xp: цель берётся из настроек, получили %d", body.Today.GoalXP)
	}
	if body.Today.GoalMet {
		t.Error("today.goal_met: 5 из 10 — цель не выполнена")
	}
}

func TestGetProfileMarksGoalMet(t *testing.T) {
	prefs := domain.DefaultProfilePrefs()
	prefs.DailyGoal = 10
	prefs.Timezone = "Asia/Almaty"

	handler := handlerWithProfile(
		fakeUsers{user: domain.User{ID: 1, Email: "a@b.c"}},
		&fakeProfiles{prefs: prefs, daily: domain.DailyProgress{Date: "2026-12-09", XPEarned: 15}},
		fakeStats{stats: domain.LearnerStats{UserID: 1, Lives: 5, MaxLives: 5}},
	)

	_, body := getProfile(t, handler)
	if !body.Today.GoalMet {
		t.Errorf("15 из 10 — цель должна быть выполнена, получили %+v", body.Today)
	}
}

func TestGetProfileAnswers404ForMissingUser(t *testing.T) {
	handler := handlerWithProfile(
		fakeUsers{err: domain.ErrNotFound},
		&fakeProfiles{prefs: domain.DefaultProfilePrefs()},
		fakeStats{},
	)

	rec, _ := getProfile(t, handler)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("ждали 404, получили %d", rec.Code)
	}
}
