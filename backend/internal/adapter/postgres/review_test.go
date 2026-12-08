package postgres_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/madiaslanov/qazTil/internal/adapter/postgres"
	"github.com/madiaslanov/qazTil/internal/domain"
	"github.com/madiaslanov/qazTil/internal/usecase"
)

func TestReviewFlow(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	if err := postgres.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err := postgres.Seed(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err := postgres.SeedCourse(ctx, db); err != nil {
		t.Fatal(err)
	}
	var userID int64
	if err := db.QueryRowContext(ctx, `INSERT INTO users (email, password_hash) VALUES ('rev@b.c', 'x') RETURNING id`).Scan(&userID); err != nil {
		t.Fatal(err)
	}

	course := postgres.NewCourseRepo(db)
	learner := postgres.NewLearnerRepo(db)
	reviewsRepo := postgres.NewReviewRepo(db)
	attempts := usecase.NewAttemptService(course, learner, postgres.NewCourseProgressRepo(db)).WithReview(reviewsRepo)
	reviews := usecase.NewReviewService(reviewsRepo, course, postgres.NewWordRepo(db))

	// Ошибка в уроке уходит в повторение.
	var exerciseID int64
	if err := db.QueryRowContext(ctx, `SELECT id FROM exercises WHERE kind = 'choice' ORDER BY id LIMIT 1`).Scan(&exerciseID); err != nil {
		t.Fatal(err)
	}
	exercise, err := course.GetExercise(ctx, exerciseID)
	if err != nil {
		t.Fatal(err)
	}
	payload, _ := exercise.DecodePayload()
	var wrongID string
	for _, option := range payload.Options {
		if option.ID != exercise.Answer {
			wrongID = option.ID
			break
		}
	}
	if result, err := attempts.Answer(ctx, userID, exerciseID, domain.ExerciseAnswer{OptionID: wrongID}, false); err != nil || result.Verdict != domain.VerdictWrong {
		t.Fatalf("lesson answer = %+v err=%v", result, err)
	}
	session, err := reviews.Due(ctx, userID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if session.DueCount != 1 || len(session.Cards) != 1 || session.Cards[0].Item.Source != domain.ReviewMistake {
		t.Fatalf("session = %+v", session)
	}

	// Верный ответ поднимает карточку во вторую коробку, и она больше не к сроку.
	item := session.Cards[0].Item
	answered, err := reviews.Answer(ctx, userID, item.ID, domain.ExerciseAnswer{OptionID: exercise.Answer})
	if err != nil || answered.Item.Box != 2 || !answered.Judgement.Verdict.Accepted() {
		t.Fatalf("review answer = %+v err=%v", answered, err)
	}
	if session, _ = reviews.Due(ctx, userID, 0); session.DueCount != 0 {
		t.Fatalf("после верного ответа к сроку %d", session.DueCount)
	}

	// Слово из словаря: карточка выбора перевода, ответ — id слова.
	var wordID int64
	if err := db.QueryRowContext(ctx, `SELECT id FROM words ORDER BY id LIMIT 1`).Scan(&wordID); err != nil {
		t.Fatal(err)
	}
	if _, err := reviews.AddWord(ctx, userID, wordID); err != nil {
		t.Fatal(err)
	}
	session, err = reviews.Due(ctx, userID, 0)
	if err != nil || len(session.Cards) != 1 {
		t.Fatalf("word session = %+v err=%v", session, err)
	}
	card := session.Cards[0]
	if card.Exercise.Kind != domain.ExerciseChoice || !strings.HasPrefix(card.Exercise.Answer, "w") {
		t.Fatalf("word card = %+v", card.Exercise)
	}
	statuses, err := reviews.WordStatuses(ctx, userID)
	if err != nil || statuses[wordID] != domain.WordLearning {
		t.Fatalf("statuses = %v err=%v", statuses, err)
	}

	// Жизнь за практику: полные жизни не пополняются (ошибка в уроке сняла
	// одну, возвращаем её).
	if _, err := db.ExecContext(ctx, `UPDATE learner_stats SET lives = 5, next_life_at = NULL WHERE user_id = $1`, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := reviews.EarnLife(ctx, userID); !errors.Is(err, domain.ErrLivesFull) {
		t.Fatalf("full lives err = %v", err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE learner_stats SET lives = 0, next_life_at = $2 WHERE user_id = $1`, userID, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := reviews.EarnLife(ctx, userID); !errors.Is(err, domain.ErrPracticeNeeded) {
		t.Fatalf("no practice err = %v", err)
	}
	for i := 0; i < domain.PracticeWindow; i++ {
		option := card.Exercise.Answer
		if i < domain.PracticeWindow-domain.PracticeNeeded {
			option = "w0"
		}
		if _, err := reviews.Answer(ctx, userID, card.Item.ID, domain.ExerciseAnswer{OptionID: option}); err != nil {
			t.Fatal(err)
		}
	}
	stats, err := reviews.EarnLife(ctx, userID)
	if err != nil || stats.Lives != 1 {
		t.Fatalf("earn = %+v err=%v", stats, err)
	}
	if _, err := reviews.EarnLife(ctx, userID); !errors.Is(err, domain.ErrTooSoon) {
		t.Fatalf("second earn err = %v", err)
	}
	// Сводка: две карточки (ошибка и слово), обе уже отвечали, у обеих есть текст.
	summary, err := reviews.Summary(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Total != 2 || len(summary.Recent) != 2 {
		t.Fatalf("summary = %+v", summary)
	}
	for _, line := range summary.Recent {
		if line.Gloss.Kazakh == "" || line.Gloss.Russian == "" {
			t.Fatalf("пустая строка в сводке: %+v", line)
		}
	}
	shelved := 0
	for _, shelf := range summary.Shelves {
		shelved += shelf.Count
	}
	if shelved != 2 || summary.Shelves[0].Key != "new" || summary.Shelves[0].Count != 0 {
		t.Fatalf("shelves = %+v", summary.Shelves)
	}
}

func TestActivityByLearnerDay(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	if err := postgres.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err := postgres.SeedCourse(ctx, db); err != nil {
		t.Fatal(err)
	}
	var userID int64
	if err := db.QueryRowContext(ctx, `INSERT INTO users (email, password_hash) VALUES ('act@b.c', 'x') RETURNING id`).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	// 20:00 UTC 8 декабря — это уже 9 декабря в Алматы (UTC+5).
	at := time.Date(2026, 12, 8, 20, 0, 0, 0, time.UTC)
	rows, err := db.QueryContext(ctx, `SELECT id, lesson_id FROM exercises WHERE lesson_id = (SELECT MIN(lesson_id) FROM exercises) ORDER BY position`)
	if err != nil {
		t.Fatal(err)
	}
	type ex struct{ id, lesson int64 }
	var list []ex
	for rows.Next() {
		var e ex
		if err := rows.Scan(&e.id, &e.lesson); err != nil {
			t.Fatal(err)
		}
		list = append(list, e)
	}
	rows.Close()
	learner := postgres.NewLearnerRepo(db)
	for i, e := range list {
		if err := learner.Apply(ctx, userID, e.id, e.lesson, true, i == 0, at); err != nil {
			t.Fatal(err)
		}
	}
	profiles := postgres.NewProfileRepo(db)
	days, err := profiles.Activity(ctx, userID, "Asia/Almaty", time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	wantXP := domain.XPPerHintedCorrect + (len(list)-1)*domain.XPPerFirstCorrect
	if len(days) != 1 || days[0].Date != "2026-12-09" || days[0].XP != wantXP || days[0].Lessons != 1 {
		t.Fatalf("days = %+v, want XP %d", days, wantXP)
	}
	lessonDays, err := profiles.LessonDays(ctx, userID, "Asia/Almaty")
	if err != nil || len(lessonDays) != 1 || lessonDays[0] != "2026-12-09" {
		t.Fatalf("lesson days = %v err=%v", lessonDays, err)
	}
}

func TestIntroModuleIsOptionalPastA0(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	if err := postgres.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err := postgres.SeedCourse(ctx, db); err != nil {
		t.Fatal(err)
	}
	profiles := postgres.NewProfileRepo(db)
	paths := usecase.NewPathService(postgres.NewCourseRepo(db), postgres.NewCourseProgressRepo(db), postgres.NewLearnerRepo(db)).WithProfiles(profiles)
	newUser := func(email string, level domain.Level) int64 {
		t.Helper()
		var id int64
		if err := db.QueryRowContext(ctx, `INSERT INTO users (email, password_hash) VALUES ($1, 'x') RETURNING id`, email).Scan(&id); err != nil {
			t.Fatal(err)
		}
		prefs := domain.DefaultProfilePrefs()
		prefs.Level = level
		if err := profiles.Save(ctx, id, prefs); err != nil {
			t.Fatal(err)
		}
		return id
	}
	firstState := func(path domain.LearningPath) (bool, string) {
		return path.Units[0].Intro, path.Units[0].Lessons[0].State
	}

	// Новичок A0 начинает с вводного модуля.
	fresh, err := paths.Get(ctx, newUser("a0@b.c", domain.LevelA0))
	if err != nil {
		t.Fatal(err)
	}
	if intro, state := firstState(fresh); !intro || state != domain.PathCurrent {
		t.Fatalf("A0: intro=%v state=%s", intro, state)
	}

	// A1 — модули A0 открыты по желанию, текущий урок — первый в секции A1.
	a1, err := paths.Get(ctx, newUser("a1@b.c", domain.LevelA1))
	if err != nil {
		t.Fatal(err)
	}
	var firstA1 int64
	for _, unit := range a1.Units {
		if unit.Level == "A1" {
			firstA1 = unit.Lessons[0].ID
			break
		}
		for _, lesson := range unit.Lessons {
			if lesson.State != domain.PathOpen {
				t.Fatalf("A1: урок %q модуля %s = %s, ждали open", lesson.TitleRU, unit.Level, lesson.State)
			}
		}
	}
	if a1.CurrentLessonID == nil || *a1.CurrentLessonID != firstA1 {
		t.Fatalf("A1: current=%v, ждали %d", a1.CurrentLessonID, firstA1)
	}

	// Ученик A0, прошедший урок кафе до появления новых модулей A0, не
	// упирается в них: всё, что раньше его прогресса, открыто по желанию.
	old := newUser("old@b.c", domain.LevelA0)
	var cafe, cafeNext int64
	for _, unit := range fresh.Units {
		if unit.TitleRU == "В кафе" {
			cafe, cafeNext = unit.Lessons[0].ID, unit.Lessons[1].ID
		}
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO lesson_completions (user_id, lesson_id) VALUES ($1, $2)`, old, cafe); err != nil {
		t.Fatal(err)
	}
	was, err := paths.Get(ctx, old)
	if err != nil {
		t.Fatal(err)
	}
	if _, state := firstState(was); state != domain.PathOpen || was.CurrentLessonID == nil || *was.CurrentLessonID != cafeNext {
		t.Fatalf("old learner: state=%s current=%v", state, was.CurrentLessonID)
	}
}
