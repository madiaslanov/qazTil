package domain

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
)

// ReviewSource is why an item is in review.
type ReviewSource string

const (
	// ReviewMistake is a lesson exercise answered wrong.
	ReviewMistake ReviewSource = "mistake"
	// ReviewNear is a lesson exercise answered almost right.
	ReviewNear ReviewSource = "near"
	// ReviewWord is a dictionary word the learner added.
	ReviewWord ReviewSource = "word"
)

// Leitner boxes: a right answer moves an item one box up, a wrong one sends
// it back to the first. The box decides when the item is due again.
const (
	FirstBox = 1
	LastBox  = 5
)

var boxIntervals = map[int]time.Duration{
	1: 24 * time.Hour,
	2: 3 * 24 * time.Hour,
	3: 7 * 24 * time.Hour,
	4: 14 * 24 * time.Hour,
	5: 30 * 24 * time.Hour,
}

// RetryDelay brings a missed item back later in the same day.
const RetryDelay = 10 * time.Minute

// KnownBox is the box from which a word counts as known in the dictionary.
const KnownBox = 4

// ReviewItem is one thing a learner repeats: an exercise or a word.
type ReviewItem struct {
	ID         int64
	UserID     int64
	Source     ReviewSource
	ExerciseID *int64
	WordID     *int64
	Box        int
	DueAt      time.Time
}

// Answered moves the item between boxes after an answer.
func (item ReviewItem) Answered(accepted bool, now time.Time) ReviewItem {
	if !accepted {
		item.Box = FirstBox
		item.DueAt = now.Add(RetryDelay)
		return item
	}
	if item.Box < LastBox {
		item.Box++
	}
	item.DueAt = now.Add(boxIntervals[item.Box])
	return item
}

// WordStatus is how far a dictionary word has come in review.
type WordStatus string

const (
	WordNew      WordStatus = "new"
	WordLearning WordStatus = "learning"
	WordKnown    WordStatus = "known"
)

// StatusOfBox maps a review box to the dictionary status.
func StatusOfBox(box int) WordStatus {
	if box >= KnownBox {
		return WordKnown
	}
	return WordLearning
}

// ReviewCard is one due item, ready to be shown. A mistake carries its lesson
// exercise; a word becomes a generated choice card whose option ids are word
// ids, so it can be checked without storing the card.
type ReviewCard struct {
	Item     ReviewItem
	Exercise Exercise
}

// wordOptionID names a word inside a generated card.
func wordOptionID(id int64) string { return "w" + strconv.FormatInt(id, 10) }

// WordCard builds a choice card for a word: hear or read the Kazakh word and
// pick the Russian meaning among others from the same category. Odd boxes
// show the word, even ones only play it.
func WordCard(item ReviewItem, word Word, others []Word) Exercise {
	kind := ExerciseChoice
	prompt := word.Kazakh
	if item.Box%2 == 0 && Speakable(word.Kazakh) {
		kind = ExerciseListenChoice
		prompt = "Послушай и выбери перевод"
	}
	options := []ExerciseItem{{ID: wordOptionID(word.ID), Text: word.Russian}}
	for _, other := range others {
		if len(options) == 4 {
			break
		}
		if other.ID == word.ID || other.Russian == word.Russian {
			continue
		}
		options = append(options, ExerciseItem{ID: wordOptionID(other.ID), Text: other.Russian})
	}
	// Верный вариант не всегда первый: сдвиг зависит от слова и коробки.
	shift := int((word.ID + int64(item.Box)) % int64(len(options)))
	options = append(options[shift:], options[:shift]...)
	payload := ExercisePayload{Options: options}
	if kind == ExerciseListenChoice {
		payload.Audio = word.Kazakh
	}
	raw, _ := json.Marshal(payload)
	return Exercise{
		Kind:    kind,
		Prompt:  prompt,
		Answer:  wordOptionID(word.ID),
		Payload: raw,
	}
}

// Practice needed to earn a life back: PracticeWindow latest review answers,
// PracticeNeeded of them right, at most once per LifeRecovery.
const (
	PracticeWindow = 10
	PracticeNeeded = 8
)

var (
	// ErrLivesFull: there is no life to earn back.
	ErrLivesFull = errors.New("lives full")
	// ErrPracticeNeeded: not enough right review answers since the last life.
	ErrPracticeNeeded = errors.New("practice needed")
	// ErrTooSoon: a life was earned less than LifeRecovery ago.
	ErrTooSoon = errors.New("too soon")
)

