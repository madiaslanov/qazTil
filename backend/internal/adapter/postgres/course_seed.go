package postgres

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

type courseWord struct {
	kazakh        string
	russian       string
	transcription string
}

type seedItem struct {
	id   string
	text string
}

type courseExercise struct {
	kind   string
	prompt string
	// answer is the key: a line for choice and translate, item ids for the rest.
	answer  string
	options []string
	// pairsLeft and pairsRight belong to a match exercise. The key is built
	// from pairs: each left id is joined to the right id next to it.
	pairsLeft  []seedItem
	pairsRight []seedItem
	pairs      [][2]string
	// tiles and order belong to an assemble exercise.
	tiles []seedItem
	order []string
	// speaker and hint belong to a dialogue: who talks, and what the line means.
	// goal is what the learner must say, help an optional nudge, and replies
	// are the accepted answers as plain lines; tiles and variants are built
	// from them once all scenes are known.
	speaker  string
	hint     string
	goal     string
	help     string
	replies  []string
	variants [][]string
	// audio is the Kazakh line a listening exercise plays aloud.
	audio string
}

// payload builds the client-visible part and the stored key for one exercise.
func (e courseExercise) payload() (string, string, error) {
	out := map[string]any{}
	key := e.answer
	if e.audio != "" {
		out["audio"] = e.audio
	}
	switch e.kind {
	case "choice", "listen_choice":
		if len(e.options) > 0 && len(e.pairsLeft) == 0 {
			items := make([]seedItem, 0, len(e.options))
			for i, text := range e.options {
				items = append(items, seedItem{id: fmt.Sprintf("o%d", i+1), text: text})
			}
			out["options"] = jsonItems(items)
			// The key moves from the line itself to the id holding it, so the
			// client answers with an id and never has to send the text back.
			for _, item := range items {
				if item.text == e.answer {
					key = item.id
					break
				}
			}
		}
	case "match":
		out["pairs_left"] = jsonItems(e.pairsLeft)
		out["pairs_right"] = jsonItems(e.pairsRight)
		raw, err := json.Marshal(e.pairs)
		if err != nil {
			return "", "", err
		}
		key = string(raw)
	case "assemble", "listen_assemble", "dialogue":
		out["tiles"] = jsonItems(e.tiles)
		order := any(e.order)
		if e.kind == "dialogue" {
			out["speaker"] = e.speaker
			out["hint"] = e.hint
			out["goal"] = e.goal
			if e.help != "" {
				out["help"] = e.help
			}
			order = e.variants
		}
		raw, err := json.Marshal(order)
		if err != nil {
			return "", "", err
		}
		key = string(raw)
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return "", "", err
	}
	return string(raw), key, nil
}

func jsonItems(items []seedItem) []map[string]string {
	out := make([]map[string]string, 0, len(items))
	for _, item := range items {
		out = append(out, map[string]string{"id": item.id, "text": item.text})
	}
	return out
}

type courseLesson struct {
	titleKK     string
	titleRU     string
	description string
	exercises   []courseExercise
}

type courseSituation struct {
	slug        string
	titleKK     string
	titleRU     string
	description string
	// level is where in the course this unit sits, and topic is the learner
	// motivation it serves. Both come from the onboarding answers.
	level string
	topic string
	// intro marks the optional starting module.
	intro   bool
	words   []courseWord
	lessons []courseLesson
}

// defaulted returns fallback for an empty value.
func defaulted(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

// courseLockKey serializes course seeding between instances that start at the
// same time (a deploy overlapping with a restart).
const courseLockKey = 7_104_001

// courseHash fingerprints the course as it is written in code. Any edit to the
// lessons, the exercises or their keys changes it, so nobody has to remember
// to bump a version by hand.
func courseHash() string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%#v", courseStarter)))
	return hex.EncodeToString(sum[:])
}

