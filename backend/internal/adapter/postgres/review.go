package postgres

import (
	"context"
	"database/sql"
	"time"

	"github.com/madiaslanov/qazTil/internal/domain"
)

// ReviewRepo stores review items (Leitner boxes) and the answers given in review.
type ReviewRepo struct {
	db *sql.DB
}

func NewReviewRepo(db *sql.DB) *ReviewRepo {
	return &ReviewRepo{db: db}
}

const reviewColumns = `id, user_id, source, exercise_id, word_id, box, due_at`

func scanReview(row interface{ Scan(...any) error }) (domain.ReviewItem, error) {
	var (
		item     domain.ReviewItem
		source   string
		exercise sql.NullInt64
		word     sql.NullInt64
	)
	if err := row.Scan(&item.ID, &item.UserID, &source, &exercise, &word, &item.Box, &item.DueAt); err != nil {
		return domain.ReviewItem{}, err
	}
	item.Source = domain.ReviewSource(source)
	if exercise.Valid {
		item.ExerciseID = &exercise.Int64
	}
	if word.Valid {
		item.WordID = &word.Int64
	}
	return item, nil
}

// Add puts an item in review. An item already there goes back to the first box
// and becomes due again: the learner just showed they forgot it.
func (r *ReviewRepo) Add(ctx context.Context, item domain.ReviewItem) (domain.ReviewItem, error) {
	conflict := `(user_id, exercise_id) WHERE exercise_id IS NOT NULL`
	if item.WordID != nil {
		conflict = `(user_id, word_id) WHERE word_id IS NOT NULL`
	}
	row := r.db.QueryRowContext(ctx, `
		INSERT INTO review_items (user_id, source, exercise_id, word_id, box, due_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT `+conflict+` DO UPDATE
		SET box = EXCLUDED.box, due_at = LEAST(review_items.due_at, EXCLUDED.due_at)
		RETURNING `+reviewColumns,
		item.UserID, string(item.Source), item.ExerciseID, item.WordID, item.Box, item.DueAt.UTC())
	return scanReview(row)
}

func (r *ReviewRepo) Get(ctx context.Context, userID, itemID int64) (domain.ReviewItem, error) {
	item, err := scanReview(r.db.QueryRowContext(ctx, `
		SELECT `+reviewColumns+` FROM review_items WHERE id = $1 AND user_id = $2`, itemID, userID))
	if err != nil {
		return domain.ReviewItem{}, mapErr(err)
	}
	return item, nil
}

// Due lists items whose time has come, the most overdue first.
func (r *ReviewRepo) Due(ctx context.Context, userID int64, now time.Time, limit int) ([]domain.ReviewItem, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT `+reviewColumns+`
		FROM review_items
		WHERE user_id = $1 AND due_at <= $2
		ORDER BY due_at, id
		LIMIT $3`, userID, now.UTC(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.ReviewItem{}
	for rows.Next() {
		item, err := scanReview(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *ReviewRepo) CountDue(ctx context.Context, userID int64, now time.Time) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM review_items WHERE user_id = $1 AND due_at <= $2`, userID, now.UTC()).Scan(&n)
	return n, err
}

func (r *ReviewRepo) Answer(ctx context.Context, item domain.ReviewItem, accepted bool, now time.Time) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer rollback(tx)
	if _, err := tx.ExecContext(ctx, `
		UPDATE review_items SET box = $3, due_at = $4
		WHERE id = $1 AND user_id = $2`,
		item.ID, item.UserID, item.Box, item.DueAt.UTC()); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO review_answers (user_id, item_id, correct, created_at)
		VALUES ($1, $2, $3, $4)`, item.UserID, item.ID, accepted, now.UTC()); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *ReviewRepo) WordBoxes(ctx context.Context, userID int64) (map[int64]int, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT word_id, box FROM review_items WHERE user_id = $1 AND word_id IS NOT NULL`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]int{}
	for rows.Next() {
		var id int64
		var box int
		if err := rows.Scan(&id, &box); err != nil {
			return nil, err
		}
		out[id] = box
	}
	return out, rows.Err()
}

type queryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// practice counts the latest review answers given after the last earned life.
func practice(ctx context.Context, q queryer, userID int64) (domain.PracticeScore, error) {
	var score domain.PracticeScore
	err := q.QueryRowContext(ctx, `
		SELECT COUNT(*), COUNT(*) FILTER (WHERE correct)
		FROM (
			SELECT a.correct
			FROM review_answers a
			WHERE a.user_id = $1
			  AND a.created_at > COALESCE(
				(SELECT life_earned_at FROM learner_stats WHERE user_id = $1),
				'-infinity'::timestamptz)
			ORDER BY a.created_at DESC
			LIMIT $2
		) recent`, userID, domain.PracticeWindow).Scan(&score.Total, &score.Correct)
	return score, err
}

func (r *ReviewRepo) Practice(ctx context.Context, userID int64) (domain.PracticeScore, error) {
	return practice(ctx, r.db, userID)
}

// EarnLife gives one life back for practice: the latest review answers since
// the last earned life must be good enough, and not more than once per
// LifeRecovery.
func (r *ReviewRepo) EarnLife(ctx context.Context, userID int64, now time.Time) (domain.LearnerStats, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.LearnerStats{}, err
	}
	defer rollback(tx)

	stats, err := lockStats(ctx, tx, userID)
	if err != nil {
		return domain.LearnerStats{}, err
	}
	stats = stats.Regenerated(now)
	if stats.Lives >= domain.MaxLives {
		return domain.LearnerStats{}, domain.ErrLivesFull
	}
	var earnedAt sql.NullTime
	if err := tx.QueryRowContext(ctx, `SELECT life_earned_at FROM learner_stats WHERE user_id = $1`, userID).Scan(&earnedAt); err != nil {
		return domain.LearnerStats{}, err
	}
	if earnedAt.Valid && now.Sub(earnedAt.Time) < domain.LifeRecovery {
		return domain.LearnerStats{}, domain.ErrTooSoon
	}
	score, err := practice(ctx, tx, userID)
	if err != nil {
		return domain.LearnerStats{}, err
	}
	if !score.Earns() {
		return domain.LearnerStats{}, domain.ErrPracticeNeeded
	}
	stats.Lives++
	if stats.Lives >= domain.MaxLives {
		stats.Lives = domain.MaxLives
		stats.NextLifeAt = nil
	}
	if err := saveStats(ctx, tx, stats); err != nil {
		return domain.LearnerStats{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE learner_stats SET life_earned_at = $2 WHERE user_id = $1`, userID, now.UTC()); err != nil {
		return domain.LearnerStats{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.LearnerStats{}, err
	}
	return stats, nil
}

// Summary splits review items into shelves for the «memory boxes» chart:
// new (never answered in review), then 1 / 3 / 7 days by box, and 14+ for the
// last two boxes. Recent lists the newest items.
func (r *ReviewRepo) Summary(ctx context.Context, userID int64, recent int) (domain.ReviewSummary, error) {
	out := domain.ReviewSummary{Shelves: []domain.ReviewShelf{
		{Key: "new"}, {Key: "1d"}, {Key: "3d"}, {Key: "7d"}, {Key: "14d"},
	}}
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			CASE
				WHEN NOT EXISTS (SELECT 1 FROM review_answers a WHERE a.item_id = i.id) THEN 'new'
				WHEN i.box = 1 THEN '1d'
				WHEN i.box = 2 THEN '3d'
				WHEN i.box = 3 THEN '7d'
				ELSE '14d'
			END AS shelf,
			COUNT(*)
		FROM review_items i
		WHERE i.user_id = $1
		GROUP BY 1`, userID)
	if err != nil {
		return domain.ReviewSummary{}, err
	}
	counts := map[string]int{}
	for rows.Next() {
		var key string
		var n int
		if err := rows.Scan(&key, &n); err != nil {
			rows.Close()
			return domain.ReviewSummary{}, err
		}
		counts[key] = n
		out.Total += n
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return domain.ReviewSummary{}, err
	}
	for i := range out.Shelves {
		out.Shelves[i].Count = counts[out.Shelves[i].Key]
	}

	items, err := r.db.QueryContext(ctx, `
		SELECT `+reviewColumns+`
		FROM review_items
		WHERE user_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2`, userID, recent)
	if err != nil {
		return domain.ReviewSummary{}, err
	}
	defer items.Close()
	out.Recent = []domain.ReviewItem{}
	for items.Next() {
		item, err := scanReview(items)
		if err != nil {
			return domain.ReviewSummary{}, err
		}
		out.Recent = append(out.Recent, item)
	}
	return out, items.Err()
}