// PracticeScore is the learner's latest review answers since the last earned life.
type PracticeScore struct {
	Correct int
	Total   int
}

// Earns reports whether the score is enough for a life.
func (p PracticeScore) Earns() bool {
	return p.Total >= PracticeWindow && p.Correct >= PracticeNeeded
}

// ReviewRepository stores review items and the answers given in review.
type ReviewRepository interface {
	// Add puts an item in review, or brings an existing one back to the first box.
	Add(ctx context.Context, item ReviewItem) (ReviewItem, error)
	Get(ctx context.Context, userID, itemID int64) (ReviewItem, error)
	Due(ctx context.Context, userID int64, now time.Time, limit int) ([]ReviewItem, error)
	CountDue(ctx context.Context, userID int64, now time.Time) (int, error)
	// Answer saves the item's new box and logs the answer for practice.
	Answer(ctx context.Context, item ReviewItem, accepted bool, now time.Time) error
	// WordBoxes lists the box of every dictionary word the learner reviews.
	WordBoxes(ctx context.Context, userID int64) (map[int64]int, error)
	// Practice scores the latest review answers since the last earned life.
	Practice(ctx context.Context, userID int64) (PracticeScore, error)
	// EarnLife adds one life if the practice allows it.
	EarnLife(ctx context.Context, userID int64, now time.Time) (LearnerStats, error)
	// Summary counts items per shelf (new = never answered, then by box) and
	// lists the latest items, newest first.
	Summary(ctx context.Context, userID int64, recent int) (ReviewSummary, error)
}

func (s ReviewSource) Valid() bool {
	switch s {
	case ReviewMistake, ReviewNear, ReviewWord:
		return true
	}
	return false
}

// Gloss is a review item as a pair of lines: the Kazakh phrase and its
// Russian meaning, for the list on the review screen.
type Gloss struct {
	Kazakh  string
	Russian string
}

// ExerciseGloss pulls the Kazakh line and its meaning out of a lesson
// exercise. Match exercises have no single line and return false.
func ExerciseGloss(exercise Exercise) (Gloss, bool) {
	payload, err := exercise.DecodePayload()
	if err != nil {
		return Gloss{}, false
	}
	text := itemText(payload.Tiles)
	optionText := itemText(payload.Options)
	switch exercise.Kind {
	case ExerciseChoice:
		return Gloss{Kazakh: optionText[exercise.Answer], Russian: exercise.Prompt}, optionText[exercise.Answer] != ""
	case ExerciseListenChoice:
		return Gloss{Kazakh: payload.Audio, Russian: optionText[exercise.Answer]}, payload.Audio != ""
	case ExerciseListenAssemble:
		return Gloss{Kazakh: payload.Audio}, payload.Audio != ""
	case ExerciseAssemble:
		var order []string
		if json.Unmarshal([]byte(exercise.Answer), &order) != nil {
			return Gloss{}, false
		}
		words := make([]string, 0, len(order))
		for _, id := range order {
			words = append(words, text[id])
		}
		ru := strings.TrimSuffix(strings.TrimPrefix(exercise.Prompt, "Соберите: «"), "»")
		return Gloss{Kazakh: capitalizeFirst(strings.Join(words, " ")), Russian: ru}, len(words) > 0
	case ExerciseDialogue:
		var variants [][]string
		if json.Unmarshal([]byte(exercise.Answer), &variants) != nil || len(variants) == 0 {
			return Gloss{}, false
		}
		words := make([]string, 0, len(variants[0]))
		for _, id := range variants[0] {
			words = append(words, text[id])
		}
		return Gloss{Kazakh: capitalizeFirst(strings.Join(words, " ")), Russian: payload.Goal}, true
	case ExerciseTranslate:
		return Gloss{Kazakh: exercise.Answer, Russian: exercise.Prompt}, true
	}
	return Gloss{}, false
}

func capitalizeFirst(line string) string {
	runes := []rune(line)
	if len(runes) == 0 {
		return line
	}
	return strings.ToUpper(string(runes[0])) + string(runes[1:])
}

// ReviewShelf is one bar of the «memory boxes» chart on the review screen.
type ReviewShelf struct {
	Key   string // new, 1d, 3d, 7d, 14d
	Count int
}

// ReviewSummary backs the review screen: how many items sit in each box and
// the latest items from lessons.
type ReviewSummary struct {
	Total   int
	Shelves []ReviewShelf
	Recent  []ReviewItem
}