// SeedCourse keeps the stored course equal to the one written in code.
//
// When the fingerprint of the code differs from the one stored (or none is
// stored), the course is synced in place rather than rebuilt:
//   - a situation is matched by slug, its unit by situation;
//   - a lesson is matched by its Kazakh title in the unit, an exercise by its
//     position in the lesson.
//
// Matched rows keep their ids and are updated, new ones are inserted, and
// only rows the code no longer has are deleted. Attempts on kept exercises
// therefore survive, and lessons already finished stay finished
// (lesson_completions), even when exercises are added to them.
//
// It reports whether anything was written. The work runs in one transaction
// under an advisory lock, so a failure leaves the old course in place and two
// instances starting together do not seed twice.
func SeedCourse(ctx context.Context, db *sql.DB) (bool, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer rollback(tx)

	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, courseLockKey); err != nil {
		return false, err
	}
	want := courseHash()
	var stored string
	err = tx.QueryRowContext(ctx, `SELECT value FROM course_meta WHERE key = 'course_hash'`).Scan(&stored)
	if err != nil && err != sql.ErrNoRows {
		return false, err
	}
	if stored == want {
		return false, nil
	}

	slugs := make([]string, 0, len(courseStarter))
	for i, situation := range courseStarter {
		slugs = append(slugs, situation.slug)
		situationID, err := syncSituation(ctx, tx, situation, i+1)
		if err != nil {
			return false, err
		}
		if err := syncWords(ctx, tx, situationID, situation.words); err != nil {
			return false, err
		}
		unitID, err := syncUnit(ctx, tx, situationID, situation, i+1)
		if err != nil {
			return false, err
		}
		if err := syncLessons(ctx, tx, unitID, situation.lessons); err != nil {
			return false, err
		}
	}
	// Ситуации, которых больше нет в коде, уходят вместе со своим курсом.
	if _, err := tx.ExecContext(ctx, `DELETE FROM situations WHERE slug <> ALL($1)`, slugs); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO course_meta (key, value) VALUES ('course_hash', $1)
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`, want); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func syncSituation(ctx context.Context, tx *sql.Tx, situation courseSituation, position int) (int64, error) {
	var id int64
	err := tx.QueryRowContext(ctx, `
		INSERT INTO situations (slug, title_kk, title_ru, description, position)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (slug) DO UPDATE
		SET title_kk = EXCLUDED.title_kk,
		    title_ru = EXCLUDED.title_ru,
		    description = EXCLUDED.description,
		    position = EXCLUDED.position
		RETURNING id`,
		situation.slug, situation.titleKK, situation.titleRU, situation.description, position).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("seed situation %s: %w", situation.slug, err)
	}
	return id, nil
}

// syncWords replaces the word list: nothing points at situation words.
func syncWords(ctx context.Context, tx *sql.Tx, situationID int64, words []courseWord) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM situation_words WHERE situation_id = $1`, situationID); err != nil {
		return err
	}
	for i, word := range words {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO situation_words (situation_id, kazakh, russian, transcription, position)
			VALUES ($1, $2, $3, $4, $5)`,
			situationID, word.kazakh, word.russian, word.transcription, i+1); err != nil {
			return fmt.Errorf("seed situation word %s: %w", word.kazakh, err)
		}
	}
	return nil
}

func syncUnit(ctx context.Context, tx *sql.Tx, situationID int64, situation courseSituation, position int) (int64, error) {
	level := defaulted(situation.level, "A0")
	topic := defaulted(situation.topic, "life")
	var id int64
	err := tx.QueryRowContext(ctx, `SELECT id FROM units WHERE situation_id = $1 ORDER BY id LIMIT 1`, situationID).Scan(&id)
	switch {
	case err == sql.ErrNoRows:
		id, err = insertID(ctx, tx, `
			INSERT INTO units (situation_id, title_kk, title_ru, description, position, level, topic, intro)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			situationID, situation.titleKK, situation.titleRU, situation.description, position, level, topic, situation.intro)
	case err == nil:
		_, err = tx.ExecContext(ctx, `
			UPDATE units
			SET title_kk = $2, title_ru = $3, description = $4, position = $5, level = $6, topic = $7, intro = $8
			WHERE id = $1`,
			id, situation.titleKK, situation.titleRU, situation.description, position, level, topic, situation.intro)
	}
	if err != nil {
		return 0, fmt.Errorf("seed unit %s: %w", situation.slug, err)
	}
	return id, nil
}

