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
}
