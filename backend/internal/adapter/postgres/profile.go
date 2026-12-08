package postgres

import (
	"context"
	"database/sql"
	"time"

	"github.com/madiaslanov/qazTil/internal/domain"
)

type ProfileRepo struct {
	db *sql.DB
}

func NewProfileRepo(db *sql.DB) *ProfileRepo {
	return &ProfileRepo{db: db}
}

func (r *ProfileRepo) Get(ctx context.Context, userID int64) (domain.ProfilePrefs, error) {
	defaults := domain.DefaultProfilePrefs()
	if _, err := r.db.ExecContext(ctx, `
		INSERT INTO learner_profiles (user_id, daily_goal, level, motivation)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id) DO NOTHING`,
		userID, defaults.DailyGoal, string(defaults.Level), string(defaults.Motivation)); err != nil {
		return domain.ProfilePrefs{}, err
	}

	var prefs domain.ProfilePrefs
	var level, motivation, voice string
	var onboardedAt sql.NullTime
	err := r.db.QueryRowContext(ctx, `
		SELECT daily_goal, level, motivation, timezone, voice, speech_rate, autoplay, ui_sounds, onboarded_at
		FROM learner_profiles
		WHERE user_id = $1`, userID).
		Scan(&prefs.DailyGoal, &level, &motivation, &prefs.Timezone, &voice,
			&prefs.SpeechRate, &prefs.Autoplay, &prefs.UISounds, &onboardedAt)
	if err != nil {
		return domain.ProfilePrefs{}, mapErr(err)
	}
	prefs.Level = domain.Level(level)
	prefs.Motivation = domain.Motivation(motivation)
	prefs.Voice = domain.Voice(voice)
	prefs.Onboarded = onboardedAt.Valid
	return prefs, nil
}

// Save stores the prefs. It stamps the moment onboarding finished only when
// the caller says the learner actually chose something: registration saves
// defaults for everyone, and that must not count as having been onboarded.
// Once stamped, the moment never moves — changing a daily goal later does not
// make the learner newly onboarded.
func (r *ProfileRepo) Save(ctx context.Context, userID int64, prefs domain.ProfilePrefs) error {
	timezone := prefs.Timezone
	if timezone == "" {
		timezone = domain.DefaultTimezone
	}
	voice := prefs.Voice
	if voice == "" {
		voice = domain.DefaultVoice
	}
	rate := prefs.SpeechRate
	if rate == 0 {
		rate = domain.SpeechRateNormal
	}
	var stamp any
	if prefs.Onboarded {
		stamp = time.Now().UTC()
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO learner_profiles (user_id, daily_goal, level, motivation, timezone, voice,
			speech_rate, autoplay, ui_sounds, onboarded_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (user_id) DO UPDATE
		SET daily_goal = EXCLUDED.daily_goal,
		    level = EXCLUDED.level,
		    motivation = EXCLUDED.motivation,
		    timezone = EXCLUDED.timezone,
		    voice = EXCLUDED.voice,
		    speech_rate = EXCLUDED.speech_rate,
		    autoplay = EXCLUDED.autoplay,
		    ui_sounds = EXCLUDED.ui_sounds,
		    onboarded_at = COALESCE(learner_profiles.onboarded_at, EXCLUDED.onboarded_at)`,
		userID, prefs.DailyGoal, string(prefs.Level), string(prefs.Motivation), timezone, string(voice),
		rate, prefs.Autoplay, prefs.UISounds, stamp)
	return err
}

// Daily counts what the learner earned inside their own day. XP is awarded for
// the first correct attempt on an exercise, so the same attempts that drive the
// stats drive this count, and no extra table is needed.
func (r *ProfileRepo) Daily(ctx context.Context, userID int64, zone string, now time.Time) (domain.DailyProgress, error) {
	if zone == "" {
		zone = domain.DefaultTimezone
	}
	var xp int
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(CASE WHEN firsts.hint_used THEN $4::int ELSE $5::int END), 0)
		FROM (
			SELECT DISTINCT ON (exercise_id) correct, hint_used, created_at
			FROM attempts
			WHERE user_id = $1
			ORDER BY exercise_id, created_at
		) AS firsts
		WHERE firsts.correct
		  AND (firsts.created_at AT TIME ZONE $2)::date = ($3 AT TIME ZONE $2)::date`,
		userID, zone, now.UTC(), domain.XPPerHintedCorrect, domain.XPPerFirstCorrect).Scan(&xp)
	if err != nil {
		return domain.DailyProgress{}, err
	}
	var day string
	if err := r.db.QueryRowContext(ctx,
		`SELECT to_char(($1 AT TIME ZONE $2)::date, 'YYYY-MM-DD')`, now.UTC(), zone).Scan(&day); err != nil {
		return domain.DailyProgress{}, err
	}
	return domain.DailyProgress{Date: day, XPEarned: xp}, nil
}

// Activity groups XP (first correct attempts, as in Daily) and finished
// lessons by the learner's own date.
func (r *ProfileRepo) Activity(ctx context.Context, userID int64, zone string, from time.Time) ([]domain.DayActivity, error) {
	if zone == "" {
		zone = domain.DefaultTimezone
	}
	rows, err := r.db.QueryContext(ctx, `
		WITH firsts AS (
			SELECT DISTINCT ON (exercise_id) correct, hint_used, created_at
			FROM attempts
			WHERE user_id = $1
			ORDER BY exercise_id, created_at
		), xp AS (
			SELECT (created_at AT TIME ZONE $2)::date AS day,
				SUM(CASE WHEN hint_used THEN $4::int ELSE $5::int END) AS xp
			FROM firsts
			WHERE correct
			GROUP BY 1
		), lessons AS (
			SELECT (completed_at AT TIME ZONE $2)::date AS day, COUNT(*) AS lessons
			FROM lesson_completions
			WHERE user_id = $1
			GROUP BY 1
		)
		SELECT to_char(COALESCE(xp.day, lessons.day), 'YYYY-MM-DD'),
			COALESCE(xp.xp, 0), COALESCE(lessons.lessons, 0)
		FROM xp FULL JOIN lessons ON lessons.day = xp.day
		WHERE COALESCE(xp.day, lessons.day) >= $3::date
		ORDER BY 1`,
		userID, zone, from.Format(time.DateOnly), domain.XPPerHintedCorrect, domain.XPPerFirstCorrect)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.DayActivity{}
	for rows.Next() {
		var day domain.DayActivity
		if err := rows.Scan(&day.Date, &day.XP, &day.Lessons); err != nil {
			return nil, err
		}
		out = append(out, day)
	}
	return out, rows.Err()
}

func (r *ProfileRepo) LessonDays(ctx context.Context, userID int64, zone string) ([]string, error) {
	if zone == "" {
		zone = domain.DefaultTimezone
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT to_char((completed_at AT TIME ZONE $2)::date, 'YYYY-MM-DD')
		FROM lesson_completions
		WHERE user_id = $1`, userID, zone)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var day string
		if err := rows.Scan(&day); err != nil {
			return nil, err
		}
		out = append(out, day)
	}
	return out, rows.Err()
}