// existingIDs lists child ids ordered by position: the n-th id is the row the
// code's n-th item is matched with.
func existingIDs(ctx context.Context, tx *sql.Tx, query string, parentID int64) ([]int64, error) {
	rows, err := tx.QueryContext(ctx, query, parentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// syncLessons matches lessons by their Kazakh title inside the unit, not by
// position: lessons can be inserted, reordered or removed and every learner's
// answers stay with the right lesson. The title is the key — renaming a
// lesson in code starts it afresh.
func syncLessons(ctx context.Context, tx *sql.Tx, unitID int64, lessons []courseLesson) error {
	rows, err := tx.QueryContext(ctx, `SELECT id, title_kk FROM lessons WHERE unit_id = $1 ORDER BY position, id`, unitID)
	if err != nil {
		return err
	}
	byTitle := map[string]int64{}
	var stale []int64
	for rows.Next() {
		var id int64
		var title string
		if err := rows.Scan(&id, &title); err != nil {
			rows.Close()
			return err
		}
		if _, dup := byTitle[title]; dup {
			stale = append(stale, id)
			continue
		}
		byTitle[title] = id
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	kept := map[int64]bool{}
	for i, lesson := range lessons {
		lessonID, ok := byTitle[lesson.titleKK]
		if ok {
			_, err = tx.ExecContext(ctx, `
				UPDATE lessons SET title_ru = $2, description = $3, position = $4
				WHERE id = $1`,
				lessonID, lesson.titleRU, lesson.description, i+1)
		} else {
			lessonID, err = insertID(ctx, tx, `
				INSERT INTO lessons (unit_id, title_kk, title_ru, description, position)
				VALUES ($1, $2, $3, $4, $5)`,
				unitID, lesson.titleKK, lesson.titleRU, lesson.description, i+1)
		}
		if err != nil {
			return fmt.Errorf("seed lesson %s: %w", lesson.titleKK, err)
		}
		kept[lessonID] = true
		if err := syncExercises(ctx, tx, lessonID, lesson.exercises); err != nil {
			return err
		}
	}
	for _, id := range byTitle {
		if !kept[id] {
			stale = append(stale, id)
		}
	}
	if len(stale) > 0 {
		if _, err := tx.ExecContext(ctx, `DELETE FROM lessons WHERE id = ANY($1)`, stale); err != nil {
			return err
		}
	}
	return nil
}

func syncExercises(ctx context.Context, tx *sql.Tx, lessonID int64, exercises []courseExercise) error {
	ids, err := existingIDs(ctx, tx, `SELECT id FROM exercises WHERE lesson_id = $1 ORDER BY position, id`, lessonID)
	if err != nil {
		return err
	}
	for j, exercise := range exercises {
		if exercise.options == nil {
			exercise.options = []string{}
		}
		raw, err := json.Marshal(exercise.options)
		if err != nil {
			return err
		}
		payload, key, err := exercise.payload()
		if err != nil {
			return fmt.Errorf("seed exercise %s: %w", exercise.prompt, err)
		}
		if j < len(ids) {
			_, err = tx.ExecContext(ctx, `
				UPDATE exercises
				SET kind = $2, prompt = $3, answer = $4, options_json = $5, position = $6, payload = $7
				WHERE id = $1`,
				ids[j], exercise.kind, exercise.prompt, key, string(raw), j+1, payload)
		} else {
			_, err = tx.ExecContext(ctx, `
				INSERT INTO exercises (lesson_id, kind, prompt, answer, options_json, position, payload)
				VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				lessonID, exercise.kind, exercise.prompt, key, string(raw), j+1, payload)
		}
		if err != nil {
			return fmt.Errorf("seed exercise %s: %w", exercise.prompt, err)
		}
	}
	if len(ids) > len(exercises) {
		if _, err := tx.ExecContext(ctx, `DELETE FROM exercises WHERE id = ANY($1)`, ids[len(exercises):]); err != nil {
			return err
		}
	}
	return nil
}

// Путь идёт от A0 к A1: сначала бытовые ситуации, затем работа и учёба.
// Путь секциями по уровням: A0 · основы, A1 · бытовые ситуации, A2 · разговоры.
var courseStarter = func() []courseSituation {
	out := []courseSituation{courseIntro, courseNumbers, courseSelf}
	out = append(out, courseLife...)
	out = append(out, courseFamily, courseTime)
	return append(out, courseWork, courseStudy, coursePhone, courseDoctor, courseFlat, courseInterview)
}()
